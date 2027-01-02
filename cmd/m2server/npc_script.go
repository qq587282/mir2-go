package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/guild"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/network"
	npcscript "github.com/mir2go/mir2/pkg/script"
)

var (
	npcScriptMutex sync.RWMutex
	npcScriptCache = map[string]*npcscript.Script{}
)

func init() {
	npcscript.ExternalScriptLoader = loadExternalScript
}

// loadExternalScript 供脚本 CALL/PERFORM 加载 envir 下的外部脚本。
func loadExternalScript(name string) (*npcscript.Script, error) {
	candidates := []string{name}
	if !strings.HasSuffix(strings.ToLower(name), ".txt") {
		candidates = append(candidates, name+".txt")
	}

	for _, candidate := range candidates {
		path := filepath.Join("envir", candidate)
		if script := loadNPCScript(path); script != nil {
			return script, nil
		}
	}

	return nil, os.ErrNotExist
}

// npcScriptPath 返回 NPC 脚本文件路径，优先使用 envir/Npc_<名称>.txt。
func npcScriptPath(np *npc.TNormNpc) string {
	if np == nil {
		return ""
	}
	if np.ScriptFile != "" {
		return np.ScriptFile
	}
	return filepath.Join("envir", fmt.Sprintf("Npc_%s.txt", np.Name))
}

// loadNPCScript 读取并缓存 NPC 脚本，文件不存在时返回 nil。
func loadNPCScript(path string) *npcscript.Script {
	if path == "" {
		return nil
	}

	npcScriptMutex.RLock()
	script := npcScriptCache[path]
	npcScriptMutex.RUnlock()
	if script != nil {
		return script
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	engine := npcscript.NewScriptEngine()
	script, err = engine.ParseScript(path, string(content))
	if err != nil {
		logger.Warn("Failed to parse NPC script", zap.String("path", path), zap.Error(err))
		return nil
	}

	npcScriptMutex.Lock()
	npcScriptCache[path] = script
	npcScriptMutex.Unlock()

	logger.Info("NPC script loaded", zap.String("path", path), zap.Int("lines", len(script.Lines)))
	return script
}

// runNPCScript 执行 NPC 脚本并发送对话内容。
func runNPCScript(sess *network.GateSession, sd *SessionData, script *npcscript.Script, label string) {
	if sess == nil || sd == nil || sd.Player == nil || script == nil {
		return
	}

	ctx := npcscript.NewContext(sd.Player)
	if sd.ScriptCtx != nil {
		ctx = sd.ScriptCtx
		ctx.Closed = false
		ctx.SayText = nil
		ctx.Buttons = nil
		ctx.SystemText = nil
	}
	ctx.Broadcast = broadcastSystemMessage
	ctx.GuildMessage = broadcastGuildMessage

	var npcID int32
	npcName := "NPC"
	if sd.NPC != nil {
		npcID = sd.NPC.ID
		npcName = sd.NPC.Name
	}
	ctx.NPCID = npcID
	ctx.NPCName = npcName
	if sd.NPC != nil {
		ctx.NPCMap = sd.NPC.MapName
		ctx.NPCX = sd.NPC.X
		ctx.NPCY = sd.NPC.Y
	}

	engine := npcscript.NewScriptEngine()
	if err := engine.RunScriptAt(script, ctx, label); err != nil {
		logger.Warn("Failed to run NPC script", zap.String("player", sd.Player.Name), zap.Error(err))
		return
	}

	sendScriptResultForNPC(sess, npcID, npcName, ctx)
	sd.ScriptCtx = ctx
}

// sendScriptResult 把脚本产出的对话文本与选项发送给客户端。
func sendScriptResult(sess *network.GateSession, ctx *npcscript.Context) {
	sendScriptResultForNPC(sess, 0, "", ctx)
}

// sendScriptResultForNPC 按客户端格式发送 NPC 对话：body = npcName + "/" + 文本（含按钮标记）。
func sendScriptResultForNPC(sess *network.GateSession, npcID int32, npcName string, ctx *npcscript.Context) {
	if sess == nil || ctx == nil {
		return
	}

	var sb strings.Builder
	for _, text := range ctx.SayText {
		if sb.Len() > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(text)
	}

	text := sb.String()
	for _, label := range ctx.Buttons {
		if label == "" || strings.Contains(text, "<"+label) || strings.Contains(text, "/"+label+">") {
			continue
		}
		text += "<" + label + "/" + label + ">"
	}
	if ctx.OpenShop && !strings.Contains(text, "@buy") {
		text += "<购买/@buy>"
	}
	if ctx.DealMenu && !strings.Contains(text, "@deal") {
		text += "<交易/@deal>"
	}

	if text != "" {
		sendMerchantSay(sess, npcID, npcName, text)
	}

	for i, sysText := range ctx.SystemText {
		color := byte(0)
		if i < len(ctx.SystemColors) {
			color = ctx.SystemColors[i]
		}
		sendSystemMessageColor(sess, sysText, color, 0)
	}
}

// broadcastGuildMessage 把脚本消息发送给玩家所在行会的所有在线成员。
func broadcastGuildMessage(player *actor.Player, text string) {
	if player == nil || player.GuildID == 0 || text == "" {
		return
	}

	g := guild.DefaultGuildManager.GetGuild(player.GuildID)
	if g == nil {
		return
	}

	for name := range g.Members {
		member := actor.FindPlayerByName(name)
		if member == nil {
			continue
		}
		if sess := findSession(member); sess != nil {
			sendSystemMessage(sess, text)
		}
	}
}

// reloadNPCScripts 清空 NPC 脚本缓存，下次点击 NPC 时重新读取文件。
func reloadNPCScripts() int {
	npcScriptMutex.Lock()
	count := len(npcScriptCache)
	npcScriptCache = map[string]*npcscript.Script{}
	npcScriptMutex.Unlock()
	return count
}

// tryNPCScript 在点击 NPC 时尝试执行脚本，返回是否已处理。
func tryNPCScript(sess *network.GateSession, sd *SessionData, np *npc.TNormNpc) bool {
	script := loadNPCScript(npcScriptPath(np))
	if script == nil {
		return false
	}

	if sd != nil {
		sd.Script = script
		sd.NPC = np
	}
	runNPCScript(sess, sd, script, "main")
	return true
}

// continueNPCScript 在玩家选择对话选项后继续执行脚本。
func continueNPCScript(sess *network.GateSession, sd *SessionData, selection string) bool {
	if sd == nil || sd.Script == nil {
		return false
	}

	runNPCScript(sess, sd, sd.Script, selection)
	return true
}
