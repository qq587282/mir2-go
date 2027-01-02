package script

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

type ScriptCommand string

const (
	CMD_GIVE           = "GIVE"
	CMD_TAKE           = "TAKE"
	CMD_GOLD           = "GOLD"
	CMD_SET            = "SET"
	CMD_RESET          = "RESET"
	CMD_BREAK          = "BREAK"
	CMD_CLOSE          = "CLOSE"
	CMD_GOTO           = "GOTO"
	CMD_SAY            = "SAY"
	CMD_NOSAY          = "NOSAY"
	CMD_IF             = "IF"
	CMD_ELSE           = "ELSE"
	CMD_ENDIF          = "ENDIF"
	CMD_SLEEP          = "SLEEP"
	CMD_CALL           = "CALL"
	CMD_RETURN         = "RETURN"
	CMD_LOADVAR        = "LOADVAR"
	CMD_SAVEVAR        = "SAVEVAR"
	CMD_EQUAL          = "EQUAL"
	CMD_NOTEQUAL       = "NOTEQUAL"
	CMD_LARGE          = "LARGE"
	CMD_SMALL          = "SMALL"
	CMD_RANDOM         = "RANDOM"
	CMD_DELAYGOTO      = "DELAYGOTO"
	CMD_TIMER          = "TIMER"
	CMD_CHECK          = "CHECK"
	CMD_CLEAR          = "CLEAR"
	CMD_ADD            = "ADD"
	CMD_SUB            = "SUB"
	CMD_MUL            = "MUL"
	CMD_DIV            = "DIV"
	CMD_MOV            = "MOV"
	CMD_INC            = "INC"
	CMD_DEC            = "DEC"
	CMD_POW            = "POW"
	CMD_PERFORM        = "PERFORM"
	CMD_CREATEGROUP    = "CREATEGROUP"
	CMD_ADDGROUP       = "ADDGROUP"
	CMD_DELGROUP       = "DELGROUP"
	CMD_GROUPLIST      = "GROUPLIST"
	CMD_MAPMOVE        = "MAPMOVE"
	CMD_MAP            = "MAP"
	CMD_MONSTER        = "MONSTER"
	CMD_ITEM           = "ITEM"
	CMD_GIVEITEM       = "GIVEITEM"
	CMD_TAKEITEM       = "TAKEITEM"
	CMD_ADDGOLD        = "ADDGOLD"
	CMD_TAKEGOLD       = "TAKEGOLD"
	CMD_SETPK          = "SETPK"
	CMD_SETLEVEL       = "SETLEVEL"
	CMD_SETSKILL       = "SETSKILL"
	CMD_GIVEHERO       = "GIVEHERO"
	CMD_GIVEHORSE      = "GIVEHORSE"
	CMD_TAKEHORSE      = "TAKEHORSE"
	CMD_SETSTATUS      = "SETSTATUS"
	CMD_CLEARSTATUS    = "CLEARSTATUS"
	CMD_SENDMSG        = "SENDMSG"
	CMD_SENDTIMERMSG   = "SENDTIMERMSG"
	CMD_SENDUPGRADEmsg = "SENDUPGRADEmsg"
	CMD_SENDDEALMENU   = "SENDDEALMENU"
	CMD_OPENSHOP       = "OPENSHOP"
	CMD_RECALLGROUP    = "RECALLGROUP"
	CMD_CLEARLIST      = "CLEARLIST"
	CMD_FORMATMSG      = "FORMATMSG"
	CMD_CHANGEMODE     = "CHANGEMODE"
	CMD_GIVEEX         = "GIVEEX"
	CMD_TAKEEX         = "TAKEEX"
	CMD_CHECKEX        = "CHECKEX"
	CMD_REVIVE         = "REVIVE"
	CMD_MAKE           = "MAKE"
	CMD_UPGRADE        = "UPGRADE"
	CMD_REPAIR         = "REPAIR"
	CMD_DESTROY        = "DESTROY"
	CMD_CLEARPET       = "CLEARPET"
	CMD_CLEARHERO      = "CLEARHERO"
	CMD_CLEARSKILL     = "CLEARSKILL"
	CMD_TEST           = "TEST"
	CMD_TESTEX         = "TESTEX"
	CMD_RESETVAR       = "RESETVAR"
	CMD_GETRANDOM      = "GETRANDOM"
	CMD_SETVAR         = "SETVAR"
	CMD_GETVAR         = "GETVAR"
	CMD_CMPVAR         = "CMPVAR"
	CMD_DELAY          = "DELAY"
	CMD_GETITEM        = "GETITEM"
	CMD_GM             = "GM"
	CMD_KICK           = "KICK"
	CMD_CLOSEALL       = "CLOSEALL"
)

