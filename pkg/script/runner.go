package script

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/pet"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/protocol"
)

// Context 保存一次脚本执行所需的角色与 NPC 上下文。
type Context struct {
	Player *actor.Player

	// TargetPlayer 是 S0.GIVE 等带目标前缀命令的操作对象。
	TargetPlayer *actor.Player
	TargetHero   *actor.Hero

	NPCID   int32
	NPCName string
	NPCMap  string
	NPCX    int
	NPCY    int

	Param1    string
	Param2    string
	Param3    string
	Param1Int int
	Param2Int int
	Param3Int int

	LastCheckItemMakeIndex int32
	LastCheckItemEquip     int
	LastCheckItemName      string

	Variables map[string]string

	SayText      []string
	Buttons      []string
	SystemText   []string
	SystemColors []byte

	Broadcast    func(text string)
	GuildMessage func(player *actor.Player, text string)

	Closed  bool
	EndTime time.Time

	OpenShop  bool
	DealMenu  bool
	UpgradeUI bool

	BatchMaps  []string
	BatchDelay int
}

func NewContext(player *actor.Player) *Context {
	return &Context{
		Player:             player,
		Variables:          make(map[string]string),
		LastCheckItemEquip: -1,
	}
}

func (c *Context) Say(text string) {
	if c == nil || text == "" {
		return
	}
	c.SayText = append(c.SayText, text)
}

func (c *Context) Button(label string) {
	if c == nil || label == "" {
		return
	}
	c.Buttons = append(c.Buttons, label)
}

// System 记录一条系统消息（SENDMSG）。
func (c *Context) System(text string) {
	if c == nil || text == "" {
		return
	}
	c.SystemText = append(c.SystemText, text)
	c.SystemColors = append(c.SystemColors, 0)
}

// SystemWithColor 记录带前景色的系统消息。
func (c *Context) SystemWithColor(text string, color byte) {
	if c == nil || text == "" {
		return
	}
	c.SystemText = append(c.SystemText, text)
	c.SystemColors = append(c.SystemColors, color)
}

// RunScript 使用上下文执行脚本（Mir2 NPC 脚本的主要命令）。
func (se *ScriptEngine) RunScript(script *Script, ctx *Context) error {
	if script == nil || ctx == nil {
		return fmt.Errorf("script: nil script or context")
	}
	return se.runWithContext(script, ctx, 0)
}

// RunScriptAt 从指定标签开始执行脚本（用于 NPC 对话选项跳转）。
func (se *ScriptEngine) RunScriptAt(script *Script, ctx *Context, label string) error {
	if script == nil || ctx == nil {
		return fmt.Errorf("script: nil script or context")
	}

	start := 0
	if label != "" {
		if idx, ok := script.labelLine(normalizeLabel(label)); ok {
			start = idx
		}
	}
	return se.runWithContext(script, ctx, start)
}

// questFlagIndex 解析 `[401]` 形式的任务标记索引。
func questFlagIndex(param string) int32 {
	value := strings.TrimSpace(param)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")
	idx, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || idx < 0 {
		return -1
	}
	return int32(idx)
}

func normalizeLabel(label string) string {
	label = strings.TrimSpace(label)
	label = strings.Trim(label, "[]")
	label = strings.TrimPrefix(label, "@")
	return label
}

// labelLine 把标签在原始文件中的行号映射为解析后脚本行的下标。
func (s *Script) labelLine(label string) (int, bool) {
	raw, ok := s.Labels[label]
	if !ok {
		return 0, false
	}

	best := 0
	for i, line := range s.Lines {
		if line.LineNum >= raw {
			return i, true
		}
		best = i
	}
	return best, true
}

