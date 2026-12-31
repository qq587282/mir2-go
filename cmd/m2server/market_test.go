package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/market"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func newTestSession() (*network.GateSession, chan []byte) {
	ch := make(chan []byte, 16)
	return &network.GateSession{Alive: true, SendChan: ch}, ch
}

func receivePackets(ch chan []byte) [][]byte {
	var out [][]byte
	for {
		select {
		case pkt := <-ch:
			out = append(out, pkt)
		default:
			return out
		}
	}
}

// decodeDefault strips the 6-byte RUNGATECODE frame and returns the default message.
func decodeDefault(pkt []byte) *protocol.TDefaultMessage {
	if len(pkt) < 6+protocol.SizeDefaultMessage {
		return nil
	}
	return protocol.UnpackDefaultMessage(pkt[6:])
}

func setupMarketTest(t *testing.T) *market.SellEngine {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	prev := sellEngine
	sellEngine = market.NewSellEngine(market.Config{TaxRate: 10, MaxCount: 10, DataDir: t.TempDir()})
	t.Cleanup(func() { sellEngine = prev })
	return sellEngine
}

func newBagActorItem(t *testing.T, makeIndex int32, index uint16) *actor.TItem {
	t.Helper()

	ui := item.NewUserItem(int(index))
	if ui == nil {
		t.Fatalf("unknown item index %d", index)
	}
	ui.MakeIndex = makeIndex
	return actor.ToActorItem(ui)
}

func newBagUserItem(t *testing.T, makeIndex int32, index uint16) *item.TUserItem {
	t.Helper()

	ui := item.NewUserItem(int(index))
	if ui == nil {
		t.Fatalf("unknown item index %d", index)
	}
	ui.MakeIndex = makeIndex
	return ui
}

func TestMakeLong(t *testing.T) {
	if got := makeLong(0xFFFF, 0x0001); got != 0x1FFFF {
		t.Fatalf("unexpected makeLong: %d", got)
	}
}

func TestBuildSellItemList(t *testing.T) {
	engine := setupMarketTest(t)

	if code := engine.Add("seller", newBagUserItem(t, 5, 3), 2500); code != market.AddOK {
		t.Fatalf("add failed: %d", code)
	}

	list, _ := engine.List(market.ListTypeAll, 0)
	body := buildSellItemList(list, "buyer")
	text := string(body)

	parts := strings.Split(strings.TrimSuffix(text, "/"), "/")
	if len(parts) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(parts))
	}

	raw, err := protocol.DecodeBuffer(parts[0])
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(raw) < protocol.ActorNameLen+1+8+protocol.SizeTClientItem {
		t.Fatalf("unexpected entry size: %d", len(raw))
	}

	if raw[0] != byte(len("seller")) || string(raw[1:1+len("seller")]) != "seller" {
		t.Fatalf("unexpected char name encoding: %q", raw[:15])
	}

	if got := protocol.PascalString(raw[15+8:]); got != "炼狱" {
		t.Fatalf("unexpected item name: %q", got)
	}
}

func TestHandleSellOffItem(t *testing.T) {
	engine := setupMarketTest(t)

	sess, ch := newTestSession()
	player := actor.NewPlayer(1, "seller")
	player.BagItems = append(player.BagItems, newBagActorItem(t, 100, 3))

	sd := &SessionData{Player: player}

	handleSellOffItem(sess, sd, 1, uint16(100&0xFFFF), uint16(100>>16), encodeTextBody("1500/炼狱"))

	if len(player.BagItems) != 0 {
		t.Fatalf("item should be removed from bag, got %d items", len(player.BagItems))
	}
	if engine.Count() != 1 {
		t.Fatalf("expected 1 listed record, got %d", engine.Count())
	}

	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("expected response packets")
	}

	msg := decodeDefault(pkts[0])
	if msg == nil {
		t.Fatal("invalid packet header")
	}
	if msg.Ident != protocol.SM_SENDUSERSELLOFFITEM_OK {
		t.Fatalf("expected SM_SENDUSERSELLOFFITEM_OK, got %d", msg.Ident)
	}
}

