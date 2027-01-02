package script

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func resolveDuelMapVar(params []string, player *actor.Player, ctx *Context) bool {
	if player == nil || ctx == nil || len(params) < 1 || ResolveDuelMapFunc == nil {
		return false
	}
	mapName, ok := ResolveDuelMapFunc(player)
	if !ok || mapName == "" {
		return false
	}
	name := strings.ToUpper(strings.TrimSpace(params[0]))
	if name != "" {
		ctx.Variables[name] = mapName
	}
	return true
}

func (se *ScriptEngine) doGetDuelMap(params []string, ctx *Context) bool {
	if ctx == nil {
		return false
	}
	return resolveDuelMapVar(params, activePlayer(ctx), ctx)
}

func (se *ScriptEngine) doClearDuelMap(params []string, ctx *Context) {
	if ctx == nil || len(params) < 1 || ClearDuelMapFunc == nil {
		return
	}
	mapName := strings.TrimSpace(substituteVariables(params[0], ctx))
	if mapName == "" {
		return
	}
	if val, ok := ctx.Variables[strings.ToUpper(mapName)]; ok && strings.TrimSpace(val) != "" {
		mapName = strings.TrimSpace(val)
	}
	ClearDuelMapFunc(activePlayer(ctx), mapName)
}

func (se *ScriptEngine) doGetDuelItems(ctx *Context) {
	if ctx == nil || ClaimDuelItemsFunc == nil {
		return
	}
	if target := activePlayer(ctx); target != nil {
		ClaimDuelItemsFunc(target)
	}
}

func (se *ScriptEngine) doChangeItemNewAddValue(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}

	player := ctx.Player
	var target *actor.TItem
	if player.UpgradeItemIndex != 0 {
		for _, it := range player.BagItems {
			if it != nil && it.MakeIndex == player.UpgradeItemIndex {
				target = it
				break
			}
		}
	}
	if target == nil {
		if SendChangeItemFailFunc != nil {
			SendChangeItemFailFunc(player)
		}
		return
	}
	if len(params) < 3 {
		if SendChangeItemFailFunc != nil {
			SendChangeItemFailFunc(player)
		}
		return
	}

	whereStr := substituteVariables(params[0], ctx)
	op := strings.TrimSpace(params[1])
	valueStr := substituteVariables(params[2], ctx)
	if val, ok := ctx.Variables[strings.ToUpper(strings.TrimSpace(whereStr))]; ok && strings.TrimSpace(val) != "" {
		whereStr = strings.TrimSpace(val)
	}
	if val, ok := ctx.Variables[strings.ToUpper(strings.TrimSpace(valueStr))]; ok && strings.TrimSpace(val) != "" {
		valueStr = strings.TrimSpace(val)
	}

	where := atoiDefault(whereStr, -1)
	value := atoiDefault(valueStr, -1)
	if where <= 0 || where > 16 || value < 0 || value > 255 {
		if SendChangeItemFailFunc != nil {
			SendChangeItemFailFunc(player)
		}
		return
	}
	if op == "" {
		if SendChangeItemFailFunc != nil {
			SendChangeItemFailFunc(player)
		}
		return
	}

	apply := func(current int) int {
		switch op[0] {
		case '+':
			return current + value
		case '-':
			return current - value
		case '=':
			return value
		default:
			return current
		}
	}

	if where <= 5 {
		target.AddPoint[1] = byte(where)
		target.AddPoint[2] = byte(clampScriptByte(apply(int(target.AddPoint[2]))))
	} else {
		idx := where - 3
		if idx >= 0 && idx < len(target.AddPoint) {
			target.AddPoint[idx] = byte(clampScriptByte(apply(int(target.AddPoint[idx]))))
		}
	}

	if SendUpdateChangeItemFunc != nil {
		SendUpdateChangeItemFunc(player, target)
	}
}

func clampScriptByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func scriptAllowUpgradeItem(attr *item.ItemAttr) bool {
	if attr == nil {
		return false
	}
	switch attr.StdMode {
	case 5, 6, 10, 11, 19, 20, 21, 24, 26, 22, 23, 15, 54, 64, 52, 62, 30:
		return true
	}
	return false
}

func scriptParamInt(token string, ctx *Context) (int, bool) {
	token = strings.TrimSpace(substituteVariables(token, ctx))
	if token == "" {
		return 0, false
	}
	if v, err := strconv.Atoi(token); err == nil {
		return v, true
	}
	if ctx != nil {
		if val, ok := ctx.Variables[ctxVarName(token)]; ok {
			if v, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				return v, true
			}
		}
	}
	return 0, false
}

func (se *ScriptEngine) doChangeItemsAction(params []string, ctx *Context) {
	if ctx == nil || ctx.Player == nil {
		return
	}
	player := ctx.Player
	fail := func() {
		if SendChangeItemFailFunc != nil {
			SendChangeItemFailFunc(player)
		}
	}
	if len(params) < 4 {
		fail()
		return
	}

	varType, ok1 := scriptParamInt(params[0], ctx)
	varType1, ok2 := scriptParamInt(params[1], ctx)
	op := strings.TrimSpace(substituteVariables(params[2], ctx))
	point, ok4 := scriptParamInt(params[3], ctx)
	if !ok1 || !ok2 || !ok4 || varType < 0 || varType > 3 || varType1 < 0 || varType1 > 6 || point < 0 || op == "" {
		fail()
		return
	}

	var target *actor.TItem
	if player.UpgradeItemIndex != 0 {
		for _, it := range player.BagItems {
			if it != nil && it.MakeIndex == player.UpgradeItemIndex {
				target = it
				break
			}
		}
	}
	if target == nil {
		fail()
		return
	}

	if varType == 0 {
		now := time.Now()
		currentDays := int(math.Trunc(target.MaxDate - protocol.DateTimeToDouble(now)))
		if currentDays < 0 {
			currentDays = 0
		}
		if varType1 > 0 {
			switch op[0] {
			case '=':
				target.MaxDate = protocol.DateTimeToDouble(now.AddDate(0, 0, point))
			case '-':
				target.MaxDate = protocol.DateTimeToDouble(now.AddDate(0, 0, currentDays-point))
			case '+':
				target.MaxDate = protocol.DateTimeToDouble(now.AddDate(0, 0, currentDays+point))
			default:
				fail()
				return
			}
			if protocol.GetDayCount(target.MaxDate, protocol.DateTimeToDouble(now)) <= 0 {
				target.MaxDate = protocol.DateTimeToDouble(now)
			}
		} else {
			target.AddValue[0] = 0
		}
	} else {
		attr := item.GetItemByIndex(int(target.Index))
		if !scriptAllowUpgradeItem(attr) {
			fail()
			return
		}
		if target.AddValue[varType] != byte(varType1) {
			target.AddValue[varType] = byte(varType1)
			target.AddValue[varType+3] = 0
		}
		current := int(target.AddValue[varType+3])
		switch op[0] {
		case '=':
			current = point
		case '-':
			current -= point
		case '+':
			current += point
		default:
			fail()
			return
		}
		target.AddValue[varType+3] = byte(clampScriptByte(current))
	}

	if SendUpdateChangeItemFunc != nil {
		SendUpdateChangeItemFunc(player, target)
	}
}