func (se *ScriptEngine) runWithContext(script *Script, ctx *Context, start int) error {
	se.CurScript = script
	se.CurLine = start

	// Labels are recorded with raw file line numbers, so map them onto
	// the parsed line slice.
	labelIndex := make(map[string]int, len(script.Labels))
	for label := range script.Labels {
		if idx, ok := script.labelLine(label); ok {
			labelIndex[label] = idx
		}
	}

	callStack := make([]int, 0, 8)
	labelStarts := make(map[int]bool, len(labelIndex))
	for _, idx := range labelIndex {
		labelStarts[idx] = true
	}

	for se.CurLine < len(script.Lines) {
		if ctx.Closed {
			return nil
		}

		line := script.Lines[se.CurLine]
		next := se.CurLine + 1

		ctx.TargetPlayer = nil
		ctx.TargetHero = nil
		if line.Target != "" {
			if strings.EqualFold(line.Target, "HERO") {
				ctx.TargetHero = activeHero(ctx)
			} else {
				ctx.TargetPlayer = resolveTargetPlayer(ctx, line.Target)
			}
		}

		switch line.Command {
		case "IF":
			if !se.checkConditionsFor(line.Conditions, ctx) {
				next = skipBlock(script.Lines, se.CurLine, labelStarts)
			}

		case "ELSE":
			next = skipBlock(script.Lines, se.CurLine, labelStarts)

		case "ELSEACT":
			// 顺序执行到 ELSEACT 说明 #IF 条件成立，跳过 else 分支
			next = skipBlock(script.Lines, se.CurLine, labelStarts)

		case "ENDIF":
			// nothing

		case "SAY":
			text := strings.Join(line.Params, " ")
			text = strings.Join(strings.Fields(text), " ")
			_, labels := splitSayButtons(text)
			if text != "" {
				ctx.Say(text)
			}
			for _, label := range labels {
				ctx.Button(label)
			}

		case "NOSAY", "CLOSEALL":
			// nothing

		case "CLOSE":
			ctx.Closed = true
			return nil

		case "BREAK":
			return nil

		case "RETURN":
			if len(callStack) == 0 {
				return nil
			}
			se.CurLine = callStack[len(callStack)-1]
			callStack = callStack[:len(callStack)-1]
			continue

		case "CALL":
			if se.callExternal(line.Params, ctx) {
				se.CurLine = next
				continue
			}
			if len(line.Params) > 0 {
				if idx, ok := labelIndex[normalizeLabel(line.Params[0])]; ok {
					callStack = append(callStack, next)
					se.CurLine = idx
					continue
				}
			}

		case "PERFORM":
			if se.callExternal(line.Params, ctx) {
				se.CurLine = next
				continue
			}

		case "GOTO":
			if len(line.Params) > 0 {
				if idx, ok := labelIndex[normalizeLabel(line.Params[0])]; ok {
					se.CurLine = idx
					continue
				}
			}

		case "BUTTON":
			if len(line.Params) > 0 {
				ctx.Button(line.Params[0])
			}

		case "GIVE":
			se.doGive(line.Params, ctx)

		case "TAKE":
			se.doTake(line.Params, ctx)

		case "MAKE":
			se.doMake(line.Params, ctx)

		case "MAPMOVE":
			se.doMapMoveCtx(line.Params, ctx)

		case "MOV":
			se.doMov(line.Params, ctx)

		case "MOVR":
			se.doMovR(line.Params, ctx)

		case "INC":
			se.doIncDec(line.Params, ctx, 1)

		case "DEC":
			se.doIncDec(line.Params, ctx, -1)

		case "GETDUELMAP":
			se.doGetDuelMap(line.Params, ctx)

		case "CLEARDUELMAP":
			se.doClearDuelMap(line.Params, ctx)

		case "GETDUELITEMS":
			se.doGetDuelItems(ctx)

		case "CHANGEITEMNEWADDVALUE":
			se.doChangeItemNewAddValue(line.Params, ctx)

		case "CHANGEITEMS":
			se.doChangeItemsAction(line.Params, ctx)

		case "RESET":
			se.doReset(line.Params, ctx)

		case "PARAM1":
			se.doParam(line.Params, ctx, 1)

		case "PARAM2":
			se.doParam(line.Params, ctx, 2)

		case "PARAM3":
			se.doParam(line.Params, ctx, 3)

		case "MONGEN":
			se.doMonGen(line.Params, ctx)

		case "MONCLEAR":
			se.doMonClear(line.Params, ctx)

		case "MAP":
			se.doMapAction(line.Params, ctx)

		case "TIMERECALL":
			se.doTimeRecall(line.Params, ctx)

		case "BREAKTIMERECALL":
			se.doBreakTimeRecall(ctx)

		case "RECALLMAP":
			se.doRecallMap(line.Params, ctx)

		case "TAKEW":
			se.doTakeW(line.Params, ctx)

		case "PLAYDICE":
			se.doPlayDice(line.Params, ctx)

		case "GMEXECUTE":
			se.doGmExecute(line.Params, ctx)

		case "TAKECHECKITEM":
			se.doTakeCheckItem(ctx)

		case "SUM":
			// 源码中 SUM 动作已被注释

		case "LOCK", "UNLOCK":
			// 地图事件锁在 Go 服务端中暂未启用

		case "SENDMSG":
			se.doSendMsg(line.Params, ctx)

		case "SENDCOLORMSG":
			se.doSendColorMsg(line.Params, ctx)

		case "CHANGEJOB":
			se.doChangeJob(line.Params, ctx)

		case "EXCHANGEMAP":
			if target := activePlayer(ctx); target != nil && len(line.Params) >= 1 && actor.OnExchangeMap != nil {
				actor.OnExchangeMap(target, line.Params[0])
			}

		case "GOHOME":
			if target := activePlayer(ctx); target != nil && actor.OnGoHome != nil {
				actor.OnGoHome(target)
			}

		case "ADDBATCH":
			if ctx != nil && len(line.Params) >= 1 {
				ctx.BatchMaps = append(ctx.BatchMaps, line.Params[0])
			}

		case "BATCHDELAY":
			if ctx != nil && len(line.Params) >= 1 {
				ctx.BatchDelay = atoiDefault(line.Params[0], 0)
			}

		case "BATCHMOVE":
			if ctx != nil {
				if target := activePlayer(ctx); target != nil && len(ctx.BatchMaps) > 0 && actor.OnExchangeMap != nil {
					dest := ctx.BatchMaps[rand.Intn(len(ctx.BatchMaps))]
					ctx.BatchMaps = nil
					actor.OnExchangeMap(target, dest)
				}
			}

		case "HEROLOGOUT":
			if target := activePlayer(ctx); target != nil && target.MyHero != nil {
				hero := target.MyHero
				if gm := gamemap.GetMapManager().GetMap(hero.MapName); gm != nil {
					gm.DelHero(hero.ID)
				}
				target.HeroRecord = hero
				target.MyHero = nil
				if actor.OnHeroRecordChanged != nil {
					actor.OnHeroRecordChanged(target)
				}
			}

		case "MESSAGEBOX":
			ctx.System(strings.Join(line.Params, " "))

		case "GAMEPOINT":
			if target := activePlayer(ctx); target != nil && len(line.Params) >= 2 {
				delta := atoiDefault(line.Params[1], 0)
				if strings.TrimSpace(line.Params[0]) == "-" {
					delta = -delta
				}
				target.GamePoint += int32(delta)
			}

		case "SETVAR":
			se.doSetVar(line.Params, ctx)

		case "SET", "SETFLAG":
			if ctx.Player != nil && len(line.Params) >= 2 {
				if idx := questFlagIndex(line.Params[0]); idx >= 0 {
					ctx.Player.SetQuestFlag(idx, int32(atoiDefault(line.Params[1], 0)))
				}
			}

		case "GETVAR":
			// 变量读取由 CMPVAR 使用

		case "CMPVAR":
			if compareCtxVariable(line.Params, ctx) {
				// 条件成立时继续；不成立时跳到下一个 ELSE/ENDIF
			} else {
				next = skipBlock(script.Lines, se.CurLine, labelStarts)
			}

		case "KICK":
			if ctx.Player != nil {
				ctx.Player.Alive = false
			}

		case "UPGRADE":
			se.doUpgrade(line.Params, ctx)

		case "REPAIR":
			se.doRepair(line.Params, ctx)

		case "DESTROY":
			se.doDestroy(line.Params, ctx)

		case "DELAY":
			// 简化为立即继续

		case "OPENSHOP":
			ctx.OpenShop = true

		case "SENDDEALMENU":
			ctx.DealMenu = true

		case "SENDUPGRADEMSG":
			ctx.UpgradeUI = true

		case "REVIVE":
			if ctx.Player != nil {
				ctx.Player.Alive = true
				if ctx.Player.HP <= 0 {
					ctx.Player.HP = ctx.Player.MaxHP / 2
				}
			}

		case "GIVEHORSE":
			if ctx.Player != nil {
				ctx.Player.OnHorse = true
				if len(line.Params) > 0 {
					if v, err := strconv.Atoi(line.Params[0]); err == nil {
						ctx.Player.HorseType = byte(v)
					}
				}
				if actor.OnHorseChanged != nil {
					actor.OnHorseChanged(ctx.Player, true)
				}
			}

		case "TAKEHORSE":
			if ctx.Player != nil {
				ctx.Player.OnHorse = false
				ctx.Player.HorseType = 0
				if actor.OnHorseChanged != nil {
					actor.OnHorseChanged(ctx.Player, false)
				}
			}

		case "MARRY":
			if ctx.Player != nil && len(line.Params) > 0 {
				if partner := actor.FindPlayerByName(line.Params[0]); partner != nil && ctx.Player.Marry(partner) {
					ctx.System(ctx.Player.Name + " 与 " + partner.Name + " 结为夫妻")
				}
			}

		case "DIVORCE":
			if ctx.Player != nil && ctx.Player.Divorce() {
				ctx.System("婚姻关系已解除")
			}

		case "GIVEHERO", "CREATEHERO":
			if ctx.Player != nil && ctx.Player.HeroRecord == nil && ctx.Player.MyHero == nil {
				job := actor.JobWarr
				if len(line.Params) > 0 {
					if v, err := strconv.Atoi(line.Params[0]); err == nil {
						job = actor.Job(v)
					}
				}
				gender := actor.GenderMan
				if len(line.Params) > 1 {
					if v, err := strconv.Atoi(line.Params[1]); err == nil {
						gender = actor.Gender(v)
					}
				}
				hero := actor.GetHeroManager().CreateHero(ctx.Player, ctx.Player.Name+"'s Hero", job, gender)
				if hero != nil {
					hero.MapName = ctx.Player.MapName
					hero.X = ctx.Player.X
					hero.Y = ctx.Player.Y
					hero.HomeX = ctx.Player.X
					hero.HomeY = ctx.Player.Y
					ctx.Player.HeroRecord = hero
					ctx.Player.HeroName = hero.Name
					if actor.OnHeroCreated != nil {
						actor.OnHeroCreated(ctx.Player, hero)
					}
					ctx.Player.MyHero = nil
					if actor.OnHeroRecordChanged != nil {
						actor.OnHeroRecordChanged(ctx.Player)
					}
				}
			}

		case "ADDSKILL":
			se.doAddSkill(line.Params, ctx)

		case "CHANGELEVEL":
			se.doChangeHeroLevel(line.Params, ctx)

		case "HUMANHP", "HUMANMP":
			se.doChangeHumanStat(line.Command, line.Params, ctx)

		case "DELETEHERO":
			if ctx.Player != nil {
				hero := ctx.Player.MyHero
				if hero == nil {
					hero = ctx.Player.HeroRecord
				}
				if hero != nil {
					if gm := gamemap.GetMapManager().GetMap(hero.MapName); gm != nil {
						gm.DelHero(hero.ID)
					}
					actor.GetHeroManager().DelHero(hero.ID)
				}
				ctx.Player.MyHero = nil
				ctx.Player.HeroRecord = nil
				ctx.Player.HeroName = ""
				if actor.OnHeroRecordChanged != nil {
					actor.OnHeroRecordChanged(ctx.Player)
				}
			}

		case "CLEARHERO":
			if ctx.Player != nil {
				if ctx.Player.HeroRecord != nil {
					actor.GetHeroManager().DelHero(ctx.Player.HeroRecord.ID)
				}
				ctx.Player.MyHero = nil
				ctx.Player.HeroRecord = nil
				ctx.Player.HeroName = ""
			}

		case "CLEARSKILL":
			if ctx.Player != nil && len(line.Params) > 0 {
				name := line.Params[0]
				kept := ctx.Player.MagicList[:0]
				for _, m := range ctx.Player.MagicList {
					if m == nil {
						continue
					}
					magic := skill.DefaultMagicManager.GetMagic(m.MagIdx)
					if magic != nil && strings.EqualFold(magic.MagicName, name) {
						continue
					}
					kept = append(kept, m)
				}
				ctx.Player.MagicList = kept
			}

		case "CLEARPET":
			se.doClearPet(ctx)

		case "RECALLGROUP":
			se.doRecallGroup(ctx)

		case "FORMATMSG":
			if len(line.Params) > 0 {
				ctx.Say(line.Params[0])
			}

		case "SETSTATUS":
			se.doSetStatus(line.Params, ctx)

		case "CLEARSTATUS":
			if ctx.Player != nil && len(line.Params) > 0 {
				if idx, err := strconv.Atoi(line.Params[0]); err == nil {
					ctx.Player.ClearStatus(actor.StatusType(idx))
				}
			}

		case "TIMEOPEN":
			if ctx.Player != nil {
				ctx.Player.RobotEnabled = true
			}

		case "TIMECLOSE":
			if ctx.Player != nil {
				ctx.Player.RobotEnabled = false
			}

		case "ACT":
			// 动作块标记，无需处理

		case "CHANGEMODE":
			se.doChangeMode(line.Params, ctx)

		case "SAVEGOLD":
			se.doSaveGold(line.Params, ctx)

		case "GETGOLD":
			se.doGetGold(line.Params, ctx)

		case "VIEWGOLD":
			se.doViewGold(ctx)
		}

		se.CurLine = next
		if labelStarts[next] && next != start {
			return nil
		}
	}

	return nil
}

