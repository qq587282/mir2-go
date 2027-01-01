package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	npcscript "github.com/mir2go/mir2/pkg/script"
)

var (
	qFunctionMutex  sync.RWMutex
	qFunctionScript *npcscript.Script
	qFunctionFile   string
)

// marketDefDir 返回功能脚本所在目录（默认 envir/Market）。
func marketDefDir() string {
	def := "Market"
	if cfg != nil && cfg.Market.Def != "" {
		def = cfg.Market.Def
	}
	if filepath.IsAbs(def) {
		return def
	}
	return filepath.Join("envir", def)
}

// qFunctionScriptPath 返回 QFunction-0.txt 的路径。
func qFunctionScriptPath() string {
	return filepath.Join(marketDefDir(), "QFunction-0.txt")
}

// loadQFunction 读取并缓存 QFunction-0.txt，文件不存在时返回 nil。
func loadQFunction() *npcscript.Script {
	path := qFunctionScriptPath()

	qFunctionMutex.RLock()
	if qFunctionScript != nil && qFunctionFile == path {
		script := qFunctionScript
		qFunctionMutex.RUnlock()
		return script
	}
	qFunctionMutex.RUnlock()

	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	engine := npcscript.NewScriptEngine()
	parsed, err := engine.ParseScript(path, string(content))
	if err != nil {
		logger.Warn("Failed to parse QFunction script", zap.String("path", path), zap.Error(err))
		return nil
	}

	qFunctionMutex.Lock()
	qFunctionScript = parsed
	qFunctionFile = path
	qFunctionMutex.Unlock()

	logger.Info("QFunction script loaded", zap.String("path", path), zap.Int("lines", len(parsed.Lines)))
	return parsed
}

// reloadQFunction 清空 QFunction 缓存并返回被清空的脚本数量。
func reloadQFunction() int {
	qFunctionMutex.Lock()
	count := 0
	if qFunctionScript != nil {
		count = 1
	}
	qFunctionScript = nil
	qFunctionFile = ""
	qFunctionMutex.Unlock()
	return count
}

// qFunctionHasLabel 判断功能脚本是否定义了指定标签。
func qFunctionHasLabel(script *npcscript.Script, label string) bool {
	if script == nil {
		return false
	}

	name := strings.TrimSpace(label)
	name = strings.Trim(name, "[]")
	name = strings.TrimPrefix(name, "@")
	if name == "" {
		return false
	}

	_, ok := script.Labels[name]
	return ok
}

// runQFunction 在 QFunction-0.txt 中执行指定标签，标签不存在时返回 false。
func runQFunction(player *actor.Player, label string) bool {
	return runQFunctionVars(player, label, nil)
}

// runQFunctionVars 在 QFunction-0.txt 中执行指定标签并注入脚本变量。
func runQFunctionVars(player *actor.Player, label string, vars map[string]string) bool {
	if player == nil || label == "" {
		return false
	}

	script := loadQFunction()
	if !qFunctionHasLabel(script, label) {
		return false
	}

	ctx := npcscript.NewContext(player)
	for key, value := range vars {
		ctx.Variables[key] = value
	}
	ctx.Broadcast = broadcastSystemMessage
	ctx.GuildMessage = broadcastGuildMessage

	engine := npcscript.NewScriptEngine()
	if err := engine.RunScriptAt(script, ctx, label); err != nil {
		logger.Warn("Failed to run QFunction label",
			zap.String("player", player.Name),
			zap.String("label", label),
			zap.Error(err),
		)
		return false
	}

	if sess := findSession(player); sess != nil {
		sendScriptResult(sess, ctx)
	}
	return true
}

// runScriptFile 执行任意脚本文件的指定标签（用于 MapQuest 触发脚本）。
func runScriptFile(player *actor.Player, path, label string) bool {
	if player == nil || path == "" {
		return false
	}

	script := loadNPCScript(path)
	if script == nil {
		return false
	}

	ctx := npcscript.NewContext(player)
	ctx.Broadcast = broadcastSystemMessage
	ctx.GuildMessage = broadcastGuildMessage

	engine := npcscript.NewScriptEngine()
	if err := engine.RunScriptAt(script, ctx, label); err != nil {
		return false
	}

	if sess := findSession(player); sess != nil {
		sendScriptResult(sess, ctx)
	}
	return true
}

// runTrigger 供玩法事件调用（自动忽略未定义的标签）。
func runTrigger(player *actor.Player, label string) {
	runQFunction(player, label)
}

// initQFunctionHooks 把角色升级/死亡/击杀/英雄创建事件接到 QFunction 触发脚本。
func initQFunctionHooks() {
	actor.OnPlayerLevelUp = func(player *actor.Player) {
		runTrigger(player, "@PlayLevelUp")
	}
	actor.OnPlayerDie = func(player *actor.Player, killer actor.Actor) {
		runTrigger(player, "@PlayDie")
		if p, ok := killer.(*actor.Player); ok && p != nil && p != player {
			runTrigger(p, "@KillPlay")
		}
	}
	actor.OnMonsterKilled = func(player *actor.Player, monster *actor.TMonster) {
		triggerKillMon(player, monster)
	}
	actor.OnHeroCreated = func(player *actor.Player, hero *actor.Hero) {
		runTrigger(player, "@MasterOK")
	}
	actor.OnHorseChanged = func(player *actor.Player, on bool) {
		if on {
			runTrigger(player, "@OnHorse")
		}
	}
	actor.OnMapMove = func(player *actor.Player, mapName string, x, y int) {
		if sess := findSession(player); sess != nil {
			spaceMovePlayer(sess, player, mapName, x, y, false)
		}
	}
	actor.OnExchangeMap = func(player *actor.Player, mapName string) {
		x, y, ok := randomStartPoint(mapName)
		if !ok {
			if m := MapMgr.GetMap(mapName); m != nil {
				for i := 0; i < 100; i++ {
					cx, cy := m.Width/2+randInt(21)-10, m.Height/2+randInt(21)-10
					if m.CanWalk(cx, cy) {
						x, y, ok = cx, cy, true
						break
					}
				}
			}
		}
		if !ok {
			x, y = 0, 0
		}
		if sess := findSession(player); sess != nil {
			spaceMovePlayer(sess, player, mapName, x, y, false)
		}
	}
	actor.OnGoHome = func(player *actor.Player) {
		homeMap, homeX, homeY := "0", 300, 500
		if cfg != nil {
			if cfg.M2Server.HomeMap != "" {
				homeMap = cfg.M2Server.HomeMap
			}
			if cfg.M2Server.HomeX > 0 {
				homeX = cfg.M2Server.HomeX
			}
			if cfg.M2Server.HomeY > 0 {
				homeY = cfg.M2Server.HomeY
			}
		}
		if sess := findSession(player); sess != nil {
			spaceMovePlayer(sess, player, homeMap, homeX, homeY, false)
		}
	}
	actor.OnPlayerScatter = func(killer, dead *actor.Player, itemName, mapName string, x, y int) {
		runQFunctionVars(killer, "@ScatterBagItems", map[string]string{
			"SCATTERITEM":  itemName,
			"SCATTEROWNER": dead.Name,
			"SCATTERMAP":   mapName,
			"SCATTERX":     fmt.Sprintf("%d", x),
			"SCATTERY":     fmt.Sprintf("%d", y),
		})
	}

	loadQFunction()
}
