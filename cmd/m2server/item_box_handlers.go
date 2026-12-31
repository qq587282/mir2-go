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

// handleOpenItemBox 处理 CM_OPENITEMBOX：打开背包中的宝箱。
func handleOpenItemBox(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if player.IsBoxOpen() {
		sendMessage(sess, protocol.SM_OPENITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	makeIndex := int32(param)
	name := strings.TrimSpace(strings.TrimRight(string(body), "\x00 "))

	idx := -1
	for i, it := range player.BagItems {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		if name != "" && !strings.EqualFold(attr.Name, name) {
			continue
		}
		idx = i
		break
	}

	if idx < 0 {
		sendMessage(sess, protocol.SM_OPENITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	bagItem := player.BagItems[idx]
	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil || !item.IsBoxItem(attr) {
		sendMessage(sess, protocol.SM_OPENITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	boxType := item.BoxTypeOf(attr)
	player.BagItems = append(player.BagItems[:idx], player.BagItems[idx+1:]...)

	if !player.OpenBox(boxType) {
		player.AddItem(bagItem)
		sendMessage(sess, protocol.SM_OPENITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	triggerOpenBox(player)

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_OPENITEMBOX_OK,
		Recog:  int32(boxType),
		Param:  1,
		Series: item.BoxSlotCount,
	}
	data := append(msg.Pack(), []byte(encodeBoxSlots(player))...)
	sess.Send(network.EncodePacket(data))

	sendBagItems(sess, player)
}

// encodeBoxSlots 把宝箱格子编码为 "index/encodedClientItem/" 形式。
func encodeBoxSlots(player *actor.Player) string {
	var sb strings.Builder

	for i := 0; i < item.BoxSlotCount; i++ {
		ui := player.BoxSlots[i]
		if ui == nil || player.BoxTaken[i] {
			continue
		}

		std := item.BoxItemStdItem(ui)
		clientItem := protocol.NewClientItem(std, 0, ui.DuraMax, ui.DuraMax)

		sb.WriteString(fmt.Sprintf("%d/%s/", i, protocol.EncodeBuffer(clientItem.Pack())))
	}

	return sb.String()
}

// handleGetSelBoxItemNum 处理 CM_GETSELBOXITEMNUM：随机给出一个可领取格子。
func handleGetSelBoxItemNum(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	index := player.BoxAvailableIndex()
	if index < 0 {
		sendMessage(sess, protocol.SM_GETSELBOXITEMNUM, 10, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_GETSELBOXITEMNUM, uint16(index), 0, 0, player.ID)
}

// handleGetSelBoxItem 处理 CM_GETSELBOXITEM：领取指定格子。
func handleGetSelBoxItem(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if !player.IsBoxOpen() {
		return
	}

	if len(player.BagItems) >= protocol.MAXBAGITEM {
		sendMessage(sess, protocol.SM_OPENITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	it := player.TakeBoxItem(int(param))
	if it == nil {
		return
	}

	if attr := item.GetItemByIndex(int(it.Index)); attr != nil {
		if kind := item.CurrencyKind(attr.Name); kind != 0 {
			applyBoxCurrency(player, kind, it.MakeIndex)
			if player.BoxRemaining() == 0 {
				player.CloseBox()
			}
			return
		}
	}

	player.AddItem(it)
	sendItemUpdate(sess, it)

	if player.BoxRemaining() == 0 {
		player.CloseBox()
	}

	sendBagItems(sess, player)
}

// loadBoxPools 读取 ItemBox.txt 的宝箱奖励配置。
func loadBoxPools() {
	count, err := item.LoadBoxPoolsFromText("envir/ItemBox.txt")
	if err != nil {
		logger.Info("No ItemBox.txt, using built-in box pools", zap.Error(err))
		return
	}
	logger.Info("Box pools loaded", zap.Int("entries", count))
}

func applyBoxCurrency(player *actor.Player, kind byte, amount int32) {
	if player == nil || amount <= 0 {
		return
	}

	sess := findSession(player)
	switch kind {
	case 1:
		player.Gold += amount
		if sess != nil {
			sendGoldChanged(sess, player.Gold)
		}
	case 2:
		player.GameGold += amount
		player.SendMessage(fmt.Sprintf("获得元宝: %d", amount))
	case 3:
		player.CreditPoint += amount
		player.SendMessage(fmt.Sprintf("获得声望: %d", amount))
	case 4:
		player.GamePoint += amount
		player.SendMessage(fmt.Sprintf("获得活跃: %d", amount))
	case 5:
		player.AddExp(int64(amount))
		player.SendWinExp(uint32(amount))
	}
}

// handleGetBackItemBox 处理 CM_GETBACKITEMBOX：关闭宝箱并取回剩余物品。
func handleGetBackItemBox(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	if !player.IsBoxOpen() {
		sendMessage(sess, protocol.SM_GETBACKITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	remaining := player.CloseBox()
	added := 0
	for _, it := range remaining {
		if player.AddItem(it) {
			added++
			sendItemUpdate(sess, it)
		}
	}

	if added != len(remaining) {
		sendMessage(sess, protocol.SM_GETBACKITEMBOX_FAIL, 0, 0, 0, player.ID)
		return
	}

	sendMessage(sess, protocol.SM_GETBACKITEMBOX_OK, 0, 0, 0, player.ID)
	sendBagItems(sess, player)
}