// ExternalScriptLoader 由服务端注入，用于 CALL/PERFORM 加载外部脚本。
var ExternalScriptLoader func(name string) (*Script, error)

const maxScriptCallDepth = 16

// callExternal 执行 CALL <文件名> <标签> 形式的外部脚本调用。
func (se *ScriptEngine) callExternal(params []string, ctx *Context) bool {
	if len(params) < 2 || ExternalScriptLoader == nil || se.callDepth >= maxScriptCallDepth {
		return false
	}

	script, err := ExternalScriptLoader(params[0])
	if err != nil || script == nil {
		return false
	}

	label := normalizeLabel(params[1])
	start := 0
	if idx, ok := script.labelLine(label); ok {
		start = idx
	}

	se.callDepth++
	savedScript := se.CurScript
	savedLine := se.CurLine
	_ = se.runWithContext(script, ctx, start)
	se.CurScript = savedScript
	se.CurLine = savedLine
	se.callDepth--

	return true
}

// skipBlock 返回当前 IF/ELSE 块之后的位置。
func skipBlock(lines []ScriptLine, from int, labelStarts map[int]bool) int {
	depth := 0
	for i := from; i < len(lines); i++ {
		if i > from && labelStarts[i] {
			return i
		}
		switch lines[i].Command {
		case "IF":
			if depth == 1 {
				// 源码脚本常用多个相邻 #IF 块，没有 #ENDIF
				return i
			}
			depth++
		case "ENDIF":
			depth--
			if depth <= 0 {
				return i + 1
			}
		case "ELSE":
			if depth == 1 {
				return i + 1
			}
		case "ELSEACT":
			if depth == 1 {
				return i + 1
			}
		case "BREAK":
			if depth <= 1 {
				return i + 1
			}
		}
	}
	return len(lines)
}

func (se *ScriptEngine) checkConditionsFor(conditions []Condition, ctx *Context) bool {
	for _, cond := range conditions {
		result := se.evalCondition(cond, ctx)
		if cond.Negated {
			result = !result
		}
		if !result {
			return false
		}
	}
	return true
}

func evalHeroCondition(cond Condition, ctx *Context) bool {
	hero := activeHero(ctx)
	if hero == nil {
		return false
	}
	switch cond.Type {
	case "CHECKONLINE":
		return ctx.Player != nil && ctx.Player.MyHero != nil && ctx.Player.MyHero.ID == hero.ID
	case "CHECKJOB":
		if len(cond.Params) < 1 {
			return false
		}
		want := strings.ToLower(cond.Params[0])
		switch want {
		case "warrior", "warr", "war", "0":
			return hero.HeroJob == actor.JobWarr
		case "wizard", "wiz", "1":
			return hero.HeroJob == actor.JobWizard
		case "taoist", "taos", "tao", "2":
			return hero.HeroJob == actor.JobTaos
		}
		return false
	case "CHANGELEVEL", "CHECKLEVELEX", "CHECKLEVEL":
		return compareValue(int64(hero.Level), cond.Params)
	case "HUMANHP":
		return compareValue(int64(hero.HP), cond.Params)
	case "HUMANMP":
		return compareValue(int64(hero.MP), cond.Params)
	case "CHECKSKILL":
		if len(cond.Params) < 1 {
			return false
		}
		for _, m := range hero.MagicList {
			if m == nil {
				continue
			}
			if magic := skill.DefaultMagicManager.GetMagic(m.MagIdx); magic != nil && strings.EqualFold(magic.MagicName, cond.Params[0]) {
				return true
			}
		}
		return false
	}
	return false
}

