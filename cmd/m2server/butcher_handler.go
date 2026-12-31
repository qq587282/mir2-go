package main

import (
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// handleButch 处理 CM_BUTCH：屠宰动物尸体获取兽皮与生肉。
func handleButch(sess *network.GateSession, sd *SessionData, param uint16, tag, series uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	targetID := int32(param)

	mon := actor.GetMonsterManager().GetMonster(targetID)
	if mon == nil {
		mon = findMonsterOnMap(player.MapName, targetID)
	}

	if mon == nil {
		sendMessage(sess, protocol.SM_BUTCH, 0, 0, 0, 0)
		return
	}

	if !mon.CanButch(player) {
		sendMessage(sess, protocol.SM_BUTCH, 0, 0, 0, 0)
		return
	}

	items, skeleton := mon.Butch(player)
	triggerButchItem(player)

	added := 0
	for _, it := range items {
		if it == nil {
			continue
		}
		if player.AddItem(it) {
			sendItemUpdate(sess, it)
			added++
		}
	}

	player.Direction = byte(tag & 0x07)
	broadcastMessage(player, protocol.SM_BUTCH, uint16(player.X), uint16(player.Y), uint16(player.Direction), player.ID)

	if skeleton {
		broadcastMessage(player, protocol.SM_SKELETON, uint16(mon.X), uint16(mon.Y), 0, mon.ID)
		if gm := getMap(mon.MapName); gm != nil {
			gm.DelMonster(mon.ID)
		}
		actor.GetMonsterManager().DelMonster(mon.ID)
	}

	if added > 0 {
		sendBagItems(sess, player)
	}

	sendMessage(sess, protocol.SM_BUTCH, 0, uint16(added), 0, 0)
}

// findMonsterOnMap 在指定地图上按 ID 查找怪物（含未注册到管理器的对象）。
func findMonsterOnMap(mapName string, id int32) *actor.TMonster {
	m := getMap(mapName)
	if m == nil {
		return nil
	}

	for _, obj := range m.GetMonsters() {
		if mon, ok := obj.(*actor.TMonster); ok && mon != nil && mon.ID == id {
			return mon
		}
	}
	return nil
}

// ensureButcherItems 注册屠宰产物，供屠宰系统使用。
func ensureButcherItems() {
	item.EnsureButcherItems()
}