type Condition struct {
	Type    string
	Params  []string
	Negated bool
	Target  string
}

type Action struct {
	Command string
	Params  []string
}

type QuestInfo struct {
	boQuest    bool
	QuestList  []QuestCondition
	RecordList []string
	nQuest     int
}

type QuestCondition struct {
	Flag  uint16
	Value byte
}

type ScriptLine struct {
	LineNum    int
	Label      string
	Command    string
	Params     []string
	Conditions []Condition
	Actions    []Action
	IsJump     bool
	JumpLabel  string
	Target     string
}

type Script struct {
	Name      string
	FileName  string
	Lines     []ScriptLine
	Labels    map[string]int
	Variables map[string]interface{}
}

type ScriptEngine struct {
	Scripts   map[string]*Script
	CurScript *Script
	CurLine   int
	Variables map[string]interface{}
	callDepth int
}

func NewScriptEngine() *ScriptEngine {
	return &ScriptEngine{
		Scripts:   make(map[string]*Script),
		Variables: make(map[string]interface{}),
	}
}

// scriptCommands 是 #SAY 块终止判定使用的命令关键字集合。
var scriptCommands = map[string]bool{
	"BUTTON": true, "GIVE": true, "TAKE": true, "MAKE": true, "CLOSE": true, "BREAK": true,
	"GOTO": true, "SAY": true, "IF": true, "ELSE": true, "ENDIF": true, "MAPMOVE": true,
	"SENDMSG": true, "SETVAR": true, "GETVAR": true, "CMPVAR": true, "KICK": true,
	"UPGRADE": true, "REPAIR": true, "DESTROY": true, "CALL": true, "RETURN": true,
	"PERFORM": true, "DELAY": true, "OPENSHOP": true, "SENDDEALMENU": true,
	"SENDUPGRADEMSG": true, "REVIVE": true, "GIVEHORSE": true, "TAKEHORSE": true,
	"GIVEHERO": true, "CLEARHERO": true, "CREATEHERO": true, "DELETEHERO": true, "CLEARSKILL": true, "SETSTATUS": true,
	"CLEARSTATUS": true, "TIMEOPEN": true, "TIMECLOSE": true, "SAVEGOLD": true,
	"GETGOLD": true, "VIEWGOLD": true, "RECALLGROUP": true, "CLEARPET": true,
	"FORMATMSG": true, "CHANGEMODE": true, "ACT": true, "ELSEACT": true, "NOSAY": true,
	"MARRY": true, "DIVORCE": true, "SET": true, "SETFLAG": true,
	"ROBOT_AUTORUN": true, "AUTORUN": true,
	"MESSAGEBOX": true, "GAMEPOINT": true, "CHECKGAMEPOINT": true,
	"CHECKONLINE": true, "CHECKMAPNAME": true,
	"SENDCOLORMSG": true, "CHANGEJOB": true, "EXCHANGEMAP": true, "HEROLOGOUT": true, "ADDSKILL": true,
	"ADDBATCH": true, "BATCHMOVE": true, "BATCHDELAY": true,
	"DAYTIME": true, "DAYOFWEEK": true, "ISADMIN": true,
	"GOHOME": true, "CHECKDURAEVA": true,
	"MOV": true, "MOVR": true, "INC": true, "DEC": true,
	"GETDUELMAP": true, "CLEARDUELMAP": true, "GETDUELITEMS": true,
	"CHANGEITEMS": true, "CHANGEITEMNEWADDVALUE": true, "LOCK": true, "UNLOCK": true,
	"EQUAL": true, "LARGE": true, "SMALL": true, "GENDER": true, "HOUR": true, "MIN": true,
	"RESET": true, "PARAM1": true, "PARAM2": true, "PARAM3": true,
	"MONGEN": true, "MONCLEAR": true, "MAP": true,
	"TIMERECALL": true, "BREAKTIMERECALL": true, "RECALLMAP": true,
	"TAKEW": true, "PLAYDICE": true, "GMEXECUTE": true, "TAKECHECKITEM": true,
	"ISTAKEITEM": true, "CHECKUNIT": true, "CHECKGROUPJOBBALANCE": true,
	"SUM": true, "OPENUSERMARKET": true, "STARTTAKEGOLD": true,
}