func (se *ScriptEngine) evalCondition(cond Condition, ctx *Context) bool {
	if strings.EqualFold(cond.Target, "HERO") {
		return evalHeroCondition(cond, ctx)
	}
	player := ctx.Player
	if cond.Target != "" {
		player = resolveTargetPlayer(ctx, cond.Target)
	}

	switch cond.Type {
	case "CHECKGAMEPOINT":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return compareValue(int64(player.GamePoint), cond.Params)

	case "CHECKMAPNAME":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return strings.EqualFold(player.MapName, cond.Params[0])

	case "CHECK", "CHECKFLAG", "CHECKUNIT", "UNIT":
		if player == nil || len(cond.Params) < 2 {
			return false
		}
		idx := questFlagIndex(cond.Params[0])
		if idx < 0 {
			return false
		}
		return int64(player.GetQuestFlag(idx)) == int64(atoiDefault(cond.Params[1], 0))

	case "CHECKLEVELEX", "CHECKLEVEL":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return compareValue(int64(player.Level), cond.Params)

	case "CHECKGOLD":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return compareValue(int64(player.Gold), cond.Params)

	case "ISADMIN":
		return player != nil && player.Permission >= 10

	case "DAYTIME":
		if len(cond.Params) < 1 {
			return false
		}
		hour := time.Now().Hour()
		switch strings.ToLower(cond.Params[0]) {
		case "sunrise", "sunraise":
			return hour >= 5 && hour < 7
		case "day":
			return hour >= 7 && hour < 17
		case "sunset":
			return hour >= 17 && hour < 19
		case "night":
			return hour >= 19 || hour < 5
		}
		return false

	case "DAYOFWEEK":
		if len(cond.Params) < 1 {
			return false
		}
		days := map[string]time.Weekday{
			"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
			"wednesday": time.Wednesday, "thursday": time.Thursday,
			"friday": time.Friday, "saturday": time.Saturday,
		}
		want, ok := days[strings.ToLower(cond.Params[0])]
		return ok && time.Now().Weekday() == want

	case "HAVEHERO":
		if player == nil {
			return false
		}
		return player.MyHero != nil || player.HeroRecord != nil

	case "HERO.CHECKONLINE", "CHECKHEROONLINE":
		if player == nil {
			return false
		}
		return player.MyHero != nil

	case "CHECKBANK", "CHECKBANKGOLD", "CHECKSTORAGEGOLD":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		bank := int64(0)
		if storage := actor.DefaultStorageManager.GetStorage(player.CharID); storage != nil {
			bank = int64(storage.GetGold())
		}
		return compareValue(bank, cond.Params)

	case "CHECKITEM":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		name := cond.Params[0]
		count := 1
		if len(cond.Params) > 1 {
			if v, err := strconv.Atoi(cond.Params[1]); err == nil {
				count = v
			}
		}
		for _, it := range player.BagItems {
			if it == nil {
				continue
			}
			if attr := item.GetItemByIndex(int(it.Index)); attr != nil && strings.EqualFold(attr.Name, name) {
				ctx.LastCheckItemMakeIndex = it.MakeIndex
				ctx.LastCheckItemEquip = -1
				ctx.LastCheckItemName = attr.Name
				break
			}
		}
		return countItems(player, name) >= count

	case "CHECKGENDER":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		want := strings.ToLower(cond.Params[0])
		if want == "male" || want == "man" || want == "0" {
			return player.Gender == actor.GenderMan
		}
		return player.Gender == actor.GenderWoman

	case "CHECKJOB":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return jobMatches(player, cond.Params[0])

	case "CHECKITEMW":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		name := cond.Params[0]
		for i := range player.UseItems {
			it := &player.UseItems[i]
			if it.MakeIndex == 0 {
				continue
			}
			if attr := item.GetItemByIndex(int(it.Index)); attr != nil && strings.EqualFold(attr.Name, name) {
				ctx.LastCheckItemMakeIndex = it.MakeIndex
				ctx.LastCheckItemEquip = i
				ctx.LastCheckItemName = attr.Name
				return true
			}
		}
		return false

	case "CHECKLUCKYPOINT":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return int64(player.AddAbility.Luck) >= int64(atoiDefault(cond.Params[0], 0))

	case "CHECKBAGGAGE":
		if player == nil {
			return false
		}
		free := actor.MaxBagItems - len(player.BagItems)
		if free <= 0 {
			return false
		}
		if len(cond.Params) >= 1 && cond.Params[0] != "" {
			attr := item.FindItem(cond.Params[0])
			if attr == nil {
				return true
			}
			return actor.MaxBagItems-len(player.BagItems) > 0
		}
		return true

	case "CHECKHUM":
		if len(cond.Params) >= 2 {
			mapName := cond.Params[0]
			need := atoiDefault(cond.Params[1], 0)
			return int64(playerManagerCountOnMap(mapName)) >= int64(need)
		}
		if len(cond.Params) == 1 {
			return player != nil && strings.EqualFold(player.MapName, cond.Params[0])
		}
		return false

	case "CHECKMONMAP":
		if len(cond.Params) >= 3 {
			mapName := cond.Params[0]
			monName := cond.Params[1]
			need := atoiDefault(cond.Params[2], 0)
			return int64(actor.CountMonstersOnMap(mapName, monName)) >= int64(need)
		}
		return false

	case "CHECKDURA", "CHECKDURAEVA":
		if player == nil || len(cond.Params) < 2 {
			return false
		}
		name := cond.Params[0]
		need := atoiDefault(cond.Params[1], 0)
		for i := range player.UseItems {
			it := &player.UseItems[i]
			if it.MakeIndex == 0 {
				continue
			}
			attr := item.GetItemByIndex(int(it.Index))
			if attr == nil || !strings.EqualFold(attr.Name, name) {
				continue
			}
			ctx.LastCheckItemMakeIndex = it.MakeIndex
			ctx.LastCheckItemEquip = i
			ctx.LastCheckItemName = attr.Name
			if cond.Type == "CHECKDURAEVA" {
				if it.DuraMax <= 0 {
					return false
				}
				return int64(it.Dura*100/it.DuraMax) >= int64(need)
			}
			return int64(it.Dura) >= int64(need)
		}
		return false

	case "CHECKPKPOINT":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return compareValue(int64(player.PKPoint), cond.Params)

	case "CHECKINMAP":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return strings.EqualFold(player.MapName, cond.Params[0])

	case "CHECKRANGE":
		if player == nil || len(cond.Params) < 3 {
			return false
		}
		x, errX := strconv.Atoi(cond.Params[0])
		y, errY := strconv.Atoi(cond.Params[1])
		r, errR := strconv.Atoi(cond.Params[2])
		if errX != nil || errY != nil || errR != nil {
			return false
		}
		return absInt(player.X-x) <= r && absInt(player.Y-y) <= r

	case "CHECKDEAD":
		if player == nil {
			return false
		}
		return !player.Alive

	case "CHECKSKILL":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		return hasMagic(player, cond.Params[0])

	case "CHECKONLINE":
		if cond.Target != "" {
			return player != nil
		}
		if len(cond.Params) < 1 {
			return false
		}
		return actor.FindPlayerByName(cond.Params[0]) != nil

	case "CHECKQUEST":
		if player == nil || len(cond.Params) < 2 {
			return false
		}
		idx, err := strconv.Atoi(cond.Params[0])
		if err != nil || idx < 0 || idx >= len(player.QuestFlag) {
			return false
		}
		return player.QuestFlag[idx] != 0

	case "CHECKRIDING":
		if player == nil {
			return false
		}
		return player.OnHorse

	case "CHECKSTORE":
		if player == nil {
			return false
		}
		return player.Store

	case "CHECKHERO":
		if player == nil {
			return false
		}
		return player.MyHero != nil

	case "CHECKGROUP":
		if player == nil {
			return false
		}
		return player.GroupID != 0

	case "CMPVAR":
		return compareCtxVariable(cond.Params, ctx)

	case "GETDUELMAP":
		return resolveDuelMapVar(cond.Params, player, ctx)

	case "EQUAL":
		if len(cond.Params) < 2 {
			return false
		}
		return scriptValuesEqual(cond.Params[0], cond.Params[1], ctx)

	case "LARGE":
		if len(cond.Params) < 2 {
			return false
		}
		v1, ok1 := scriptVarInt(cond.Params[0], ctx)
		v2, ok2 := scriptVarInt(cond.Params[1], ctx)
		return ok1 && ok2 && v1 > v2

	case "SMALL":
		if len(cond.Params) < 2 {
			return false
		}
		v1, ok1 := scriptVarInt(cond.Params[0], ctx)
		v2, ok2 := scriptVarInt(cond.Params[1], ctx)
		return ok1 && ok2 && v1 < v2

	case "GENDER":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		wantMan := strings.HasPrefix(strings.ToLower(cond.Params[0]), "man")
		return (player.Gender == actor.GenderMan) == wantMan

	case "HOUR":
		if len(cond.Params) < 1 {
			return false
		}
		h1 := atoiDefault(substituteVariables(cond.Params[0], ctx), -1)
		h2 := h1
		if len(cond.Params) > 1 {
			h2 = atoiDefault(substituteVariables(cond.Params[1], ctx), h1)
		}
		if h1 != 0 && h2 == 0 {
			h2 = h1
		}
		hour := time.Now().Hour()
		return hour >= h1 && hour <= h2

	case "MIN":
		if len(cond.Params) < 1 {
			return false
		}
		m1 := atoiDefault(substituteVariables(cond.Params[0], ctx), -1)
		m2 := m1
		if len(cond.Params) > 1 {
			m2 = atoiDefault(substituteVariables(cond.Params[1], ctx), m1)
		}
		if m1 != 0 && m2 == 0 {
			m2 = m1
		}
		minute := time.Now().Minute()
		return minute >= m1 && minute <= m2

	case "ISTAKEITEM":
		if len(cond.Params) < 1 {
			return false
		}
		return strings.EqualFold(strings.TrimSpace(ctx.LastCheckItemName), strings.TrimSpace(cond.Params[0]))

	case "CHECKGROUPJOBBALANCE":
		if player == nil || len(cond.Params) < 1 {
			return false
		}
		group := actor.GetGroupManager().GetPlayerGroup(player)
		if group == nil {
			return false
		}
		need := atoiDefault(cond.Params[0], 0)
		if need <= 0 || len(group.Members) != need {
			return false
		}
		counts := [3]int{}
		for _, member := range group.Members {
			if member == nil || int(member.Job) < 0 || int(member.Job) > 2 {
				continue
			}
			counts[member.Job]++
		}
		return counts[0] > 0 && counts[0] == counts[1] && counts[1] == counts[2]

	case "CHECKGUILDMEMBER":
		if player == nil {
			return false
		}
		return player.GuildID != 0

	case "CHECKCASTLE":
		if player == nil {
			return false
		}
		return player.GuildID != 0

	case "RANDOM":
		if len(cond.Params) < 1 {
			return false
		}
		n, err := strconv.Atoi(cond.Params[0])
		if err != nil || n <= 0 {
			return false
		}
		return randInt(n) == 0
	}

	return false
}

