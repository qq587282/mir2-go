package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupStoreTest(t *testing.T) (*actor.Player, *actor.Player, *SessionData, *SessionData) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	prevSessions := Sessions
	prevPlayers := PlayerMgr
	Sessions = make(map[int32]*SessionData)
	PlayerMgr = actor.NewPlayerManager()
	t.Cleanup(func() {
		Sessions = prevSessions
		PlayerMgr = prevPlayers
	})

	sessA, _ := newTestSession()
	sessB, _ := newTestSession()

	seller := actor.NewPlayer(7001, "seller")
	buyer := actor.NewPlayer(7002, "buyer")
	seller.MapName = "0"
	buyer.MapName = "0"
	seller.X, seller.Y = 100, 100
	buyer.X, buyer.Y = 101, 100
	seller.Gold = 100
	buyer.Gold = 5000

	sdA := &SessionData{Player: seller, Session: sessA}
	sdB := &SessionData{Player: buyer, Session: sessB}
	Sessions[1] = sdA
	Sessions[2] = sdB
	PlayerMgr.AddPlayer(seller)
	PlayerMgr.AddPlayer(buyer)

	return seller, buyer, sdA, sdB
}

func encodeStoreEntry(t *testing.T, name string, makeIndex int32, price int32, sellType byte) string {
	t.Helper()

	idx := &protocol.TItemIndex{SellType: sellType, MakeIndex: makeIndex, Price: price}
	idx.SetItemName(name)

	return protocol.EncodeBuffer(idx.Pack())
}

func TestStoreProtocolSizes(t *testing.T) {
	if len((&protocol.TItemIndex{}).Pack()) != 40 {
		t.Fatalf("TItemIndex size mismatch")
	}
	if len((&protocol.TStoreItem{}).Pack()) != 1+protocol.SizeTClientItem {
		t.Fatalf("TStoreItem size mismatch")
	}
	if got := len((&protocol.TUserStoreStateInfo{}).Pack()); got != protocol.SizeTUserStoreStateInfo {
		t.Fatalf("TUserStoreStateInfo size mismatch: %d", got)
	}
	if protocol.SizeTUserStoreStateInfo != 2320 {
		t.Fatalf("expected 2320, got %d", protocol.SizeTUserStoreStateInfo)
	}
}

func TestStartStore(t *testing.T) {
	seller, _, sdA, _ := setupStoreTest(t)

	ui := newBagUserItem(t, 11, 3)
	seller.BagItems = append(seller.BagItems, actor.ToActorItem(ui))

	entry := encodeStoreEntry(t, "炼狱", 11, 800, 0)
	handleStartStore(sdA.Session, sdA, 1, []byte(entry))

	if !seller.Store || seller.StoreItemCount() != 1 {
		t.Fatalf("stall not opened: store=%v items=%d", seller.Store, seller.StoreItemCount())
	}

	pkts := receivePackets(sdA.Session.SendChan)
	var gotOK bool
	for _, pkt := range pkts {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDSTARTSTORE_OK {
			gotOK = true
		}
	}
	if !gotOK {
		t.Fatal("expected SM_SENDSTARTSTORE_OK")
	}
}

func TestStartStoreRejectsUnknownItem(t *testing.T) {
	seller, _, sdA, _ := setupStoreTest(t)

	entry := encodeStoreEntry(t, "炼狱", 12, 800, 0)
	handleStartStore(sdA.Session, sdA, 1, []byte(entry))

	if seller.Store {
		t.Fatal("stall should not open for missing item")
	}

	for _, pkt := range receivePackets(sdA.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDSTARTSTORE_FAIL {
			return
		}
	}
	t.Fatal("expected SM_SENDSTARTSTORE_FAIL")
}

func TestQueryStore(t *testing.T) {
	seller, _, sdA, sdB := setupStoreTest(t)

	ui := newBagUserItem(t, 21, 3)
	seller.BagItems = append(seller.BagItems, actor.ToActorItem(ui))

	handleStartStore(sdA.Session, sdA, 1, []byte(encodeStoreEntry(t, "炼狱", 21, 900, 0)))
	receivePackets(sdA.Session.SendChan)

	handleQueryStore(sdB.Session, sdB, uint16(seller.ID), uint16(seller.X), uint16(seller.Y))

	var body []byte
	for _, pkt := range receivePackets(sdB.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg == nil || msg.Ident != protocol.SM_USERSTOREITEMS {
			continue
		}
		body = pkt[6+protocol.SizeDefaultMessage:]
	}

	if len(body) == 0 {
		t.Fatal("expected SM_USERSTOREITEMS")
	}

	raw, err := protocol.DecodeBuffer(string(body))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(raw) < protocol.SizeTUserStoreStateInfo {
		t.Fatalf("unexpected store state size: %d", len(raw))
	}

	if got := protocol.PascalString(raw[4:35]); got != "seller Stall" {
		t.Fatalf("unexpected store user name: %q", got)
	}
	if protocol.PascalString(raw[70+1:]) != "炼狱" {
		t.Fatalf("unexpected stall item name: %q", protocol.PascalString(raw[70+1:]))
	}
}