func isScriptCommand(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}
	first := strings.ToUpper(fields[0])
	if strings.HasPrefix(first, "HERO.") {
		return true
	}
	return scriptCommands[first]
}

func (se *ScriptEngine) LoadScript(filename string) (*Script, error) {
	script := &Script{
		Name:      filename,
		FileName:  filename,
		Lines:     make([]ScriptLine, 0),
		Labels:    make(map[string]int),
		Variables: make(map[string]interface{}),
	}

	se.Scripts[filename] = script
	return script, nil
}

func (se *ScriptEngine) ParseScript(filename, content string) (*Script, error) {
	script := &Script{
		Name:      filename,
		FileName:  filename,
		Lines:     make([]ScriptLine, 0),
		Labels:    make(map[string]int),
		Variables: make(map[string]interface{}),
	}

	lines := strings.Split(content, "\n")
	seenLabel := false
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			label := strings.Trim(line, "[]")
			label = strings.TrimPrefix(label, "@")
			script.Labels[label] = i
			seenLabel = true
			continue
		}

		// #SAY 块：紧随其后的纯文本行都属于同一段对话
		if strings.HasPrefix(line, "#SAY") {
			text := strings.TrimSpace(strings.TrimPrefix(line, "#SAY"))
			params := make([]string, 0, 4)
			if text != "" {
				params = append(params, strings.TrimRight(text, "\\"))
			}
			for i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if next == "" || strings.HasPrefix(next, "#") || strings.HasPrefix(next, "@") ||
					strings.HasPrefix(next, "[") || strings.HasPrefix(next, ";") ||
					isScriptCommand(next) {
					break
				}
				params = append(params, strings.TrimRight(next, "\\"))
				i++
			}
			script.Lines = append(script.Lines, ScriptLine{LineNum: i, Command: "SAY", Params: params})
			continue
		}

		if strings.HasPrefix(strings.ToUpper(line), "#ELSESAY") {
			text := strings.TrimSpace(line[len("#ELSESAY"):])
			params := make([]string, 0, 4)
			if text != "" {
				params = append(params, strings.TrimRight(text, "\\"))
			}
			for i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if next == "" || strings.HasPrefix(next, "#") || strings.HasPrefix(next, "@") ||
					strings.HasPrefix(next, "[") || strings.HasPrefix(next, ";") ||
					isScriptCommand(next) {
					break
				}
				params = append(params, strings.TrimRight(next, "\\"))
				i++
			}
			script.Lines = append(script.Lines,
				ScriptLine{LineNum: i, Command: "ELSE"},
				ScriptLine{LineNum: i, Command: "SAY", Params: params},
			)
			continue
		}

		// 标准 Mir2 脚本：`#IF` 单独一行，条件在其后的若干行，直到 #ACT/#SAY 等
		if strings.HasPrefix(strings.ToUpper(line), "#IF") {
			rest := strings.TrimSpace(line[3:])
			condParts := make([]string, 0, 4)
			if rest != "" {
				condParts = append(condParts, rest)
			} else {
				for i+1 < len(lines) {
					next := strings.TrimSpace(lines[i+1])
					if next == "" {
						i++
						continue
					}
					if strings.HasPrefix(next, ";") {
						break
					}
					if !isConditionLine(next) {
						break
					}
					condParts = append(condParts, next)
					i++
				}
			}
			script.Lines = append(script.Lines, ScriptLine{
				LineNum:    i,
				Command:    "IF",
				Conditions: se.parseConditions(strings.Join(condParts, " ")),
			})
			continue
		}

		// S0.GIVE xxx / S0.SENDMSG 等针对字符串变量指向玩家的命令
		if fields := strings.Fields(line); len(fields) > 0 {
			if target, _, ok := splitTargetPrefix(fields[0]); ok {
				if idx := strings.Index(line, "."); idx > 0 {
					if parsed, err := se.parseLine(strings.TrimSpace(line[idx+1:]), i); err == nil && parsed != nil {
						parsed.Target = target
						script.Lines = append(script.Lines, *parsed)
						continue
					}
				}
			}
		}

		// 标准 Mir2 脚本：标签后的纯文本行等同于 SAY（标签前的价格/商品表等元数据忽略）
		if seenLabel && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "@") &&
			!strings.HasPrefix(line, "[") && !strings.HasPrefix(line, "(") &&
			!isScriptCommand(line) {
			text := strings.TrimRight(line, "\\")
			for strings.HasSuffix(strings.TrimSpace(line), "\\") && i+1 < len(lines) {
				i++
				line = strings.TrimSpace(lines[i])
				text += " " + strings.TrimRight(line, "\\")
			}
			text = strings.TrimSpace(text)
			if text != "" {
				script.Lines = append(script.Lines, ScriptLine{
					LineNum: i,
					Command: "SAY",
					Params:  []string{text},
				})
			}
			continue
		}

		// 按钮行：<Sell/@sell> 或 <Ok>
		if strings.HasPrefix(line, "<") && strings.HasSuffix(line, ">") {
			for _, part := range parseButtonLine(line) {
				script.Lines = append(script.Lines, ScriptLine{
					LineNum: i,
					Command: "BUTTON",
					Params:  []string{part},
				})
			}
			continue
		}

		parsed, err := se.parseLine(line, i)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		if parsed != nil {
			script.Lines = append(script.Lines, *parsed)
		}
	}

	se.Scripts[filename] = script
	return script, nil
}

