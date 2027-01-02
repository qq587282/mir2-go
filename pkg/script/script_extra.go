package script

import (
	"strconv"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func scriptVarValue(token string, ctx *Context) (string, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	if ctx != nil {
		if val, ok := ctx.Variables[ctxVarName(token)]; ok {
			return val, true
		}
	}
	if strings.Contains(token, "$") || strings.Contains(token, "%") {
		return substituteVariables(token, ctx), true
	}
	return token, true
}

func scriptVarInt(token string, ctx *Context) (int, bool) {
	val, ok := scriptVarValue(token, ctx)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, false
	}
	return n, true
}

func scriptValuesEqual(a, b string, ctx *Context) bool {
	va, oka := scriptVarValue(a, ctx)
	vb, okb := scriptVarValue(b, ctx)
	if !oka || !okb {
		return false
	}
	va = strings.TrimSpace(va)
	vb = strings.TrimSpace(vb)
	if ia, errA := strconv.Atoi(va); errA == nil {
		if ib, errB := strconv.Atoi(vb); errB == nil {
			return ia == ib
		}
	}
	return va == vb
}

func (se *ScriptEngine) doReset(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}
	idx := questFlagIndex(params[0])
	if idx < 0 {
		return
	}
	count := 1
	if len(params) > 1 {
		count = atoiDefault(substituteVariables(params[1], ctx), 1)
	}
	for i := 0; i < count; i++ {
		ctx.Player.SetQuestFlag(idx+int32(i), 0)
	}
}

func (se *ScriptEngine) doParam(params []string, ctx *Context, slot int) {
	if ctx == nil || len(params) < 1 {
		return
	}
	value, ok := scriptVarValue(params[0], ctx)
	if !ok {
		value = strings.TrimSpace(substituteVariables(params[0], ctx))
	}
	n := atoiDefault(value, 0)
	switch slot {
	case 1:
		ctx.Param1, ctx.Param1Int = value, n
	case 2:
		ctx.Param2, ctx.Param2Int = value, n
	case 3:
		ctx.Param3, ctx.Param3Int = value, n
	}
}

func (se *ScriptEngine) doMonGen(params []string, ctx *Context) {
	if ctx == nil || len(params) < 1 {
		return
	}
	monName, _ := scriptVarValue(params[0], ctx)
	monName = strings.TrimSpace(monName)
	if monName == "" {
		return
	}
	count := 1
	if len(params) >= 2 {
		if v, ok := scriptVarInt(params[1], ctx); ok && v > 0 {
			count = v
		}
	}
	radius := 0
	if len(params) >= 3 {
		if v, ok := scriptVarInt(params[2], ctx); ok && v >= 0 {
			radius = v
		}
	}

	mapName := strings.TrimSpace(ctx.Param1)
	if mapName == "" || strings.EqualFold(mapName, "SELF") {
		if ctx.NPCMap != "" {
			mapName = ctx.NPCMap
		} else if ctx.Player != nil {
			mapName = ctx.Player.MapName
		}
	}
	if mapName == "" {
		return
	}
	gameMap := gamemap.GetMapManager().GetMap(mapName)
	if gameMap == nil {
		return
	}

	cx, cy := ctx.Param2Int, ctx.Param3Int
	if cx == 0 && cy == 0 && ctx.Player != nil {
		cx, cy = ctx.Player.X, ctx.Player.Y
	}
	if cx == 0 && cy == 0 {
		cx, cy = gameMap.Width/2, gameMap.Height/2
	}

	spawned := 0
	for i := 0; i < count; i++ {
		nx := cx - radius + randInt(radius*2+1)
		ny := cy - radius + randInt(radius*2+1)
		found := gameMap.CanWalk(nx, ny)
		for try := 0; !found && try < 10; try++ {
			tx := cx - radius + randInt(radius*2+1)
			ty := cy - radius + randInt(radius*2+1)
			if gameMap.CanWalk(tx, ty) {
				nx, ny = tx, ty
				found = true
			}
		}
		if !found {
			continue
		}
		mon := actor.NewMonsterFromTemplate(monName)
		if mon == nil {
			continue
		}
		mon.MapName = gameMap.MapName
		mon.X, mon.Y = nx, ny
		mon.HomeX, mon.HomeY = nx, ny
		actor.GetMonsterManager().AddMonster(mon)
		gameMap.AddMonster(mon)
		mon.BroadcastAppear()
		spawned++
	}
	_ = spawned
}

func (se *ScriptEngine) doMonClear(params []string, ctx *Context) {
	if len(params) < 1 {
		return
	}
	mapName := strings.TrimSpace(substituteVariables(params[0], ctx))
	if val, ok := scriptVarValue(mapName, ctx); ok {
		mapName = strings.TrimSpace(val)
	}
	gameMap := gamemap.GetMapManager().GetMap(mapName)
	if gameMap == nil {
		return
	}
	for _, obj := range gameMap.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || mon == nil || !mon.Alive {
			continue
		}
		mon.NoDropItem = true
		mon.NoGold = true
		mon.Die()
	}
}