func TestBuyStoreItem(t *testing.T) {
	seller, buyer, sdA, sdB := setupStoreTest(t)

	ui := newBagUserItem(t, 31, 3)
	seller.BagItems = append(seller.BagItems, actor.ToActorItem(ui))

	handleStartStore(sdA.Session, sdA, 1, []byte(encodeStoreEntry(t, "炼狱", 31, 1000, 0)))
	receivePackets(sdA.Session.SendChan)

	handleBuyStoreItem(sdB.Session, sdB, uint16(seller.ID), []byte("炼狱/31"))

	if buyer.Gold != 4000 || seller.Gold != 1100 {
		t.Fatalf("unexpected gold: buyer=%d seller=%d", buyer.Gold, seller.Gold)
	}
	if len(buyer.BagItems) != 1 {
		t.Fatalf("buyer should own the item")
	}
	if seller.Store || seller.StoreItemCount() != 0 {
		t.Fatalf("seller stall should close after last item sold")
	}

	var gotOK bool
	for _, pkt := range receivePackets(sdB.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDBUYSTOREITEM_OK {
			gotOK = true
		}
	}
	if !gotOK {
		t.Fatal("expected SM_SENDBUYSTOREITEM_OK")
	}
}

func TestBuyStoreItemNotEnoughGold(t *testing.T) {
	seller, buyer, sdA, sdB := setupStoreTest(t)
	buyer.Gold = 10

	ui := newBagUserItem(t, 41, 3)
	seller.BagItems = append(seller.BagItems, actor.ToActorItem(ui))

	handleStartStore(sdA.Session, sdA, 1, []byte(encodeStoreEntry(t, "炼狱", 41, 1000, 0)))
	receivePackets(sdA.Session.SendChan)

	handleBuyStoreItem(sdB.Session, sdB, uint16(seller.ID), []byte("炼狱/41"))

	if !seller.Store || len(seller.BagItems) != 1 {
		t.Fatal("item should stay in stall")
	}

	for _, pkt := range receivePackets(sdB.Session.SendChan) {
		inner := decodeDefault(pkt)
		if inner != nil && inner.Ident == protocol.SM_SENDBUYSTOREITEM_FAIL && inner.Recog == -1 {
			return
		}
	}
	t.Fatal("expected SM_SENDBUYSTOREITEM_FAIL with -1")
}

func TestStopStore(t *testing.T) {
	seller, _, sdA, _ := setupStoreTest(t)

	ui := newBagUserItem(t, 51, 3)
	seller.BagItems = append(seller.BagItems, actor.ToActorItem(ui))

	handleStartStore(sdA.Session, sdA, 1, []byte(encodeStoreEntry(t, "炼狱", 51, 500, 0)))
	receivePackets(sdA.Session.SendChan)

	handleStopStore(sdA.Session, sdA)

	if seller.Store || seller.StoreItemCount() != 0 {
		t.Fatal("stall should be closed")
	}
	if len(seller.BagItems) != 1 {
		t.Fatal("items should remain in bag after closing stall")
	}

	for _, pkt := range receivePackets(sdA.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDSTOPSTORE_OK {
			return
		}
	}
	t.Fatal("expected SM_SENDSTOPSTORE_OK")
}

func TestStoreEntryRoundTrip(t *testing.T) {
	entry := &protocol.TItemIndex{SellType: 1, MakeIndex: 99, Price: 1234}
	entry.SetItemName(strings.Repeat("a", 40))

	got := protocol.UnpackTItemIndex(entry.Pack())
	if got.MakeIndex != 99 || got.Price != 1234 || got.SellType != 1 {
		t.Fatalf("unexpected round-trip: %+v", got)
	}
	if len(got.GetItemName()) != 30 {
		t.Fatalf("name should be truncated to 30 bytes, got %d", len(got.GetItemName()))
	}
}

var _ = item.ItemTypeWeapon