func (se *ScriptEngine) parseLine(line string, lineNum int) (*ScriptLine, error) {
	parsed := &ScriptLine{
		LineNum: lineNum,
	}

	if strings.HasPrefix(line, "@") {
		parts := strings.SplitN(line, " ", 2)
		parsed.Command = strings.TrimPrefix(parts[0], "@")
		if len(parts) > 1 {
			parsed.Params = se.parseParams(parts[1])
		}
		return parsed, nil
	}

	if strings.HasPrefix(line, "#") {
		if strings.HasPrefix(line, "#IF") {
			parsed.Command = "IF"
			rest := strings.TrimPrefix(line, "#IF")
			rest = strings.TrimSpace(rest)
			parsed.Conditions = se.parseConditions(rest)
			return parsed, nil
		}

		if strings.HasPrefix(line, "#ACT") || strings.HasPrefix(line, "#ELSEACT") ||
			strings.HasPrefix(line, "#ELSE") || strings.HasPrefix(line, "#ENDIF") {
			parsed.Command = strings.TrimPrefix(strings.TrimSpace(line), "#")
			return parsed, nil
		}

		if strings.HasPrefix(line, "#SAY") {
			parsed.Command = "SAY"
			parsed.Params = []string{strings.TrimPrefix(line, "#SAY ")}
			return parsed, nil
		}

		if strings.HasPrefix(line, "#ELSE") {
			parsed.Command = "ELSE"
			return parsed, nil
		}
	}

	parts := strings.SplitN(line, " ", 2)
	parsed.Command = strings.ToUpper(parts[0])
	if len(parts) > 1 {
		parsed.Params = se.parseParams(parts[1])
	}

	return parsed, nil
}

