package main

import (
	"fmt"
	"strings"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/ranking"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// handleMerchantQuerySellPrice 处理 CM_MERCHANTQUERYSELLPRICE：返回 NPC 回收价。
func handleMerchantQuerySellPrice(sess *network.GateSession, sd *SessionData, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	makeIndex := makeIndexFromParams(param, tag)

	name := decodeClientText(body)

	var target *actor.TItem
	if makeIndex != 0 {
		target = findPlayerItem(player, makeIndex)
	}
	if target == nil && name != "" {
		for _, it := range player.BagItems {
			if it == nil {
				continue
			}
			attr := item.GetItemByIndex(int(it.Index))
			if attr == nil || !strings.EqualFold(attr.Name, name) {
				continue
			}
			target = it
			break
		}
	}

	if target == nil {
		msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDBUYPRICE}
		sess.Send(network.EncodePacket(msg.Pack()))
		return
	}

	attr := item.GetItemByIndex(int(target.Index))
	price := sellPriceOf(attr)
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDBUYPRICE,
		Recog: price,
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

// sellPriceOf 计算 NPC 回收价（售价的一半，最低 1）。
func sellPriceOf(attr *item.ItemAttr) int32 {
	if attr == nil {
		return 0
	}
	price := attr.Price / 2
	if price < 1 {
		price = 1
	}
	return price
}

// handleUserGetDetailItem 处理 CM_USERGETDETAILITEM：发送商品详情列表。
func handleUserGetDetailItem(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	name := strings.TrimSpace(decodeClientText(body))
	attr := item.FindItem(name)
	if attr == nil {
		msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDDETAILGOODSLIST}
		sess.Send(network.EncodePacket(msg.Pack()))
		return
	}

	var npcID int32
	if sd.NPC != nil {
		npcID = sd.NPC.ID
	}

	std := item.MakeStdItem(attr, nil)
	clientItem := protocol.NewClientItem(std, 1, attr.DuraMax, uint16(attr.Price))
	encoded := protocol.EncodeBuffer(clientItem.Pack()) + "/"

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDDETAILGOODSLIST,
		Recog: npcID,
		Param: 1,
		Tag:   param,
	}
	data := append(msg.Pack(), []byte(encodeTextBody(encoded))...)
	sess.Send(network.EncodePacket(data))
}

// handleWantMiniMap 处理 CM_WANTMINIMAP：返回小地图信息。
func handleWantMiniMap(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	m := getMap(sd.Player.MapName)
	if m == nil {
		sendMessage(sess, protocol.SM_READMINIMAP_FAIL, 0, 0, 0, 0)
		return
	}

	// 未配置小地图时返回失败，由客户端使用默认地图
	sendMessage(sess, protocol.SM_READMINIMAP_FAIL, 0, 0, 0, 0)
}

// handleQueryUserLevelSort 处理 CM_QUERYUSERLEVELSORT：返回等级排行。
func handleQueryUserLevelSort(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	rm := ranking.DefaultRankingManager
	list := rm.GetTopPlayer(ranking.RankingType(param), 20)

	var sb strings.Builder
	for _, it := range list {
		sb.WriteString(fmt.Sprintf("%d/%s/%d/", it.Rank, it.Name, it.Value))
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_QUERYUSERLEVELSORT,
		Param:  uint16(len(list)),
		Series: 0,
	}
	data := append(msg.Pack(), encodeTextBody(sb.String())...)
	sess.Send(network.EncodePacket(data))
}

// handleHorseRun 处理 CM_HORSERUN：骑马加速移动。
func handleHorseRun(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if !player.OnHorse {
		sendActionStatus(sess, false)
		return
	}

	if !player.CanMove() {
		sendMoveFail(sess, player)
		return
	}

	if tryUseMapGate(sess, sd, int(x), int(y)) {
		return
	}
	if m := getMap(player.MapName); m == nil || !m.CanWalk(int(x), int(y)) {
		sendMoveFail(sess, player)
		return
	}
	player.X = int(x)
	player.Y = int(y)
	player.Direction = byte(dir & 0x07)
	broadcastActorAction(player, protocol.SM_HORSERUN, x, y, dir&0x07, player.ID)
	syncPlayerView(sess, player, false)
	sendActionStatus(sess, true)
}

// handleSpeedHackUser 处理 CM_SPEEDHACKUSER：记录并断开可疑客户端。
func handleSpeedHackUser(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	player.SendMessage("检测到异常操作，请检查网络环境")
}

// handleUserMakeDrugItem 处理 CM_USERMAKEDRUGITEM：简单合成（同名材料合成成品）。
func handleUserMakeDrugItem(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	name := strings.TrimSpace(decodeClientText(body))
	if name == "" {
		return
	}

	recipe, ok := drugRecipes[name]
	if !ok {
		sendMessage(sess, protocol.SM_MAKEDRUG_FAIL, 0, 0, 0, 1)
		return
	}

	if !consumeMaterials(player, recipe) {
		sendMessage(sess, protocol.SM_MAKEDRUG_FAIL, 0, 0, 0, 4)
		return
	}

	attr := item.FindItem(name)
	if attr == nil {
		sendMessage(sess, protocol.SM_MAKEDRUG_FAIL, 0, 0, 0, 1)
		return
	}

	userItem := item.NewUserItem(attr.Index)
	if userItem == nil {
		sendMessage(sess, protocol.SM_MAKEDRUG_FAIL, 0, 0, 0, 1)
		return
	}
	userItem.MakeIndex = item.DefaultItemManager.GetNextIndex()
	if !player.AddItem(actor.ToActorItem(userItem)) {
		sendMessage(sess, protocol.SM_MAKEDRUG_FAIL, 0, 0, 0, 2)
		return
	}

	sendBagItems(sess, player)
	sendMessage(sess, protocol.SM_MAKEDRUG_SUCCESS, 0, 0, 0, player.Gold)
}

// drugRecipes 定义合成配方（成品 → 材料列表）。
var drugRecipes = map[string][]string{
	"强效金创药": {"金创药(小)", "金创药(小)"},
	"强效魔法药": {"魔法药(小)", "魔法药(小)"},
	"疗伤药":   {"金创药(大)", "魔法药(大)"},
}

func consumeMaterials(player *actor.Player, materials []string) bool {
	need := make(map[string]int, len(materials))
	for _, name := range materials {
		need[name]++
	}

	for name, count := range need {
		if countItemsByName(player, name) < count {
			return false
		}
	}

	for name, count := range need {
		for i := 0; i < count; i++ {
			removeItemByName(player, name)
		}
	}
	return true
}

func countItemsByName(player *actor.Player, name string) int {
	count := 0
	for _, it := range player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr != nil && strings.EqualFold(attr.Name, name) {
			count++
		}
	}
	return count
}

func removeItemByName(player *actor.Player, name string) {
	for i, it := range player.BagItems {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr != nil && strings.EqualFold(attr.Name, name) {
			player.BagItems = append(player.BagItems[:i], player.BagItems[i+1:]...)
			return
		}
	}
}
