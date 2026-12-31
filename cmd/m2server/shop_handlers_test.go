package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupShopTest(t *testing.T) (*actor.Player, *actor.Player, *SessionData, *SessionData) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	sessA, _ := newTestSession()
	sessB, _ := newTestSession()

	seller := actor.NewPlayer(9981, "seller")
	seller.MapName = "0"
	seller.X, seller.Y = 10, 10
	seller.Gold = 100

	buyer := actor.NewPlayer(9982, "buyer")
	buyer.MapName = "0"
	buyer.X, buyer.Y = 11, 10
	buyer.Gold = 5000

	sdA := &SessionData{Player: seller, Session: sessA}
	sdB := &SessionData{Player: buyer, Session: sessB}

	prevSessions := Sessions
	prevMgr := PlayerMgr
	Sessions = map[int32]*SessionData{1: sdA, 2: sdB}
	PlayerMgr = actor.NewPlayerManager()
	PlayerMgr.AddPlayer(seller)
	PlayerMgr.AddPlayer(buyer)
	t.Cleanup(func() {
		Sessions = prevSessions
		PlayerMgr = prevMgr
	})

	return seller, buyer, sdA, sdB
}

func openTestShop(t *testing.T, seller *actor.Player) {
	t.Helper()

	ui := item.NewUserItem(40) // 金创药(小)
	ui.MakeIndex = 8801
	it := actor.ToActorItem(ui)
	seller.BagItems = append(seller.BagItems, it)

	if !seller.StartStore([]*actor.TStoreItem{{Item: it, Price: 60}}, "") {
		t.Fatal("failed to open store")
	}
}

func TestHandleOpenShop(t *testing.T) {
	seller, _, sdA, sdB := setupShopTest(t)
	openTestShop(t, seller)

	handleOpenShop(sdB.Session, sdB, seller.ID, 0, 0, 0)

	pkts := receivePackets(sdB.Session.SendChan)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_USERSTOREITEMS {
		t.Fatalf("unexpected message: %+v", msg)
	}

	_ = sdA
}

func TestHandleOpenShopNotOpen(t *testing.T) {
	seller, _, _, sdB := setupShopTest(t)

	handleOpenShop(sdB.Session, sdB, seller.ID, 0, 0, 0)

	pkts := receivePackets(sdB.Session.SendChan)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_BUYSHOPITEM_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestHandleBuyShopItem(t *testing.T) {
	seller, buyer, _, sdB := setupShopTest(t)
	openTestShop(t, seller)

	handleBuyShopItem(sdB.Session, sdB, seller.ID, 0, encodeTextBody("金创药(小)/8801"))

	if buyer.Gold != 4940 {
		t.Fatalf("expected 4940 gold, got %d", buyer.Gold)
	}
	if seller.Gold != 160 {
		t.Fatalf("expected seller 160 gold, got %d", seller.Gold)
	}
	if len(buyer.BagItems) != 1 {
		t.Fatalf("buyer should have item, got %d", len(buyer.BagItems))
	}
	if seller.IsStoreOpen() {
		t.Fatal("store should close after last item sold")
	}
}

func TestHandleBuyShopItemNotEnoughGold(t *testing.T) {
	seller, buyer, _, sdB := setupShopTest(t)
	openTestShop(t, seller)
	buyer.Gold = 10

	handleBuyShopItem(sdB.Session, sdB, seller.ID, 0, encodeTextBody("金创药(小)/8801"))

	if !seller.IsStoreOpen() {
		t.Fatal("store should stay open")
	}
	if len(buyer.BagItems) != 0 {
		t.Fatal("buyer should not get item")
	}
}

func TestHandleBuyShopItemWrongName(t *testing.T) {
	seller, buyer, _, sdB := setupShopTest(t)
	openTestShop(t, seller)

	handleBuyShopItem(sdB.Session, sdB, seller.ID, 0, encodeTextBody("错误名称/8801"))

	if len(buyer.BagItems) != 0 {
		t.Fatal("buyer should not get item with wrong name")
	}
	if !seller.IsStoreOpen() {
		t.Fatal("store should stay open")
	}
}