func (se *ScriptEngine) parseParams(params string) []string {
	var result []string
	var current strings.Builder
	inQuote := false

	for _, ch := range params {
		if ch == '"' {
			inQuote = !inQuote
			continue
		}
		if ch == ' ' && !inQuote {
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteRune(ch)
	}

	if current.Len() > 0 {
		result = append(result, current.String())
	}

	return result
}

// splitTargetPrefix 解析 `S0.GIVE` 形式的目标前缀。
func splitTargetPrefix(token string) (target, rest string, ok bool) {
	upper := strings.ToUpper(token)
	if strings.HasPrefix(upper, "HERO.") {
		return "HERO", token[5:], true
	}
	if len(token) < 4 || (token[0] != 'S' && token[0] != 's') {
		return "", token, false
	}
	i := 1
	for i < len(token) && token[i] >= '0' && token[i] <= '9' {
		i++
	}
	if i == 1 || i >= len(token) || token[i] != '.' {
		return "", token, false
	}
	return strings.ToUpper(token[:i]), token[i+1:], true
}

// parseButtonLine 解析 `<Sell/@sell><Ok/@ok>` 形式的按钮行。
func parseButtonLine(line string) []string {
	var buttons []string
	rest := line
	for {
		start := strings.Index(rest, "<")
		if start < 0 {
			break
		}
		end := strings.Index(rest[start:], ">")
		if end < 0 {
			break
		}
		end += start
		content := strings.TrimSpace(rest[start+1 : end])
		label := content
		if idx := strings.LastIndex(content, "/"); idx >= 0 {
			label = content[idx+1:]
		}
		label = strings.TrimSpace(label)
		if label != "" {
			buttons = append(buttons, label)
		}
		rest = rest[end+1:]
	}
	return buttons
}

var conditionKeywords = map[string]bool{
	"EQUAL": true, "LARGE": true, "SMALL": true, "GENDER": true, "HOUR": true, "MIN": true,
	"DAYTIME": true, "DAYOFWEEK": true, "ISADMIN": true, "HAVEHERO": true, "GETDUELMAP": true,
	"CMPVAR": true, "ISTAKEITEM": true, "RANDOM": true, "CHECK": true,
	"CHECKGROUPJOBBALANCE": true, "UNIT": true,
}

func isConditionKeyword(token string) bool {
	token = strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(token), "!"))
	if _, rest, ok := splitTargetPrefix(token); ok {
		token = rest
	}
	token = strings.TrimPrefix(token, "!")
	if conditionKeywords[token] {
		return true
	}
	return strings.HasPrefix(token, "CHECK") || strings.HasPrefix(token, "RANDOM")
}

// isConditionLine 判断一行是否为 `#IF` 后的条件行。
func isConditionLine(line string) bool {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
		return false
	}

	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}

	first := strings.ToLower(strings.TrimPrefix(fields[0], "!"))
	if first == "and" || first == "or" {
		return true
	}
	return isConditionKeyword(fields[0])
}

func (se *ScriptEngine) parseConditions(condStr string) []Condition {
	var conditions []Condition

	condStr = strings.TrimSpace(condStr)
	if condStr == "" {
		return conditions
	}

	parts := strings.Fields(condStr)
	for i := 0; i < len(parts); {
		token := strings.ToUpper(parts[i])
		if token == "AND" || token == "OR" {
			i++
			continue
		}
		cond := Condition{Type: token}
		if target, rest, ok := splitTargetPrefix(token); ok {
			cond.Target = target
			cond.Type = rest
		}
		if strings.HasPrefix(cond.Type, "!") {
			cond.Negated = true
			cond.Type = strings.TrimPrefix(cond.Type, "!")
		}
		i++
		for i < len(parts) {
			upper := strings.ToUpper(parts[i])
			if upper == "AND" || upper == "OR" || isConditionKeyword(parts[i]) {
				break
			}
			cond.Params = append(cond.Params, parts[i])
			i++
		}
		conditions = append(conditions, cond)
	}

	return conditions
}

