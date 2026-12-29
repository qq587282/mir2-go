package main

import (
	"encoding/binary"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// sendHeroBag 发送英雄背包物品列表（SM_HEROBAGITEMS）。
func sendHeroBag(sess *network.GateSession, hero *actor.Hero) {
	if sess == nil || hero == nil {
		return
	}

	count := len(hero.Bag)
	data := make([]byte, 2+count*protocol.SizeTUserItem)
	binary.LittleEndian.PutUint16(data[0:2], uint16(count))

	for i, it := range hero.Bag {
		if it == nil {
			continue
		}
		protoItem := actor.TItemToProtocolTUserItem(it)
		copy(data[2+i*protocol.SizeTUserItem:], protoItem.Pack())
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_HEROBAGITEMS,
		Param:  uint16(count),
		Series: uint16(len(hero.Bag)),
	}
	packet := append(msg.Pack(), data...)
	sess.Send(network.EncodePacket(packet))
}

// handleQueryHeroBag 处理 CM_QUERYHEROBAGITEMS。
func handleQueryHeroBag(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}
	sendHeroBag(sess, sd.Player.MyHero)
}

// handleHeroTakeOn 处理英雄穿戴（CM_HEROTAKEONITEM）。
func handleHeroTakeOn(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	if !hero.HeroTakeOn(int(param)) {
		sendMessage(sess, protocol.SM_HEROTAKEON_FAIL, param, 0, 0, hero.ID)
		return
	}

	sendMessage(sess, protocol.SM_HEROTAKEON_OK, param, 0, 0, hero.ID)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
}

// handleHeroTakeOff 处理英雄脱下（CM_HEROTAKEOFFITEM）。
func handleHeroTakeOff(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	if !hero.HeroTakeOff(int(param)) {
		sendMessage(sess, protocol.SM_HEROTAKEOFF_FAIL, param, 0, 0, hero.ID)
		return
	}

	sendMessage(sess, protocol.SM_HEROTAKEOFF_OK, param, 0, 0, hero.ID)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
}

// handleHeroEat 处理英雄服药（CM_HEROEAT）。
func handleHeroEat(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	if !hero.HeroEat(int(param)) {
		sendMessage(sess, protocol.SM_HEROEAT_FAIL, param, 0, 0, hero.ID)
		return
	}

	sendMessage(sess, protocol.SM_HEROEAT_OK, param, 0, 0, hero.ID)
	sendHeroBag(sess, hero)
	sendHealth(sess, sd.Player)
}

// handleHeroDropItem 处理英雄丢弃物品（CM_HERODROPITEM）。
func handleHeroDropItem(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	dropped := hero.HeroDropItem(int(param))
	if dropped == nil {
		sendMessage(sess, protocol.SM_HERODROPITEM_FAIL, param, 0, 0, hero.ID)
		return
	}

	userItem := actor.ToUserItem(dropped)
	userItem.MakeIndex = item.DefaultItemManager.GetNextIndex()
	if attr := item.GetItemByIndex(int(userItem.Index)); attr != nil {
		userItem.Name = attr.Name
	}

	dropInfo := &item.ItemDrop{
		Item:    userItem,
		MapName: hero.MapName,
		X:       hero.X,
		Y:       hero.Y,
		CanPick: true,
	}
	item.DefaultItemManager.AddItem(dropInfo)
	actor.BroadcastItemShow(dropInfo)

	sendMessage(sess, protocol.SM_HERODROPITEM_SUCCESS, param, 0, 0, hero.ID)
	sendHeroBag(sess, hero)
}

// handleMasterBagToHeroBag 把主人背包物品转移到英雄背包。
func handleMasterBagToHeroBag(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := int32(param)
	idx := -1
	for i, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			idx = i
			break
		}
	}
	if idx < 0 {
		sendMessage(sess, protocol.SM_MASTERBAGTOHEROBAG_FAIL, param, 0, 0, player.ID)
		return
	}

	it := player.BagItems[idx]
	player.BagItems = append(player.BagItems[:idx], player.BagItems[idx+1:]...)

	if !hero.HeroAddItem(it) {
		player.BagItems = append(player.BagItems, it)
		sendMessage(sess, protocol.SM_MASTERBAGTOHEROBAG_FAIL, param, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_MASTERBAGTOHEROBAG_OK, param, 0, 0, player.ID)
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
}