func compareValue(actual int64, params []string) bool {
	if len(params) == 0 {
		return false
	}
	if len(params) == 1 {
		want, err := strconv.ParseInt(params[0], 10, 64)
		if err != nil {
			return false
		}
		return actual >= want
	}
	op := params[0]
	want, err := strconv.ParseInt(params[1], 10, 64)
	if err != nil {
		return false
	}

	switch op {
	case ">", "LARGE":
		return actual > want
	case ">=", "LARGEEQUAL":
		return actual >= want
	case "<", "SMALL":
		return actual < want
	case "<=", "SMALLEQUAL":
		return actual <= want
	case "=", "==", "EQUAL":
		return actual == want
	case "<>", "!=", "NOTEQUAL":
		return actual != want
	}
	return false
}

func compareCtxVariable(params []string, ctx *Context) bool {
	if len(params) < 3 || ctx == nil {
		return false
	}

	name := ctxVarName(params[0])
	actual, err := strconv.ParseInt(ctx.Variables[name], 10, 64)
	if err != nil {
		actual = 0
	}
	return compareValue(actual, params[1:])
}

func countItems(player *actor.Player, name string) int {
	count := 0
	for _, it := range player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr != nil && strings.EqualFold(attr.Name, name) {
			count++
		}
	}
	return count
}

func hasMagic(player *actor.Player, name string) bool {
	for _, m := range player.MagicList {
		if m == nil {
			continue
		}

		if magic := skill.DefaultMagicManager.GetMagic(m.MagIdx); magic != nil &&
			strings.EqualFold(magic.MagicName, name) {
			return true
		}
	}
	return false
}

func randInt(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.Intn(n)
}

func jobMatches(player *actor.Player, want string) bool {
	switch strings.ToLower(want) {
	case "war", "warrior", "0":
		return player.Job == actor.JobWarr
	case "wiz", "wizard", "1":
		return player.Job == actor.JobWizard
	case "tao", "taos", "2":
		return player.Job == actor.JobTaos
	case "rogue", "3":
		return player.Job == actor.JobRogue
	}
	return false
}

// splitSayButtons 从对话文本中提取 <text/label> 按钮，返回去掉按钮后的文本与标签。
func splitSayButtons(text string) (string, []string) {
	var (
		labels []string
		b      strings.Builder
	)

	for {
		start := strings.Index(text, "<")
		if start < 0 {
			b.WriteString(text)
			break
		}
		end := strings.Index(text[start:], ">")
		if end < 0 {
			b.WriteString(text)
			break
		}
		end += start

		b.WriteString(text[:start])
		content := strings.TrimSpace(text[start+1 : end])
		label := content
		if idx := strings.LastIndex(content, "/"); idx >= 0 {
			label = content[idx+1:]
		}
		label = strings.TrimSpace(label)
		if label != "" {
			labels = append(labels, label)
		}
		text = text[end+1:]
	}

	return strings.TrimSpace(b.String()), labels
}

// resolveTargetPlayer 解析 S0 等字符串变量指向的在线玩家。
func resolveTargetPlayer(ctx *Context, target string) *actor.Player {
	if ctx == nil {
		return nil
	}
	name := strings.TrimSpace(ctx.Variables[strings.ToUpper(target)])
	if name == "" {
		return nil
	}
	return actor.FindPlayerByName(name)
}

// activePlayer 返回当前命令实际作用的玩家（带 S0. 前缀时为目标玩家）。
func activePlayer(ctx *Context) *actor.Player {
	if ctx == nil {
		return nil
	}
	if ctx.TargetPlayer != nil {
		return ctx.TargetPlayer
	}
	return ctx.Player
}