func (se *ScriptEngine) ExecuteScript(scriptName string) error {
	script, ok := se.Scripts[scriptName]
	if !ok {
		return fmt.Errorf("script not found: %s", scriptName)
	}

	se.CurScript = script
	se.CurLine = 0

	return se.runScript(script)
}

func (se *ScriptEngine) runScript(script *Script) error {
	for se.CurLine < len(script.Lines) {
		line := script.Lines[se.CurLine]

		switch line.Command {
		case "IF":
			if !se.checkConditions(line.Conditions) {
				se.skipToEndif()
			}
		case "ELSE":
			se.skipToEndif()
		case "ENDIF":
		case "SAY":
			fmt.Println(strings.Join(line.Params, " "))
		case "GOTO":
			if len(line.Params) > 0 {
				if target, ok := script.Labels[line.Params[0]]; ok {
					se.CurLine = target
					continue
				}
			}
		case "GIVE":
			fmt.Printf("Give: %v\n", line.Params)
		case "TAKE":
			fmt.Printf("Take: %v\n", line.Params)
		case "CLOSE":
			return nil
		case "BREAK":
			return nil
		case "SENDMSG":
			se.sendMessage(strings.Join(line.Params, " "))
		case "GIVEEX":
			se.giveEx(line.Params)
		case "TAKEEX":
			se.takeEx(line.Params)
		case "MAPMOVE":
			se.mapMove(line.Params)
		case "MAP":
			se.showMap(line.Params)
		case "MONSTER":
			se.spawnMonster(line.Params)
		case "RECALLGROUP":
			se.recallGroup(line.Params)
		case "CLEARPET":
			se.clearPet(line.Params)
		case "CLEARHERO":
			se.clearHero(line.Params)
		case "CLEARSKILL":
			se.clearSkill(line.Params)
		case "KICK":
			se.kickPlayer(line.Params)
		case "MAKE":
			se.makeItem(line.Params)
		case "UPGRADE":
			se.upgradeItem(line.Params)
		case "REPAIR":
			se.repairItem(line.Params)
		case "DESTROY":
			se.destroyItem(line.Params)
		case "SETVAR":
			se.setVar(line.Params)
		case "GETVAR":
			se.getVar(line.Params)
		case "CMPVAR":
			se.cmpVar(line.Params)
		case "DELAY":
			se.delayAction(line.Params)
		case "GM":
			se.gmCommand(line.Params)
		}

		se.CurLine++
	}

	return nil
}

func (se *ScriptEngine) checkConditions(conditions []Condition) bool {
	for _, cond := range conditions {
		result := se.evaluateCondition(cond)
		if cond.Negated {
			result = !result
		}
		if !result {
			return false
		}
	}
	return true
}