// handleHeroBagToMasterBag 把英雄背包物品转移回主人背包。
func handleHeroBagToMasterBag(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := int32(param)
	it := hero.HeroFindItem(makeIndex)
	if it == nil {
		sendMessage(sess, protocol.SM_HEROBAGTOMASTERBAG_FAIL, param, 0, 0, player.ID)
		return
	}

	hero.HeroDelItem(makeIndex)
	if !player.AddItem(it) {
		hero.HeroAddItem(it)
		sendMessage(sess, protocol.SM_HEROBAGTOMASTERBAG_FAIL, param, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_HEROBAGTOMASTERBAG_OK, param, 0, 0, player.ID)
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
}

// handleHeroTakeOnFromMaster 让英雄直接穿戴主人背包中的物品。
func handleHeroTakeOnFromMaster(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := int32(param)
	idx := -1
	for i, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			idx = i
			break
		}
	}
	if idx < 0 {
		sendMessage(sess, protocol.SM_HEROTAKEONITEMFROMMASTER_FAIL, param, 0, 0, player.ID)
		return
	}

	it := player.BagItems[idx]
	attr := item.GetItemByIndex(int(it.Index))
	if attr == nil {
		sendMessage(sess, protocol.SM_HEROTAKEONITEMFROMMASTER_FAIL, param, 0, 0, player.ID)
		return
	}

	slot := heroEquipSlot(hero, attr)
	if slot < 0 {
		sendMessage(sess, protocol.SM_HEROTAKEONITEMFROMMASTER_FAIL, param, 0, 0, player.ID)
		return
	}

	old := hero.UseItems[slot]
	if old.MakeIndex != 0 {
		if !hero.HeroAddItem(&old) {
			sendMessage(sess, protocol.SM_HEROTAKEONITEMFROMMASTER_FAIL, param, 0, 0, player.ID)
			return
		}
	}

	player.BagItems = append(player.BagItems[:idx], player.BagItems[idx+1:]...)
	hero.UseItems[slot] = *it
	hero.RecalculateAbility()

	sendMessage(sess, protocol.SM_HEROTAKEONITEMFROMMASTER_OK, param, 0, 0, player.ID)
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
}

// handleHeroTakeOffToMaster 把英雄装备脱到主人背包。
func handleHeroTakeOffToMaster(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	slot := int(param)
	if slot < 0 || slot > int(protocol.U_CHARM) || hero.UseItems[slot].MakeIndex == 0 {
		sendMessage(sess, protocol.SM_HEROTAKEOFFITEMTOMASTER_FAIL, param, 0, 0, player.ID)
		return
	}

	it := hero.UseItems[slot]
	if !player.AddItem(&it) {
		sendMessage(sess, protocol.SM_HEROTAKEOFFITEMTOMASTER_FAIL, param, 0, 0, player.ID)
		return
	}

	hero.UseItems[slot] = actor.TItem{}
	hero.RecalculateAbility()

	sendMessage(sess, protocol.SM_HEROTAKEOFFITEMTOMASTER_OK, param, 0, 0, player.ID)
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
}

func heroEquipSlot(hero *actor.Hero, attr *item.ItemAttr) int {
	if hero == nil || attr == nil {
		return -1
	}

	switch attr.ItemType {
	case item.ItemTypeWeapon:
		return protocol.U_WEAPON
	case item.ItemTypeArmor:
		return protocol.U_DRESS
	case item.ItemTypeHelmet:
		return protocol.U_HELMET
	case item.ItemTypeNecklace:
		return protocol.U_NECKLACE
	case item.ItemTypeBelt:
		return protocol.U_BELT
	case item.ItemTypeRing:
		if hero.UseItems[protocol.U_RINGL].MakeIndex == 0 {
			return protocol.U_RINGL
		}
		return protocol.U_RINGR
	case item.ItemTypeBracelet:
		if hero.UseItems[protocol.U_ARMRINGL].MakeIndex == 0 {
			return protocol.U_ARMRINGL
		}
		return protocol.U_ARMRINGR
	}
	return -1
}

// sendHeroAbility 发送英雄属性。
func sendHeroAbility(sess *network.GateSession, hero *actor.Hero) {
	if sess == nil || hero == nil {
		return
	}

	ability := hero.GetAbility()
	sendPacket(sess, protocol.SM_HEROABILITY, ability.Pack())
}
