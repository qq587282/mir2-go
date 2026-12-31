package main

import (
	"encoding/binary"
	"math/rand"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func allowUpgradeItem(attr *item.ItemAttr) bool {
	if attr == nil {
		return false
	}
	switch attr.StdMode {
	case 5, 6, 10, 11, 19, 20, 21, 24, 26, 22, 23, 15, 54, 64, 52, 62, 30:
		return true
	}
	return false
}

func handleUpgradeItem(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}
	player := sd.Player

	if player.Store {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}

	raw := decodeClientBinary(body)
	if len(raw) < 12 {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}

	makeIndexes := [3]int32{
		int32(binary.LittleEndian.Uint32(raw[0:4])),
		int32(binary.LittleEndian.Uint32(raw[4:8])),
		int32(binary.LittleEndian.Uint32(raw[8:12])),
	}

	bagIdx := [3]int{-1, -1, -1}
	items := [3]*actor.TItem{nil, nil, nil}
	attrs := [3]*item.ItemAttr{nil, nil, nil}
	for i := 0; i < 3; i++ {
		bagIdx[i] = findBagIndexByMakeIndex(player, makeIndexes[i])
		if bagIdx[i] < 0 {
			sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
			return
		}
		items[i] = player.BagItems[bagIdx[i]]
		if items[i] == nil {
			sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
			return
		}
		attrs[i] = item.GetItemByIndex(int(items[i].Index))
		if attrs[i] == nil {
			sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
			return
		}
	}

	if attrs[0].StdMode == 55 {
		if attrs[1].StdMode == 56 {
			items[0], items[2] = items[2], items[0]
			attrs[0], attrs[2] = attrs[2], attrs[0]
		} else {
			items[0], items[1] = items[1], items[0]
			attrs[0], attrs[1] = attrs[1], attrs[0]
		}
	} else if attrs[0].StdMode == 56 {
		if attrs[1].StdMode == 55 {
			items[0], items[2] = items[2], items[0]
			attrs[0], attrs[2] = attrs[2], attrs[0]
		} else {
			items[0], items[1] = items[1], items[0]
			attrs[0], attrs[1] = attrs[1], attrs[0]
		}
	}

	if attrs[1].StdMode == 56 {
		items[1], items[2] = items[2], items[1]
		attrs[1], attrs[2] = attrs[2], attrs[1]
	}

	base, jewel, ore := items[0], items[1], items[2]
	baseAttr, jewelAttr, oreAttr := attrs[0], attrs[1], attrs[2]

	if base == nil || jewel == nil || ore == nil || baseAttr == nil || jewelAttr == nil || oreAttr == nil {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if base.MakeIndex == jewel.MakeIndex || base.MakeIndex == ore.MakeIndex || jewel.MakeIndex == ore.MakeIndex {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if !allowUpgradeItem(baseAttr) || base.AddValue[13] >= byte(setupCfg.ItemMaxStarCount) {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if jewelAttr.StdMode != 55 || oreAttr.StdMode != 56 {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if jewelAttr.Shape != 0 && jewelAttr.Shape != baseAttr.StdMode {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if jewelAttr.Need != 0 && int(jewelAttr.Need) < int(base.AddValue[13]) {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}
	if oreAttr.Shape != 0 && oreAttr.Shape != baseAttr.StdMode {
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, 0, nil)
		return
	}

	jewelStd := item.MakeStdItem(jewelAttr, nil)
	oreStd := item.MakeStdItem(oreAttr, nil)

	success := jewelAttr.DuraMax == 0 || rand.Intn(int(jewelAttr.DuraMax)) == 0
	if success {
		base.AddValue[13]++
		ui := actor.ToUserItem(base)
		item.UpgradeItemValue(ui, &jewelStd, item.UpgradeAdd)
		copyTUserItemArrays(base, ui)
		player.DelItem(jewel.MakeIndex)
		player.DelItem(ore.MakeIndex)
		payload := []byte(protocol.EncodeBuffer(clientItemBodyFor(base)))
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_OK, 0, payload)
		return
	}

	ui := actor.ToUserItem(base)
	item.UpgradeItemValue(ui, &oreStd, item.UpgradeSub)
	copyTUserItemArrays(base, ui)
	if oreAttr.DuraMax != 0 && rand.Intn(int(oreAttr.DuraMax)) == 0 {
		player.DelItem(base.MakeIndex)
		sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, -1, nil)
		return
	}

	if oreAttr.NeedLevel != 0 && rand.Intn(int(oreAttr.NeedLevel)) == 0 {
		if base.AddValue[13] > byte(oreAttr.Need) {
			base.AddValue[13] -= byte(oreAttr.Need)
		} else {
			base.AddValue[13] = 0
		}
	}
	player.DelItem(jewel.MakeIndex)
	player.DelItem(ore.MakeIndex)
	payload := []byte(protocol.EncodeBuffer(clientItemBodyFor(base)))
	sendUpgradeResult(sess, protocol.SM_SENDUPGRADEITEM_FAIL, -2, payload)
}

func copyTUserItemArrays(dst *actor.TItem, src *item.TUserItem) {
	if dst == nil || src == nil {
		return
	}
	copy(dst.Value[:], src.Value[:])
	copy(dst.AddValue[:], src.AddValue[:])
	copy(dst.AddPoint[:], src.AddPoint[:])
	copy(dst.AddValue2[:], src.AddValue2[:])
	dst.Dura = src.Dura
	dst.DuraMax = src.DuraMax
	dst.MaxDate = src.MaxDate
}

func clientItemBodyFor(it *actor.TItem) []byte {
	if it == nil {
		return nil
	}
	attr := item.GetItemByIndex(int(it.Index))
	if attr == nil {
		return nil
	}
	std := itemAttrToStdItemWith(attr, it)
	ci := protocol.NewClientItem(std, it.MakeIndex, it.Dura, it.DuraMax)
	return ci.Pack()
}

func sendUpgradeResult(sess *network.GateSession, ident uint16, recog int32, body []byte) {
	msg := &protocol.TDefaultMessage{Ident: ident, Recog: recog}
	data := append(msg.Pack(), body...)
	sess.Send(network.EncodePacket(data))
}