func (se *ScriptEngine) evaluateCondition(cond Condition) bool {
	switch cond.Type {
	case "CHECKLEVELEX":
		if len(cond.Params) < 2 {
			return false
		}
		op := cond.Params[0]
		val, err := strconv.Atoi(cond.Params[1])
		if err != nil {
			return false
		}
		return se.compareInt(10, val, op)

	case "CHECKGOLD":
		if len(cond.Params) < 2 {
			return false
		}
		op := cond.Params[0]
		val, err := strconv.ParseInt(cond.Params[1], 10, 64)
		if err != nil {
			return false
		}
		return se.compareInt(1000, int(val), op)

	case "CHECKNAMELIST":
		return false

	case "RANDOM":
		if len(cond.Params) < 1 {
			return false
		}
		rate, err := strconv.Atoi(cond.Params[0])
		if err != nil {
			return false
		}
		return rand.Intn(100) < rate

	case "CHECKITEM":
		return se.checkPlayerItem(cond.Params)

	case "CHECKGENDER":
		if len(cond.Params) < 1 {
			return false
		}
		return se.checkGender(cond.Params[0])

	case "CHECKJOB":
		if len(cond.Params) < 1 {
			return false
		}
		return se.checkJob(cond.Params[0])

	case "CHECKDAY":
		if len(cond.Params) < 1 {
			return false
		}
		return se.checkDay(cond.Params[0])

	case "CHECKHOUR":
		if len(cond.Params) < 1 {
			return false
		}
		return se.checkHour(cond.Params[0])

	case "CHECKVAR":
		return se.checkVar(cond.Params)

	case "CHECKGROUP":
		return se.checkGroup()

	case "CHECKINMAP":
		return se.checkInMap(cond.Params)

	case "CHECKONLINE":
		return se.checkOnline(cond.Params)

	case "CHECKPKPOINT":
		return se.checkPKPoint(cond.Params)

	case "CHECKDEAD":
		return se.checkDead(cond.Params)

	case "CHECKCASTLE":
		return se.checkCastle(cond.Params)

	case "CHECKQUEST":
		return se.checkQuest(cond.Params)

	case "CHECKRANGE":
		return se.checkRange(cond.Params)

	case "CHECKSKILL":
		return se.checkSkill(cond.Params)

	case "CHECKMONSTER":
		return se.checkMonster(cond.Params)

	case "CHECKGUILDMEMBER":
		return se.checkGuildMember(cond.Params)

	case "CHECKRIDING":
		return se.checkRiding()

	case "CHECKSTORE":
		return se.checkStore(cond.Params)

	case "CHECKREPAIR":
		return se.checkRepair(cond.Params)

	default:
		return false
	}
}

func (se *ScriptEngine) compareInt(a, b int, op string) bool {
	switch op {
	case "=":
		return a == b
	case ">":
		return a > b
	case "<":
		return a < b
	case ">=":
		return a >= b
	case "<=":
		return a <= b
	default:
		return false
	}
}

func (se *ScriptEngine) checkPlayerItem(params []string) bool {
	return false
}

func (se *ScriptEngine) checkGender(gender string) bool {
	return false
}

func (se *ScriptEngine) checkJob(job string) bool {
	return false
}

func (se *ScriptEngine) checkDay(day string) bool {
	return false
}

func (se *ScriptEngine) checkHour(hour string) bool {
	return false
}

func (se *ScriptEngine) checkVar(params []string) bool {
	return false
}

func (se *ScriptEngine) checkGroup() bool {
	return false
}