func TestHandleSellOffItemRejectsUnknownName(t *testing.T) {
	setupMarketTest(t)

	sess, ch := newTestSession()
	player := actor.NewPlayer(2, "seller")
	player.BagItems = append(player.BagItems, newBagActorItem(t, 200, 3))

	handleSellOffItem(sess, &SessionData{Player: player}, 1, uint16(200&0xFFFF), uint16(200>>16), encodeTextBody("1500/铁剑"))

	if len(player.BagItems) != 1 {
		t.Fatalf("item should stay in bag")
	}

	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("expected failure packet")
	}
	msg := decodeDefault(pkts[0])
	if msg.Ident != protocol.SM_SENDUSERSELLOFFITEM_FAIL {
		t.Fatalf("expected failure, got %d", msg.Ident)
	}
}

func TestHandleBuySellOffItem(t *testing.T) {
	engine := setupMarketTest(t)

	sellerItem := newBagUserItem(t, 300, 3)
	if code := engine.Add("seller", sellerItem, 1000); code != market.AddOK {
		t.Fatalf("add failed: %d", code)
	}

	sess, ch := newTestSession()
	buyer := actor.NewPlayer(3, "buyer")
	buyer.Gold = 5000

	handleBuySellOffItem(sess, &SessionData{Player: buyer}, protocol.CM_SENDBUYSELLOFFITEM, 1, uint16(300&0xFFFF), uint16(300>>16), encodeTextBody("炼狱"))

	if buyer.Gold != 4000 {
		t.Fatalf("expected gold 4000, got %d", buyer.Gold)
	}
	if len(buyer.BagItems) != 1 {
		t.Fatalf("expected bought item in bag, got %d", len(buyer.BagItems))
	}
	if engine.Count() != 0 {
		t.Fatalf("listed item should be gone")
	}

	var ok bool
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDBUYSELLOFFITEM_OK {
			ok = true
		}
	}
	if !ok {
		t.Fatal("expected SM_SENDBUYSELLOFFITEM_OK")
	}
}

func TestHandleBuySellOffItemNotEnoughGold(t *testing.T) {
	engine := setupMarketTest(t)

	if code := engine.Add("seller", newBagUserItem(t, 400, 3), 999999); code != market.AddOK {
		t.Fatalf("add failed: %d", code)
	}

	sess, ch := newTestSession()
	buyer := actor.NewPlayer(4, "buyer")
	buyer.Gold = 100

	handleBuySellOffItem(sess, &SessionData{Player: buyer}, protocol.CM_SENDBUYSELLOFFITEM, 1, uint16(400&0xFFFF), uint16(400>>16), encodeTextBody("炼狱"))

	if engine.Count() != 1 {
		t.Fatalf("item should stay listed")
	}

	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SENDBUYSELLOFFITEM_FAIL {
			return
		}
	}
	t.Fatal("expected SM_SENDBUYSELLOFFITEM_FAIL")
}

func TestHandleGetSellItemGold(t *testing.T) {
	engine := setupMarketTest(t)

	if code := engine.Add("seller", newBagUserItem(t, 500, 3), 2000); code != market.AddOK {
		t.Fatalf("add failed: %d", code)
	}

	info := engine.Find(500, "")
	if info == nil {
		t.Fatal("listed item not found")
	}
	if !engine.MoveToSold(info) {
		t.Fatal("move to sold failed")
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(5, "seller")

	handleGetSellItemGold(sess, &SessionData{Player: player}, uint16(500&0xFFFF), uint16(500>>16), nil)

	if player.Gold != 1800 {
		t.Fatalf("expected 1800 gold after tax, got %d", player.Gold)
	}

	found := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_GOLDCHANGED {
			found = true
		}
	}
	if !found {
		t.Fatal("expected SM_GOLDCHANGED")
	}
}
