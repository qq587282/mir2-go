package main

import (
	"fmt"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// findBagIndexByMakeIndexIn 按 MakeIndex 在指定背包中查找下标。
func findBagIndexByMakeIndexIn(bag []*actor.TItem, makeIndex int32) int {
	if makeIndex == 0 {
		return -1
	}
	for i, it := range bag {
		if it != nil && it.MakeIndex == makeIndex {
			return i
		}
	}
	return -1
}

// sendHeroBag 发送英雄背包物品列表（SM_HEROBAGITEMS）。
func sendHeroBag(sess *network.GateSession, hero *actor.Hero) {
	if sess == nil || hero == nil {
		return
	}

	count := len(hero.Bag)
	var body []byte
	for _, it := range hero.Bag {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		std := itemAttrToStdItemWith(attr, it)
		clientItem := protocol.NewClientItem(std, it.MakeIndex, it.Dura, it.DuraMax)
		body = append(body, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
		body = append(body, '/')
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_HEROBAGITEMS,
		Param:  uint16(count),
		Series: uint16(len(hero.Bag)),
	}
	packet := append(msg.Pack(), body...)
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
func handleHeroTakeOn(sess *network.GateSession, sd *SessionData, recog int32, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	bagIdx := findBagIndexByMakeIndexIn(hero.Bag, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	var equipped *actor.TItem
	equipSlot := int(param)
	if bagIdx >= 0 && bagIdx < len(hero.Bag) {
		equipped = hero.Bag[bagIdx]
		if equipped != nil {
			if attr := item.GetItemByIndex(int(equipped.Index)); attr != nil {
				if slot := heroEquipSlot(hero, attr); slot >= 0 {
					equipSlot = slot
				}
			}
		}
	}
	if !hero.HeroTakeOn(bagIdx) {
		sendMessage(sess, protocol.SM_HEROTAKEON_FAIL, param, 0, 0, hero.ID)
		return
	}

	bodyText := heroTakeOnBodyFromItem(equipSlot, equipped)
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEROTAKEON_OK,
		Recog: hero.GetFeature(),
	}
	packet := append(msg.Pack(), encodeTextBody(bodyText)...)
	sess.Send(network.EncodePacket(packet))
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
	sendHeroUseItems(sess, hero)
}

func heroTakeOnBodyFromItem(slot int, it *actor.TItem) string {
	if it == nil {
		return ""
	}
	attr := item.GetItemByIndex(int(it.Index))
	if attr == nil {
		return ""
	}
	return fmt.Sprintf("%d/%s/%d", slot, attr.Name, it.MakeIndex)
}

// handleHeroTakeOff 处理英雄脱下（CM_HEROTAKEOFFITEM）。
func handleHeroTakeOff(sess *network.GateSession, sd *SessionData, recog int32, param uint16) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	slot := int(param)
	if slot < 0 || slot > int(protocol.U_CHARM) || hero.UseItems[slot].MakeIndex == 0 {
		slot = -1
		if recog != 0 {
			for i := range hero.UseItems {
				if hero.UseItems[i].MakeIndex == recog {
					slot = i
					break
				}
			}
		}
	}
	if slot < 0 {
		sendMessage(sess, protocol.SM_HEROTAKEOFF_FAIL, param, 0, 0, hero.ID)
		return
	}
	removed := hero.UseItems[slot]
	if !hero.HeroTakeOff(slot) {
		sendMessage(sess, protocol.SM_HEROTAKEOFF_FAIL, param, 0, 0, hero.ID)
		return
	}

	bodyText := heroTakeOnBodyFromItem(slot, &removed)
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEROTAKEOFF_OK,
		Recog: hero.GetFeature(),
	}
	packet := append(msg.Pack(), encodeTextBody(bodyText)...)
	sess.Send(network.EncodePacket(packet))
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
	sendHeroUseItems(sess, hero)
}

// handleHeroEat 处理英雄服药（CM_HEROEAT）。
func handleHeroEat(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	bagIdx := findBagIndexByMakeIndexIn(hero.Bag, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	if !hero.HeroEat(bagIdx) {
		sendMessage(sess, protocol.SM_HEROEAT_FAIL, param, 0, 0, hero.ID)
		return
	}

	sendMessage(sess, protocol.SM_HEROEAT_OK, param, 0, 0, hero.ID)
	sendHeroBag(sess, hero)
	sendHealth(sess, sd.Player)
}

// handleHeroDropItem 处理英雄丢弃物品（CM_HERODROPITEM）。
func handleHeroDropItem(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	hero := sd.Player.MyHero
	bagIdx := findBagIndexByMakeIndexIn(hero.Bag, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	var droppedName string
	if bagIdx >= 0 && bagIdx < len(hero.Bag) && hero.Bag[bagIdx] != nil {
		if attr := item.GetItemByIndex(int(hero.Bag[bagIdx].Index)); attr != nil {
			droppedName = attr.Name
		}
	}
	dropped := hero.HeroDropItem(bagIdx)
	if dropped == nil {
		msg := &protocol.TDefaultMessage{
			Ident: protocol.SM_HERODROPITEM_FAIL,
			Recog: recog,
		}
		data := append(msg.Pack(), encodeTextBody(droppedName)...)
		sess.Send(network.EncodePacket(data))
		return
	}

	userItem := actor.ToUserItem(dropped)
	userItem.MakeIndex = item.DefaultItemManager.GetNextIndex()
	if attr := item.GetItemByIndex(int(userItem.Index)); attr != nil {
		userItem.Name = attr.Name
		droppedName = attr.Name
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

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HERODROPITEM_SUCCESS,
		Recog: recog,
	}
	data := append(msg.Pack(), encodeTextBody(droppedName)...)
	sess.Send(network.EncodePacket(data))
	sendHeroBag(sess, hero)
}

// handleMasterBagToHeroBag 把主人背包物品转移到英雄背包。
func handleMasterBagToHeroBag(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := recog
	idx := findBagIndexByMakeIndex(player, makeIndex)
	if idx < 0 && recog == 0 {
		idx = int(param)
	}
	if idx < 0 || idx >= len(player.BagItems) {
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
func handleHeroBagToMasterBag(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := recog
	if makeIndex == 0 && int(param) < len(hero.Bag) {
		if hero.Bag[param] != nil {
			makeIndex = hero.Bag[param].MakeIndex
		}
	}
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
func handleHeroTakeOnFromMaster(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	makeIndex := recog
	idx := findBagIndexByMakeIndex(player, makeIndex)
	if idx < 0 && recog == 0 {
		idx = int(param)
	}
	if idx < 0 || idx >= len(player.BagItems) {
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

	bodyText := heroTakeOnBodyFromItem(slot, it)
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEROTAKEONITEMFROMMASTER_OK,
		Recog: hero.GetFeature(),
	}
	packet := append(msg.Pack(), encodeTextBody(bodyText)...)
	sess.Send(network.EncodePacket(packet))
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
	sendHeroUseItems(sess, hero)
}

// handleHeroTakeOffToMaster 把英雄装备脱到主人背包。
func handleHeroTakeOffToMaster(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	slot := int(param)
	if slot < 0 || slot > int(protocol.U_CHARM) || hero.UseItems[slot].MakeIndex == 0 {
		slot = -1
		if recog != 0 {
			for i := range hero.UseItems {
				if hero.UseItems[i].MakeIndex == recog {
					slot = i
					break
				}
			}
		}
	}
	if slot < 0 {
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

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEROTAKEOFFITEMTOMASTER_OK,
		Recog: hero.GetFeature(),
	}
	sess.Send(network.EncodePacket(msg.Pack()))
	sendBagItems(sess, player)
	sendHeroBag(sess, hero)
	sendHeroAbility(sess, hero)
	sendHeroUseItems(sess, hero)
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
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEROABILITY,
		Recog: hero.ID,
		Param: uint16(hero.HeroJob),
	}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(ability.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

// sendHeroUseItems 发送英雄装备。
func sendHeroUseItems(sess *network.GateSession, hero *actor.Hero) {
	if sess == nil || hero == nil {
		return
	}
	var body []byte
	for i, it := range hero.UseItems {
		if it.MakeIndex == 0 {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		std := itemAttrToStdItemWith(attr, &it)
		clientItem := protocol.NewClientItem(std, it.MakeIndex, it.Dura, it.DuraMax)
		body = append(body, []byte(fmt.Sprintf("%d/", i))...)
		body = append(body, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
		body = append(body, '/')
	}
	if len(body) == 0 {
		return
	}
	sendPacket(sess, protocol.SM_SENDHEROUSEITEMS, body)
}