func (se *ScriptEngine) checkInMap(params []string) bool {
	if len(params) < 1 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkOnline(params []string) bool {
	if len(params) < 1 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkPKPoint(params []string) bool {
	if len(params) < 2 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkDead(params []string) bool {
	return false
}

func (se *ScriptEngine) checkCastle(params []string) bool {
	return false
}

func (se *ScriptEngine) checkQuest(params []string) bool {
	return false
}

func (se *ScriptEngine) checkRange(params []string) bool {
	if len(params) < 4 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkSkill(params []string) bool {
	if len(params) < 1 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkMonster(params []string) bool {
	if len(params) < 1 {
		return false
	}
	return false
}

func (se *ScriptEngine) checkGuildMember(params []string) bool {
	return false
}

func (se *ScriptEngine) checkRiding() bool {
	return false
}

func (se *ScriptEngine) checkStore(params []string) bool {
	return false
}

func (se *ScriptEngine) checkRepair(params []string) bool {
	return false
}

func (se *ScriptEngine) doGiveItem(itemName string, count int) bool {
	return true
}

func (se *ScriptEngine) doTakeItem(itemName string, count int) bool {
	return true
}

func (se *ScriptEngine) doAddGold(amount int) bool {
	return true
}

func (se *ScriptEngine) doTakeGold(amount int) bool {
	return true
}

func (se *ScriptEngine) doMapMove(mapName string, x, y int) bool {
	return true
}

func (se *ScriptEngine) doSetLevel(level int) bool {
	return true
}

func (se *ScriptEngine) doSetPK(pkPoint int) bool {
	return true
}

func (se *ScriptEngine) doSetSkill(skillName string, level int) bool {
	return true
}

func (se *ScriptEngine) doSendMessage(msgType int, message string) bool {
	return true
}

func (se *ScriptEngine) sendMessage(msg string) {
}

func (se *ScriptEngine) giveEx(params []string) {
}

func (se *ScriptEngine) takeEx(params []string) {
}

func (se *ScriptEngine) checkLevel(params []string) bool {
	return true
}

func (se *ScriptEngine) checkItem(params []string) bool {
	return true
}

func (se *ScriptEngine) mapMove(params []string) {
}

func (se *ScriptEngine) showMap(params []string) {
}

func (se *ScriptEngine) spawnMonster(params []string) {
}

func (se *ScriptEngine) recallGroup(params []string) {
}

func (se *ScriptEngine) clearPet(params []string) {
}

func (se *ScriptEngine) clearHero(params []string) {
}

func (se *ScriptEngine) clearSkill(params []string) {
}

func (se *ScriptEngine) kickPlayer(params []string) {
}

func (se *ScriptEngine) makeItem(params []string) {
}

func (se *ScriptEngine) upgradeItem(params []string) {
}

func (se *ScriptEngine) repairItem(params []string) {
}

func (se *ScriptEngine) destroyItem(params []string) {
}

func (se *ScriptEngine) setVar(params []string) {
}

func (se *ScriptEngine) getVar(params []string) {
}

func (se *ScriptEngine) cmpVar(params []string) bool {
	return true
}

func (se *ScriptEngine) delayAction(params []string) {
}

func (se *ScriptEngine) gmCommand(params []string) {
}

func (se *ScriptEngine) skipToEndif() {
	if se.CurScript == nil {
		return
	}

	depth := 1
	for se.CurLine < len(se.CurScript.Lines) {
		se.CurLine++
		if se.CurLine >= len(se.CurScript.Lines) {
			break
		}

		line := se.CurScript.Lines[se.CurLine]
		if line.Command == "IF" {
			depth++
		} else if line.Command == "ENDIF" {
			depth--
			if depth == 0 {
				break
			}
		}
	}
}

func (se *ScriptEngine) GetVariable(name string) interface{} {
	if val, ok := se.Variables[name]; ok {
		return val
	}
	return nil
}

func (se *ScriptEngine) SetVariable(name string, value interface{}) {
	se.Variables[name] = value
}

type NpcScript struct {
	Script  *Script
	NpcName string
	MapName string
	X, Y    int
}

func ParseNpcScript(content string) (*NpcScript, error) {
	engine := NewScriptEngine()
	script, err := engine.ParseScript("npc", content)
	if err != nil {
		return nil, err
	}

	return &NpcScript{
		Script: script,
	}, nil
}

func ParseQuestScript(content string) (*QuestInfo, error) {
	qi := &QuestInfo{
		boQuest:    true,
		QuestList:  make([]QuestCondition, 0),
		RecordList: make([]string, 0),
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ";") {
			continue
		}

		re := regexp.MustCompile(`(\d+)\s*=\s*(\d+)`)
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			flag, _ := strconv.ParseUint(matches[1], 10, 16)
			val, _ := strconv.ParseUint(matches[2], 10, 8)
			qi.QuestList = append(qi.QuestList, QuestCondition{
				Flag:  uint16(flag),
				Value: byte(val),
			})
		}
	}

	return qi, nil
}