func activeHero(ctx *Context) *actor.Hero {
	if ctx == nil {
		return nil
	}
	if ctx.TargetHero != nil {
		return ctx.TargetHero
	}
	if ctx.Player == nil {
		return nil
	}
	if ctx.Player.MyHero != nil {
		return ctx.Player.MyHero
	}
	return ctx.Player.HeroRecord
}

// playerManagerCountOnMap 统计指定地图上的在线角色数量。
func playerManagerCountOnMap(mapName string) int {
	count := 0
	for _, p := range actor.GetPlayerManager().GetAllPlayers() {
		if p != nil && p.Alive && strings.EqualFold(p.MapName, mapName) {
			count++
		}
	}
	return count
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (se *ScriptEngine) doAddSkill(params []string, ctx *Context) {
	if ctx == nil || len(params) < 1 {
		return
	}
	name := params[0]
	level := 1
	if len(params) > 1 {
		if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
			level = v
		}
	}
	magic := skill.DefaultMagicManager.FindByName(name)
	if magic == nil {
		return
	}

	hero := activeHero(ctx)
	if hero != nil {
		for _, m := range hero.MagicList {
			if m != nil && m.MagIdx == magic.MagicID {
				m.Level = uint8(level)
				return
			}
		}
		hero.MagicList = append(hero.MagicList, &protocol.THumMagic{
			MagIdx: magic.MagicID,
			Level:  uint8(level),
		})
		if actor.OnHeroRecordChanged != nil {
			actor.OnHeroRecordChanged(ctx.Player)
		}
		return
	}

	player := activePlayer(ctx)
	if player == nil {
		return
	}
	for _, m := range player.MagicList {
		if m != nil && m.MagIdx == magic.MagicID {
			m.Level = uint8(level)
			return
		}
	}
	player.AddMagic(&protocol.THumMagic{MagIdx: magic.MagicID, Level: uint8(level)})
}

func parseScriptSigned(params []string) (int, string, bool) {
	if len(params) < 1 {
		return 0, "", false
	}
	op := "="
	value := params[0]
	if len(params) >= 2 {
		switch params[0] {
		case "+", "-", "=":
			op = params[0]
			value = params[1]
		}
	}
	v, err := strconv.Atoi(value)
	if err != nil {
		return 0, "", false
	}
	return v, op, true
}

func applySigned(current int, value int, op string) int {
	switch op {
	case "+":
		return current + value
	case "-":
		return current - value
	default:
		return value
	}
}

func (se *ScriptEngine) doChangeHeroLevel(params []string, ctx *Context) {
	value, op, ok := parseScriptSigned(params)
	if !ok {
		return
	}
	hero := activeHero(ctx)
	if hero != nil {
		level := applySigned(int(hero.Level), value, op)
		if level < 0 {
			level = 0
		}
		if level > 65535 {
			level = 65535
		}
		hero.Level = int32(level)
		hero.RecalculateAbility()
		if hero.HP > hero.MaxHP {
			hero.HP = hero.MaxHP
		}
		if hero.MP > hero.MaxMP {
			hero.MP = hero.MaxMP
		}
		if actor.OnHeroRecordChanged != nil && ctx.Player != nil {
			actor.OnHeroRecordChanged(ctx.Player)
		}
		return
	}
	player := activePlayer(ctx)
	if player == nil {
		return
	}
	level := applySigned(int(player.Level), value, op)
	if level < 1 {
		level = 1
	}
	player.Level = int32(level)
}

func (se *ScriptEngine) doChangeHumanStat(command string, params []string, ctx *Context) {
	value, op, ok := parseScriptSigned(params)
	if !ok {
		return
	}
	hero := activeHero(ctx)
	if hero != nil {
		if command == "HUMANHP" {
			maxHP := applySigned(int(hero.MaxHP), value, op)
			if maxHP < 1 {
				maxHP = 1
			}
			hero.MaxHP = int32(maxHP)
			if hero.HP > hero.MaxHP {
				hero.HP = hero.MaxHP
			}
		} else {
			maxMP := applySigned(int(hero.MaxMP), value, op)
			if maxMP < 1 {
				maxMP = 1
			}
			hero.MaxMP = int32(maxMP)
			if hero.MP > hero.MaxMP {
				hero.MP = hero.MaxMP
			}
		}
		if actor.OnHeroRecordChanged != nil && ctx.Player != nil {
			actor.OnHeroRecordChanged(ctx.Player)
		}
		return
	}
	player := activePlayer(ctx)
	if player == nil {
		return
	}
	if command == "HUMANHP" {
		player.MaxHP = int32(applySigned(int(player.MaxHP), value, op))
		if player.MaxHP < 1 {
			player.MaxHP = 1
		}
		if player.HP > player.MaxHP {
			player.HP = player.MaxHP
		}
	} else {
		player.MaxMP = int32(applySigned(int(player.MaxMP), value, op))
		if player.MaxMP < 1 {
			player.MaxMP = 1
		}
		if player.MP > player.MaxMP {
			player.MP = player.MaxMP
		}
	}
}

func (se *ScriptEngine) doSendColorMsg(params []string, ctx *Context) {
	if ctx == nil || len(params) == 0 {
		return
	}

	fg, bg := byte(0), byte(0)
	text := strings.Join(params, " ")
	if len(params) >= 4 {
		if _, err := strconv.Atoi(params[0]); err == nil {
			fg = byte(atoiDefault(params[1], 0))
			bg = byte(atoiDefault(params[2], 0))
			text = strings.Join(params[3:], " ")
		}
	}
	text = substituteVariables(text, ctx)
	_ = bg
	ctx.SystemWithColor(text, fg)
}

func (se *ScriptEngine) doChangeJob(params []string, ctx *Context) {
	if ctx == nil || len(params) < 1 {
		return
	}
	player := activePlayer(ctx)
	if player == nil {
		return
	}
	switch strings.ToLower(params[0]) {
	case "warrior", "warr", "war", "0":
		player.Job = actor.JobWarr
	case "wizard", "wiz", "1":
		player.Job = actor.JobWizard
	case "taoist", "taos", "tao", "2":
		player.Job = actor.JobTaos
	default:
		return
	}
	player.RecalculateAbility()
}

func (se *ScriptEngine) doGive(params []string, ctx *Context) {
	if ctx == nil || len(params) < 1 {
		return
	}

	if ctx.TargetHero != nil && !strings.EqualFold(params[0], "GOLD") {
		count := 1
		if len(params) > 1 {
			if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
				count = v
			}
		}
		for i := 0; i < count && len(ctx.TargetHero.Bag) < protocol.MAXHEROBAGITEM; i++ {
			attr := item.FindItem(params[0])
			if attr == nil {
				continue
			}
			userItem := item.NewUserItem(attr.Index)
			if userItem == nil {
				continue
			}
			userItem.MakeIndex = nextMakeIndex()
			ctx.TargetHero.Bag = append(ctx.TargetHero.Bag, actor.ToActorItem(userItem))
		}
		if actor.OnHeroRecordChanged != nil && ctx.Player != nil {
			actor.OnHeroRecordChanged(ctx.Player)
		}
		return
	}

	player := activePlayer(ctx)
	if player == nil {
		return
	}

	if strings.EqualFold(params[0], "GOLD") {
		amount := 0
		if len(params) > 1 {
			amount, _ = strconv.Atoi(params[1])
		}
		if amount > 0 {
			player.Gold += int32(amount)
			if actor.SendGoldChanged != nil {
				actor.SendGoldChanged(player, player.Gold)
			}
		}
		return
	}

	count := 1
	if len(params) > 1 {
		if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
			count = v
		}
	}

	for i := 0; i < count; i++ {
		attr := item.FindItem(params[0])
		if attr == nil {
			continue
		}
		userItem := item.NewUserItem(attr.Index)
		if userItem == nil {
			continue
		}
		userItem.MakeIndex = nextMakeIndex()
		player.AddItem(actor.ToActorItem(userItem))
	}
}