func (se *ScriptEngine) doMapAction(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}
	mapName, ok := scriptVarValue(params[0], ctx)
	if !ok || strings.TrimSpace(mapName) == "" {
		return
	}
	mapName = strings.TrimSpace(mapName)
	if actor.OnExchangeMap != nil {
		actor.OnExchangeMap(ctx.Player, mapName)
		return
	}
	ctx.Player.MapName = mapName
	ctx.Player.X, ctx.Player.Y = 0, 0
}

func (se *ScriptEngine) doTimeRecall(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}
	minutes := 0
	if len(params) > 0 {
		minutes = atoiDefault(substituteVariables(params[0], ctx), 0)
	}
	if minutes <= 0 {
		return
	}
	player := ctx.Player
	player.TimeRecallEnabled = true
	player.TimeRecallMap = player.MapName
	player.TimeRecallX = player.X
	player.TimeRecallY = player.Y
	player.TimeRecallAt = time.Now().Add(time.Duration(minutes) * time.Minute)
}

func (se *ScriptEngine) doBreakTimeRecall(ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}
	ctx.Player.TimeRecallEnabled = false
}

func (se *ScriptEngine) doRecallMap(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}
	sourceName, ok := scriptVarValue(params[0], ctx)
	if !ok {
		return
	}
	source := gamemap.GetMapManager().GetMap(strings.TrimSpace(sourceName))
	if source == nil {
		return
	}
	destMap := ctx.NPCMap
	if destMap == "" {
		destMap = ctx.Player.MapName
	}
	count := 0
	for _, obj := range source.GetPlayers() {
		p, ok := obj.(*actor.Player)
		if !ok || p == nil || p == ctx.Player {
			continue
		}
		if actor.OnExchangeMap != nil {
			actor.OnExchangeMap(p, destMap)
		} else {
			p.MapName = destMap
			p.X, p.Y = 0, 0
		}
		count++
		if count > 20 {
			break
		}
	}
}

func (se *ScriptEngine) doTakeW(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}
	name, _ := scriptVarValue(params[0], ctx)
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	count := 1
	if len(params) > 1 {
		if v, ok := scriptVarInt(params[1], ctx); ok && v > 0 {
			count = v
		}
	}
	player := ctx.Player
	changed := false
	for i := range player.UseItems {
		if count <= 0 {
			break
		}
		it := &player.UseItems[i]
		if it.MakeIndex == 0 {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || !strings.EqualFold(attr.Name, name) {
			continue
		}
		*it = actor.TItem{}
		count--
		changed = true
	}
	if changed {
		player.RecalculateAbility()
		if SendUseItemsFunc != nil {
			SendUseItemsFunc(player)
		}
	}
}

func (se *ScriptEngine) doPlayDice(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 {
		return
	}
	count := atoiDefault(substituteVariables(params[0], ctx), 0)
	if count <= 0 {
		return
	}
	label := ""
	if len(params) > 1 {
		label = strings.TrimSpace(substituteVariables(params[1], ctx))
	}
	var dice [10]byte
	for i := 0; i < 10; i++ {
		v := atoiDefault(ctx.Variables["D"+strconv.Itoa(i)], 0)
		if v < 0 {
			v = 0
		}
		if v > 255 {
			v = 255
		}
		dice[i] = byte(v)
	}
	hook := SendPlayDiceFunc
	if hook == nil {
		return
	}
	hook(ctx.Player, ctx.NPCID, count, dice, label)
	ctx.Closed = true
}

func (se *ScriptEngine) doGmExecute(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil || len(params) < 1 || ExecuteGMCommandFunc == nil {
		return
	}
	args := make([]string, 0, len(params))
	for i, p := range params {
		v := substituteVariables(p, ctx)
		if i > 0 && strings.EqualFold(v, "self") {
			v = ctx.Player.Name
		}
		args = append(args, v)
	}
	cmd := "@" + strings.TrimLeft(args[0], "@")
	if len(args) > 1 {
		cmd += " " + strings.Join(args[1:], " ")
	}
	ExecuteGMCommandFunc(ctx.Player, cmd)
}

func (se *ScriptEngine) doTakeCheckItem(ctx *Context) {
	if ctx == nil || ctx.Player == nil || ctx.LastCheckItemMakeIndex == 0 {
		return
	}
	player := ctx.Player
	makeIndex := ctx.LastCheckItemMakeIndex
	if ctx.LastCheckItemEquip >= 0 && ctx.LastCheckItemEquip < len(player.UseItems) {
		it := &player.UseItems[ctx.LastCheckItemEquip]
		if it.MakeIndex == makeIndex {
			*it = actor.TItem{}
			player.RecalculateAbility()
			if SendUseItemsFunc != nil {
				SendUseItemsFunc(player)
			}
			ctx.LastCheckItemMakeIndex = 0
			ctx.LastCheckItemEquip = -1
			return
		}
	}
	for i, it := range player.BagItems {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		player.BagItems = append(player.BagItems[:i], player.BagItems[i+1:]...)
		if SendDelItemFunc != nil {
			SendDelItemFunc(player, it)
		}
		break
	}
	ctx.LastCheckItemMakeIndex = 0
	ctx.LastCheckItemEquip = -1
}
