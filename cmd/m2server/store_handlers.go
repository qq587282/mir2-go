package main

import (
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

const storeViewRange = 12

func handleStartStore(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.Store || !player.Alive {
		sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
		return
	}

	if m := getMap(player.MapName); m != nil && !m.Flag.OPENSTORE {
		sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
		sendSystemMessage(sess, "此地图不允许摆摊")
		return
	}

	text := trimNul(string(body))
	count := int(param)

	entries := make([]*protocol.TItemIndex, 0, count)
	for _, part := range strings.Split(text, "/") {
		if part == "" {
			continue
		}
		raw, err := protocol.DecodeBuffer(part)
		if err != nil {
			sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
			return
		}
		idx := protocol.UnpackTItemIndex(raw)
		if idx == nil || idx.GetItemName() == "" {
			continue
		}
		entries = append(entries, idx)
	}

	if len(entries) == 0 || len(entries) != count || len(entries) > actor.MaxStoreItems {
		sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
		return
	}

	storeItems := make([]*actor.TStoreItem, 0, len(entries))
	for _, idx := range entries {
		if idx.Price <= 0 {
			sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
			return
		}

		bagItem := player.FindBagItem(idx.MakeIndex)
		if bagItem == nil {
			sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
			return
		}

		attr := item.GetItemByIndex(int(bagItem.Index))
		if attr == nil || !strings.EqualFold(attr.Name, idx.GetItemName()) {
			sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
			return
		}

		storeItems = append(storeItems, &actor.TStoreItem{
			Item:     bagItem,
			Price:    idx.Price,
			SellType: idx.SellType,
		})
	}

	if !player.StartStore(storeItems, "") {
		sendMessage(sess, protocol.SM_SENDSTARTSTORE_FAIL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_SENDSTARTSTORE_OK, 0, 0, 0, 0)
	broadcastStoreState(player, 1)

	logger.Info("Player opened stall",
		zap.String("player", player.Name),
		zap.Int("items", len(storeItems)),
		zap.Int("x", player.X),
		zap.Int("y", player.Y),
	)
}

func handleStopStore(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if !player.Store {
		return
	}

	player.StopStore()
	sendMessage(sess, protocol.SM_SENDSTOPSTORE_OK, 0, 0, 0, 0)
	broadcastStoreState(player, 0)

	logger.Info("Player closed stall", zap.String("player", player.Name))
}

func handleQueryStore(sess *network.GateSession, sd *SessionData, param, tag, series uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	target := PlayerMgr.GetPlayer(int32(param))
	if target == nil || !target.Store || target.StoreItems == nil {
		return
	}

	if target.MapName != sd.Player.MapName {
		return
	}

	if abs(target.X-int(tag)) > storeViewRange || abs(target.Y-int(series)) > storeViewRange {
		return
	}

	state := buildStoreState(target)
	data := protocol.EncodeBuffer(state.Pack())
	sendPacket(sess, protocol.SM_USERSTOREITEMS, []byte(data))
}

func handleBuyStoreItem(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	buyer := sd.Player
	target := PlayerMgr.GetPlayer(int32(param))
	if target == nil || target == buyer || !target.Store || !target.Alive {
		sendStoreBuyFail(sess, -4, 0)
		return
	}

	if buyer.MapName != target.MapName {
		sendStoreBuyFail(sess, -4, 0)
		return
	}

	parts := strings.SplitN(trimNul(string(body)), "/", 2)
	if len(parts) != 2 {
		sendStoreBuyFail(sess, -2, 0)
		return
	}

	itemName := strings.TrimSpace(parts[0])
	var makeIndex int32
	fmt.Sscanf(strings.TrimSpace(parts[1]), "%d", &makeIndex)

	storeItem := target.FindStoreItem(makeIndex)
	if storeItem == nil || storeItem.Item == nil {
		sendStoreBuyFail(sess, -2, 0)
		return
	}

	attr := item.GetItemByIndex(int(storeItem.Item.Index))
	if attr == nil || !strings.EqualFold(attr.Name, itemName) {
		sendStoreBuyFail(sess, -2, 0)
		return
	}

	if storeItem.SellType != 0 {
		sendStoreBuyFail(sess, -2, storeItem.SellType)
		return
	}

	if buyer.Gold < storeItem.Price {
		sendStoreBuyFail(sess, -1, storeItem.SellType)
		return
	}

	if len(buyer.BagItems) >= protocol.MAXBAGITEM {
		sendStoreBuyFail(sess, -3, storeItem.SellType)
		return
	}

	price := storeItem.Price
	bought := target.RemoveStoreItem(makeIndex)
	if bought == nil {
		sendStoreBuyFail(sess, -2, storeItem.SellType)
		return
	}

	buyer.Gold -= price
	target.Gold += price
	buyer.AddItem(bought)

	sendItemUpdate(sess, bought)
	sendGoldChanged(sess, buyer.Gold)

	if sellerSess := findSession(target); sellerSess != nil {
		sendGoldChanged(sellerSess, target.Gold)
	}

	clientItem := buildClientItem(bought, storeItem.Price)
	encoded := []byte(protocol.EncodeBuffer(clientItem.Pack()))

	sendPacket(sess, protocol.SM_DELSTOREITEM, encoded)
	if sellerSess := findSession(target); sellerSess != nil {
		sendPacket(sellerSess, protocol.SM_DELSTOREITEM, encoded)
		sendSystemMessage(sellerSess, fmt.Sprintf("%s 购买了你的 %s", buyer.Name, attr.Name))
	}

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_SENDBUYSTOREITEM_OK, Tag: uint16(storeItem.SellType)}
	sess.Send(network.EncodePacket(msg.Pack()))

	if target.StoreItems == nil {
		broadcastStoreState(target, 0)
	}

	logger.Info("Stall item bought",
		zap.String("buyer", buyer.Name),
		zap.String("seller", target.Name),
		zap.String("item", attr.Name),
		zap.Int32("price", price),
	)
}

func buildStoreState(target *actor.Player) *protocol.TUserStoreStateInfo {
	state := &protocol.TUserStoreStateInfo{
		RecogID:   target.ID,
		NameColor: 0,
	}
	state.SetUserName(target.Name + " Stall")
	state.SetSellMsg(target.StoreMsg)

	for i, it := range target.StoreItems {
		if i >= protocol.MaxStoreItems || it == nil || it.Item == nil {
			continue
		}

		attr := item.GetItemByIndex(int(it.Item.Index))
		if attr == nil {
			continue
		}

		std := itemAttrToStdItemWith(attr, it.Item)
		std.Price = it.Price

		state.UseItems[i] = target.BuildStoreItem(it, std)
	}

	return state
}

func buildClientItem(bagItem *actor.TItem, price int32) *protocol.TClientItem {
	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil {
		return protocol.NewClientItem(protocol.TStdItem{}, bagItem.MakeIndex, bagItem.Dura, bagItem.DuraMax)
	}

	std := itemAttrToStdItemWith(attr, bagItem)
	std.Price = price

	return protocol.NewClientItem(std, bagItem.MakeIndex, bagItem.Dura, bagItem.DuraMax)
}

func sendStoreBuyFail(sess *network.GateSession, code int32, sellType byte) {
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDBUYSTOREITEM_FAIL,
		Recog: code,
		Tag:   uint16(sellType),
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

func broadcastStoreState(player *actor.Player, flag uint16) {
	if player == nil {
		return
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDSTORE,
		Recog: player.ID,
		Param: flag,
	}
	broadcastToMap(player.MapName, player.X, player.Y, storeViewRange, msg.Pack())
}

// sendStoreStates syncs stall flags of nearby players when entering view.
func sendStoreStates(sess *network.GateSession, player *actor.Player) {
	if player == nil {
		return
	}

	m := getMap(player.MapName)
	if m == nil {
		return
	}

	for _, obj := range m.GetPlayers() {
		other, ok := obj.(*actor.Player)
		if !ok || other == nil || other == player || !other.Store {
			continue
		}
		if abs(other.X-player.X) > storeViewRange || abs(other.Y-player.Y) > storeViewRange {
			continue
		}

		msg := &protocol.TDefaultMessage{
			Ident: protocol.SM_SENDSTORE,
			Recog: other.ID,
			Param: 1,
		}
		sess.Send(network.EncodePacket(msg.Pack()))
	}
}
