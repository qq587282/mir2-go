package main

import (
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// handleHeroGroupAttack 处理 CM_HEROGROUPATTACK：让英雄协同主人攻击目标。
func handleHeroGroupAttack(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	targetID := int32(param)

	if target := findActorAnywhere(sd.Player.MapName, targetID); target != nil {
		hero.TargetID = targetID
	}
}

// handleHeroMagicKeyChange 处理 CM_HEROMAGICKEYCHANGE：调整英雄技能快捷栏。
func handleHeroMagicKeyChange(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	magicIdx := param
	key := uint8(tag)

	for _, m := range hero.MagicList {
		if m == nil || m.MagIdx != magicIdx {
			continue
		}
		m.Key = key
		return
	}
}

// handleStartSeriesSpell 处理 CM_STARTSERIESPELL：开始连续施法。
func handleStartSeriesSpell(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.LastMagicID == 0 || player.MagicList == nil {
		sendMessage(sess, protocol.SM_STARTSERIESPELL_FAIL, 0, 0, 0, player.ID)
		return
	}

	player.SeriesSpell = true
	player.SeriesNextTick = time.Now()
	sendMessage(sess, protocol.SM_STARTSERIESPELL_OK, 0, 0, 0, player.ID)
}

// handleStopSeriesSpell 处理 CM_STOPSERIESPELL：停止连续施法。
func handleStopSeriesSpell(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}
	sd.Player.SeriesSpell = false
}

// processSeriesSpell 在主循环中推进连续施法。
func processSeriesSpell() {
	now := time.Now()

	for _, player := range allPlayers() {
		if player == nil || !player.SeriesSpell || player.LastMagicID == 0 {
			continue
		}
		if now.Sub(player.SeriesNextTick) < time.Second {
			continue
		}

		player.SeriesNextTick = now
		castSeriesSpell(player)
	}
}

// allPlayers 在全局 PlayerMgr 未初始化时回退到 actor 包的管理器。
func allPlayers() []*actor.Player {
	if PlayerMgr != nil {
		return PlayerMgr.GetAllPlayers()
	}
	return actor.GetPlayerManager().GetAllPlayers()
}

func castSeriesSpell(player *actor.Player) {
	magicID := player.LastMagicID

	targetX := player.X
	targetY := player.Y
	if hero := player.MyHero; hero != nil && hero.TargetID != 0 {
		if target := findActorAnywhere(player.MapName, hero.TargetID); target != nil {
			targetX = target.GetX()
			targetY = target.GetY()
		}
	}

	if !skill.GetMagicSystem().Cast(player, magicID, targetX, targetY) {
		player.SeriesSpell = false
		return
	}

	broadcastSpell(player, magicID, targetX, targetY)
}

// handleSendFindItemInfo 处理 CM_SENDFINDITEMINFO：按名称返回物品信息。
func handleSendFindItemInfo(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	name := strings.TrimSpace(strings.TrimRight(string(body), "\x00 "))
	attr := item.FindItem(name)
	if attr == nil {
		sendMessage(sess, protocol.SM_SENDFINDITEMINFO_FAIL, 0, 0, 0, sd.Player.ID)
		return
	}

	std := item.MakeStdItem(attr, nil)
	clientItem := protocol.NewClientItem(std, 0, attr.DuraMax, attr.DuraMax)

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDFINDITEMINFO_OK}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
	sess.Send(network.EncodePacket(data))
}