func (se *ScriptEngine) doTake(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	if ctx.TargetHero != nil && !strings.EqualFold(params[0], "GOLD") {
		count := 1
		if len(params) > 1 {
			if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
				count = v
			}
		}
		for i := 0; i < count; i++ {
			idx := -1
			for j, it := range ctx.TargetHero.Bag {
				if it == nil {
					continue
				}
				attr := item.GetItemByIndex(int(it.Index))
				if attr != nil && strings.EqualFold(attr.Name, params[0]) {
					idx = j
					break
				}
			}
			if idx < 0 {
				break
			}
			ctx.TargetHero.Bag = append(ctx.TargetHero.Bag[:idx], ctx.TargetHero.Bag[idx+1:]...)
		}
		if actor.OnHeroRecordChanged != nil {
			actor.OnHeroRecordChanged(ctx.Player)
		}
		return
	}

	player := ctx.Player

	if strings.EqualFold(params[0], "GOLD") {
		amount := int32(0)
		if len(params) > 1 {
			if v, err := strconv.Atoi(params[1]); err == nil {
				amount = int32(v)
			}
		}
		if amount > 0 && player.Gold >= amount {
			player.Gold -= amount
			if actor.SendGoldChanged != nil {
				actor.SendGoldChanged(player, player.Gold)
			}
		}
		return
	}

	count := 1
	if len(params) > 1 {
		if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
			count = v
		}
	}

	for i := 0; i < count; i++ {
		removed := false
		for idx, it := range player.BagItems {
			if it == nil {
				continue
			}
			attr := item.GetItemByIndex(int(it.Index))
			if attr == nil || !strings.EqualFold(attr.Name, params[0]) {
				continue
			}
			player.BagItems = append(player.BagItems[:idx], player.BagItems[idx+1:]...)
			removed = true
			break
		}
		if !removed {
			return
		}
	}
}

func (se *ScriptEngine) doMake(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	attr := item.FindItem(params[0])
	if attr == nil {
		return
	}

	count := 1
	if len(params) > 1 {
		if v, err := strconv.Atoi(params[1]); err == nil && v > 0 {
			count = v
		}
	}

	for i := 0; i < count; i++ {
		userItem := item.NewUserItem(attr.Index)
		if userItem == nil {
			continue
		}
		userItem.MakeIndex = nextMakeIndex()
		ctx.Player.AddItem(actor.ToActorItem(userItem))
	}
}

func (se *ScriptEngine) doMapMoveCtx(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 3 {
		return
	}

	mapName := strings.TrimSpace(substituteVariables(params[0], ctx))
	if val, ok := ctx.Variables[strings.ToUpper(mapName)]; ok && strings.TrimSpace(val) != "" {
		mapName = strings.TrimSpace(val)
	}
	x, errX := strconv.Atoi(strings.TrimSpace(substituteVariables(params[1], ctx)))
	y, errY := strconv.Atoi(strings.TrimSpace(substituteVariables(params[2], ctx)))
	if errX != nil || errY != nil || mapName == "" {
		return
	}

	if actor.OnMapMove != nil {
		actor.OnMapMove(ctx.Player, mapName, x, y)
		return
	}

	ctx.Player.MapName = mapName
	ctx.Player.X = x
	ctx.Player.Y = y
}

func ctxVarName(name string) string {
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, "$") {
		name = strings.TrimPrefix(name, "$")
	}
	return strings.ToUpper(name)
}

func (se *ScriptEngine) doMov(params []string, ctx *Context) {
	if ctx == nil || len(params) < 2 {
		return
	}
	name := ctxVarName(params[0])
	if name == "" {
		return
	}
	value := substituteVariables(strings.Join(params[1:], " "), ctx)
	if v, ok := ctx.Variables[ctxVarName(value)]; ok && value != "" {
		value = v
	}
	ctx.Variables[name] = value
}

func (se *ScriptEngine) doMovR(params []string, ctx *Context) {
	if ctx == nil || len(params) < 2 {
		return
	}
	name := ctxVarName(params[0])
	if name == "" {
		return
	}
	max := atoiDefault(substituteVariables(params[1], ctx), 0)
	if max <= 0 {
		ctx.Variables[name] = "0"
		return
	}
	ctx.Variables[name] = strconv.Itoa(randInt(max))
}

func (se *ScriptEngine) doIncDec(params []string, ctx *Context, sign int) {
	if ctx == nil || len(params) < 1 {
		return
	}
	name := ctxVarName(params[0])
	if name == "" {
		return
	}
	delta := 1
	if len(params) > 1 {
		delta = atoiDefault(substituteVariables(params[1], ctx), 1)
	}
	current := atoiDefault(ctx.Variables[name], 0)
	ctx.Variables[name] = strconv.Itoa(current + sign*delta)
}

func (se *ScriptEngine) doSetVar(params []string, ctx *Context) {
	if ctx == nil || len(params) < 2 {
		return
	}
	name := ctxVarName(params[0])
	if name == "" {
		return
	}
	value := substituteVariables(strings.Join(params[1:], " "), ctx)
	ctx.Variables[name] = value
}

func (se *ScriptEngine) doUpgrade(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	name := params[0]
	value := int32(1)
	if len(params) > 1 {
		if v, err := strconv.Atoi(params[1]); err == nil {
			value = int32(v)
		}
	}

	for _, it := range ctx.Player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || !strings.EqualFold(attr.Name, name) {
			continue
		}
		userItem := actor.ToUserItem(it)
		std := item.MakeStdItem(attr, nil)
		std.AC += value
		std.DC += value
		std.MC += value
		std.SC += value
		item.UpgradeItemValue(userItem, &std, item.UpgradeAdd)
		*it = *actor.ToActorItem(userItem)
		return
	}
}

func (se *ScriptEngine) doRepair(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	for _, it := range ctx.Player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || !strings.EqualFold(attr.Name, params[0]) {
			continue
		}
		it.Dura = it.DuraMax
		return
	}
}

func (se *ScriptEngine) doDestroy(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	for idx, it := range ctx.Player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || !strings.EqualFold(attr.Name, params[0]) {
			continue
		}
		ctx.Player.BagItems = append(ctx.Player.BagItems[:idx], ctx.Player.BagItems[idx+1:]...)
		return
	}
}

// doClearPet 实现 CLEARPET：解除玩家全部宠物。
func (se *ScriptEngine) doClearPet(ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}

	for _, p := range pet.DefaultPetManager.GetOwnerPets(ctx.Player.ID) {
		if p == nil {
			continue
		}
		p.State = pet.PetStateRest
		p.OwnerID = 0
	}
}

