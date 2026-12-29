package main

import (
	"strings"

	"github.com/mir2go/mir2/pkg/game/guild"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// handleGuildAlly 处理行会结盟请求（CM_GUILDALLY）。
func handleGuildAlly(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.GuildID == 0 || player.GuildRank != 1 {
		sendMessage(sess, protocol.SM_GUILDMAKEALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	targetName := strings.TrimSpace(strings.TrimRight(string(body), "\x00 "))
	if targetName == "" {
		sendMessage(sess, protocol.SM_GUILDMAKEALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	target := guild.DefaultGuildManager.GetGuildByName(targetName)
	if target == nil {
		sendMessage(sess, protocol.SM_GUILDMAKEALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	if !guild.DefaultGuildManager.AddAlly(player.GuildID, target.ID) {
		sendMessage(sess, protocol.SM_GUILDMAKEALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_GUILDMAKEALLY_OK, 0, 0, 0, player.ID)
}

// handleGuildBreakAlly 处理解除结盟（CM_GUILDBREAKALLY）。
func handleGuildBreakAlly(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.GuildID == 0 || player.GuildRank != 1 {
		sendMessage(sess, protocol.SM_GUILDBREAKALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	targetName := strings.TrimSpace(strings.TrimRight(string(body), "\x00 "))
	target := guild.DefaultGuildManager.GetGuildByName(targetName)
	if target == nil {
		sendMessage(sess, protocol.SM_GUILDBREAKALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	if !guild.DefaultGuildManager.DelAlly(player.GuildID, target.ID) {
		sendMessage(sess, protocol.SM_GUILDBREAKALLY_FAIL, 0, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_GUILDBREAKALLY_OK, 0, 0, 0, player.ID)
}
