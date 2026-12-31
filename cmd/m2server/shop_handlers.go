package main

import (
	"fmt"
	"strings"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

// handleOpenShop 处理 CM_OPENSHOP：查看指定玩家摊位的商品列表。
func handleOpenShop(sess *network.GateSession, sd *SessionData, recog int32, param, tag, series uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	target := getPlayerByID(recog)
	if target == nil || target == player {
		return
	}

	if target.MapName != player.MapName {
		return
	}

	if !target.IsStoreOpen() {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, target.ID)
		return
	}

	// 复用摊位列表：SM_USERSTOREITEMS 已在摊位系统中定义
	state := buildStoreState(target)
	data := protocol.EncodeBuffer(state.Pack())
	sendPacket(sess, protocol.SM_USERSTOREITEMS, []byte(data))
}

// handleBuyShopItem 处理 CM_BUYSHOPITEM：购买他人摊位上的商品。
func handleBuyShopItem(sess *network.GateSession, sd *SessionData, recog int32, sellType uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	seller := getPlayerByID(recog)
	if seller == nil || seller == player {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if !seller.IsStoreOpen() {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	text := strings.TrimSpace(decodeClientText(body))
	parts := strings.SplitN(text, "/", 2)
	if len(parts) != 2 {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	itemName := strings.TrimSpace(parts[0])
	var makeIndex int32
	fmt.Sscanf(strings.TrimSpace(parts[1]), "%d", &makeIndex)

	storeItem := seller.FindStoreItem(makeIndex)
	if storeItem == nil || storeItem.Item == nil {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	attr := item.GetItemByIndex(int(storeItem.Item.Index))
	if attr == nil || !strings.EqualFold(attr.Name, itemName) {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if len(player.BagItems) >= protocol.MAXBAGITEM {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if player.Gold < storeItem.Price {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	price := storeItem.Price
	bought := seller.RemoveStoreItem(makeIndex)
	if bought == nil {
		sendMessage(sess, protocol.SM_BUYSHOPITEM_FAIL, 0, 0, 0, 0)
		return
	}

	player.Gold -= price
	seller.Gold += price
	player.AddItem(bought)

	sendItemUpdate(sess, bought)
	sendGoldChanged(sess, player.Gold)

	if sellerSess := findSession(seller); sellerSess != nil {
		sendGoldChanged(sellerSess, seller.Gold)
		sendSystemMessage(sellerSess, fmt.Sprintf("%s 购买了你的 %s", player.Name, attr.Name))
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_BUYSHOPITEM_SUCCESS,
		Param: uint16(storeItem.SellType),
		Recog: int32(price),
	}
	sess.Send(network.EncodePacket(msg.Pack()))

	if !seller.IsStoreOpen() {
		broadcastStoreState(seller, 0)
	}
}

var _ = actor.MaxStoreItems