// doRecallGroup 实现 RECALLGROUP：把队伍成员传送到队长身边。
func (se *ScriptEngine) doRecallGroup(ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}

	group := actor.GetGroupManager().GetPlayerGroup(ctx.Player)
	if group == nil {
		return
	}

	for _, member := range group.GetMembers() {
		if member == nil || member == ctx.Player || !member.Alive {
			continue
		}
		member.MapName = ctx.Player.MapName
		member.X = ctx.Player.X
		member.Y = ctx.Player.Y
	}
}

// doSendMsg 实现 SENDMSG <类型> <文本>，类型与 ObjNpc.pas 的 ActionOfLineMsg 一致。
func (se *ScriptEngine) doSendMsg(params []string, ctx *Context) {
	if ctx == nil || len(params) == 0 {
		return
	}

	msgType := 4
	text := strings.Join(params, " ")
	if _, err := strconv.Atoi(params[0]); err == nil && len(params) > 1 {
		msgType = atoiDefault(params[0], 4)
		text = strings.Join(params[1:], " ")
	}

	text = substituteVariables(text, ctx)

	if ctx.TargetPlayer != nil && ctx.TargetPlayer != ctx.Player {
		ctx.TargetPlayer.SendMessage(text)
		return
	}

	playerName := ""
	if ctx.Player != nil {
		playerName = ctx.Player.Name
	}

	switch msgType {
	case 0:
		if ctx.Broadcast != nil {
			ctx.Broadcast(text)
		} else {
			ctx.System(text)
		}
	case 1:
		if ctx.Broadcast != nil {
			ctx.Broadcast("(*) " + text)
		} else {
			ctx.System("(*) " + text)
		}
	case 2:
		if ctx.Broadcast != nil {
			ctx.Broadcast("[" + ctx.NPCName + "]" + text)
		} else {
			ctx.System("[" + ctx.NPCName + "]" + text)
		}
	case 3:
		if ctx.Broadcast != nil {
			ctx.Broadcast("[" + playerName + "]" + text)
		} else {
			ctx.System("[" + playerName + "]" + text)
		}
	case 5, 6, 7:
		ctx.SystemWithColor(text, scriptColor(msgType))
	case 8:
		if ctx.GuildMessage != nil && ctx.Player != nil {
			ctx.GuildMessage(ctx.Player, text)
		} else {
			ctx.System(text)
		}
	default:
		ctx.Say(text)
	}
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

// 客户端系统消息前景色（与 SENDMSG 5/6/7 对应）。
const (
	ColorRed   byte = 1
	ColorGreen byte = 2
	ColorBlue  byte = 3
)

func scriptColor(msgType int) byte {
	switch msgType {
	case 5:
		return ColorRed
	case 6:
		return ColorGreen
	case 7:
		return ColorBlue
	}
	return 0
}

// substituteVariables 替换 %s/%x/%y/%m/%d 占位符。
func substituteVariables(text string, ctx *Context) string {
	if ctx == nil {
		return text
	}

	for {
		start := strings.Index(text, "<$STR(")
		if start < 0 {
			break
		}
		rel := strings.Index(text[start+6:], ")>")
		if rel < 0 {
			break
		}
		name := text[start+6 : start+6+rel]
		value := ctx.Variables[ctxVarName(name)]
		text = text[:start] + value + text[start+6+rel+2:]
	}

	if len(ctx.Variables) > 0 {
		keys := make([]string, 0, len(ctx.Variables))
		for key := range ctx.Variables {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			if len(keys[i]) == len(keys[j]) {
				return keys[i] < keys[j]
			}
			return len(keys[i]) > len(keys[j])
		})
		for _, key := range keys {
			if key == "" {
				continue
			}
			value := ctx.Variables[key]
			text = strings.ReplaceAll(text, "<$"+key+">", value)
			text = strings.ReplaceAll(text, "$"+key, value)
			text = strings.ReplaceAll(text, "<"+key+">", value)
		}
	}

	playerName := ""
	x, y := 0, 0
	mapName := ""
	if ctx.Player != nil {
		playerName = ctx.Player.Name
		x, y = ctx.Player.X, ctx.Player.Y
		mapName = ctx.Player.MapName
	}

	replacer := strings.NewReplacer(
		"%s", playerName,
		"%x", strconv.Itoa(x),
		"%y", strconv.Itoa(y),
		"%m", mapName,
		"%d", ctx.NPCName,
	)
	return replacer.Replace(text)
}

// doSaveGold 实现 SAVEGOLD <数量>：把金币存入仓库。
func (se *ScriptEngine) doSaveGold(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	amount, err := strconv.Atoi(params[0])
	if err != nil || amount <= 0 || int32(amount) > ctx.Player.Gold {
		return
	}

	storage := actor.DefaultStorageManager.CreateStorage(ctx.Player.CharID)
	if storage == nil {
		return
	}

	ctx.Player.Gold -= int32(amount)
	storage.AddGold(int32(amount))
}

// doGetGold 实现 GETGOLD <数量>：从仓库取出金币。
func (se *ScriptEngine) doGetGold(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}

	amount, err := strconv.Atoi(params[0])
	if err != nil || amount <= 0 {
		return
	}

	storage := actor.DefaultStorageManager.GetStorage(ctx.Player.CharID)
	if storage == nil || !storage.RemoveGold(int32(amount)) {
		return
	}

	ctx.Player.Gold += int32(amount)
}

// doViewGold 实现 VIEWGOLD：显示仓库金币。
func (se *ScriptEngine) doViewGold(ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}

	gold := int32(0)
	if storage := actor.DefaultStorageManager.GetStorage(ctx.Player.CharID); storage != nil {
		gold = storage.GetGold()
	}

	ctx.Say(fmt.Sprintf("仓库金币: %d", gold))
}

// doChangeMode 实现 CHANGEMODE <模式> <0|1>：1 管理员、2 超人、3 观察者。
func (se *ScriptEngine) doChangeMode(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 2 {
		return
	}

	mode := atoiDefault(params[0], 0)
	open := atoiDefault(params[1], -1) == 1

	player := ctx.Player

	switch mode {
	case 1:
		player.AdminMode = open
		if open {
			ctx.System("已开启管理员模式")
		} else {
			ctx.System("已关闭管理员模式")
		}
	case 2:
		player.SuperMan = open
		if open {
			ctx.System("已开启超人模式")
		} else {
			ctx.System("已关闭超人模式")
		}
	case 3:
		player.Observer = open
		if open {
			ctx.System("已开启观察者模式")
		} else {
			ctx.System("已关闭观察者模式")
		}
	}
}

// doSetStatus 实现 SETSTATUS <状态编号> <强度> <秒数>。
func (se *ScriptEngine) doSetStatus(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 3 {
		return
	}

	status, errStatus := strconv.Atoi(params[0])
	value, errValue := strconv.Atoi(params[1])
	seconds, errTime := strconv.Atoi(params[2])
	if errStatus != nil || errValue != nil || errTime != nil {
		return
	}

	ctx.Player.MakeStatus(actor.StatusType(status), uint16(value), seconds)
}

var makeIndexSeed int32 = 100000

func nextMakeIndex() int32 {
	makeIndexSeed++
	return makeIndexSeed
}
