package main

import (
	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

// loadMonSayMsg 读取 MonSayMsg.txt（怪物喊话）。
func loadMonSayMsg() {
	count, err := actor.LoadMonSayMsg("envir/MonSayMsg.txt")
	if err != nil {
		logger.Info("No MonSayMsg.txt, monster say disabled", zap.Error(err))
		return
	}
	logger.Info("Monster say messages loaded", zap.Int("count", count))
}

// handleMonsterSay 发送怪物喊话：刷新广播、白色附近喊话、彩色提示目标玩家。
func handleMonsterSay(mon *actor.TMonster, text string, color int, state int, target *actor.Player) {
	if mon == nil || text == "" {
		return
	}

	if state == actor.MonSayMonGen {
		broadcastSystemMessage(text)
		return
	}

	if color == 3 {
		packet := buildChatPacket(protocol.SM_HEAR, mon.ID, 0xFFFF, text)
		if actor.SendPacketToMap != nil {
			actor.SendPacketToMap(mon.MapName, mon.X, mon.Y, 12, packet)
		}
		return
	}

	if target != nil {
		if sess := findSession(target); sess != nil {
			sendSystemMessageColor(sess, text, byte(color+1), 0)
		}
	}
}
