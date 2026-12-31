package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func splitMakeIndex(makeIndex int32) (uint16, uint16) {
	return uint16(makeIndex & 0xFFFF), uint16((makeIndex >> 16) & 0xFFFF)
}

func TestStorageClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "仓库测试药", StdMode: 2, Price: 100, DuraMax: 1})
	attr := item.FindItem("仓库测试药")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89601, "storer")
	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 0x00012345
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	lo, hi := splitMakeIndex(ui.MakeIndex)
	handleStorageItem(sess, sd, lo, hi)

	if len(player.BagItems) != 0 {
		t.Fatalf("bag should be empty after storage, got %d", len(player.BagItems))
	}

	handleTakeBackStorageItem(sess, sd, lo, hi)
	if len(player.BagItems) != 1 {
		t.Fatalf("item should return to bag, got %d", len(player.BagItems))
	}
}

func TestRepairClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "修理测试剑", StdMode: 5, Price: 900, DuraMax: 30})
	attr := item.FindItem("修理测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89602, "repairer")
	player.Gold = 1000

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 0x00020001
	ui.Dura = 10
	ui.DuraMax = 30
	player.UseItems[protocol.U_WEAPON] = *actor.ToActorItem(ui)
	sd := &SessionData{Player: player, Session: sess}

	lo, hi := splitMakeIndex(ui.MakeIndex)
	handleMerchantQueryRepairCost(sess, sd, lo, hi)
	handleUserRepairItem(sess, sd, lo, hi)

	if player.UseItems[protocol.U_WEAPON].Dura != player.UseItems[protocol.U_WEAPON].DuraMax {
		t.Fatalf("weapon should be fully repaired: dura=%d max=%d",
			player.UseItems[protocol.U_WEAPON].Dura, player.UseItems[protocol.U_WEAPON].DuraMax)
	}
	if player.Gold >= 1000 {
		t.Fatalf("gold should be deducted, got %d", player.Gold)
	}
}

func TestQuerySellPriceClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "回收测试剑", StdMode: 5, Price: 400, DuraMax: 10})
	attr := item.FindItem("回收测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(89603, "seller")
	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 0x00030001
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	lo, hi := splitMakeIndex(ui.MakeIndex)
	body := []byte(protocol.EncodeBuffer([]byte(attr.Name)))
	handleMerchantQuerySellPrice(sess, sd, lo, hi, body)

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDBUYPRICE {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Recog != 200 {
		t.Fatalf("expected price 200, got %d", msg.Recog)
	}
}
