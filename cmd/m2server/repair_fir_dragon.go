package main

import (
	"strings"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// firDragonItemName 是英雄修理技能所需的护身符名称。
const firDragonItemName = "火龙鳞"

// handleRepairFirDragon 处理 CM_REPAIRFIRDRAGON：英雄使用火龙鳞修理装备。
func handleRepairFirDragon(sess *network.GateSession, sd *SessionData, param, tag, series uint16, body []byte) {
	if sd == nil || sd.Player == nil || sd.Player.MyHero == nil {
		return
	}

	player := sd.Player
	hero := player.MyHero

	if !heroWearsFirDragon(hero) {
		return
	}

	bagType := byte(tag)
	makeIndex := int32(param)
	name := strings.TrimSpace(strings.TrimRight(string(body), "\x00 "))

	var bag actor.TBagItems
	switch bagType {
	case 2:
		bag = player.BagItems
	case 4:
		bag = hero.Bag
	default:
		return
	}

	for _, it := range bag {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || !strings.EqualFold(attr.Name, name) {
			continue
		}
		if it.Dura >= it.DuraMax {
			continue
		}

		it.Dura = it.DuraMax
		hero.UseItems[protocol.U_BUJUK].Dura--
		if hero.UseItems[protocol.U_BUJUK].Dura == 0 {
			hero.UseItems[protocol.U_BUJUK] = actor.TItem{}
		}

		sendItemUpdate(sess, it)
		sendHeroAbility(sess, hero)
		return
	}
}

// heroWearsFirDragon 判断英雄是否装备了火龙鳞。
func heroWearsFirDragon(hero *actor.Hero) bool {
	if hero == nil {
		return false
	}

	scale := hero.UseItems[protocol.U_BUJUK]
	if scale.MakeIndex == 0 || scale.Dura == 0 {
		return false
	}

	attr := item.GetItemByIndex(int(scale.Index))
	if attr == nil {
		return false
	}
	return strings.EqualFold(attr.Name, firDragonItemName)
}
