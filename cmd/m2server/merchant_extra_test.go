package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func loadTestMap(name string) (*gamemap.GameMap, error) {
	return gamemap.GetMapManager().LoadMap(name, "")
}

func TestSellPriceOf(t *testing.T) {
	attr := item.GetItemByIndex(3) // 炼狱 5000
	if attr == nil {
		t.Fatal("item missing")
	}
	if got := sellPriceOf(attr); got != 2500 {
		t.Fatalf("expected 2500, got %d", got)
	}

	cheap := &item.ItemAttr{Price: 1}
	if got := sellPriceOf(cheap); got != 1 {
		t.Fatalf("expected minimum 1, got %d", got)
	}
}

func TestHandleMerchantQuerySellPrice(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9802, "seller")

	ui := item.NewUserItem(40)
	ui.MakeIndex = 77
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))

	attr := item.GetItemByIndex(40)
	body := []byte(protocol.EncodeBuffer([]byte(attr.Name)))
	handleMerchantQuerySellPrice(sess, &SessionData{Player: player}, 77, 0, body)

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDBUYPRICE {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Recog != sellPriceOf(attr) {
		t.Fatalf("expected price %d, got %d", sellPriceOf(attr), msg.Recog)
	}
}

func TestHandleUserGetDetailItem(t *testing.T) {
	sess, ch := newTestSession()
	player := actor.NewPlayer(9803, "buyer")

	handleUserGetDetailItem(sess, &SessionData{Player: player}, 1, encodeTextBody("炼狱"))

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDDETAILGOODSLIST {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Param != 1 {
		t.Fatalf("expected 1 item, got %d", msg.Param)
	}
	raw, err := protocol.DecodeBuffer(string(pkts[0][6+protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if !strings.HasSuffix(string(raw), "/") {
		t.Fatal("detail list should include slash-terminated encoded item")
	}
}

func TestHandleWantMiniMap(t *testing.T) {
	prev := miniMapIndexes
	miniMapIndexes = map[string]uint16{"0": 101}
	t.Cleanup(func() { miniMapIndexes = prev })

	sess, ch := newTestSession()
	player := actor.NewPlayer(9804, "mapper")
	player.MapName = "0"

	handleWantMiniMap(sess, &SessionData{Player: player})

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	msg := decodeDefault(pkts[0])
	if msg == nil {
		t.Fatal("message should decode")
	}
	if msg.Ident != protocol.SM_READMINIMAP_OK {
		t.Fatalf("unexpected minimap message: %d", msg.Ident)
	}
	if msg.Param != 101 {
		t.Fatalf("minimap index = %d, want 101", msg.Param)
	}
}

func TestHandleWantMiniMapUnknownMapFails(t *testing.T) {
	prev := miniMapIndexes
	miniMapIndexes = map[string]uint16{"0": 101}
	t.Cleanup(func() { miniMapIndexes = prev })

	sess, ch := newTestSession()
	player := actor.NewPlayer(9806, "mapper")
	player.MapName = "unknown"

	handleWantMiniMap(sess, &SessionData{Player: player})

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_READMINIMAP_FAIL {
		t.Fatalf("expected SM_READMINIMAP_FAIL, got %+v", msg)
	}
}

func TestHandleUserMakeDrugItem(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9805, "alchemist")

	for i := 0; i < 2; i++ {
		ui := item.NewUserItem(40) // 金创药(小)
		ui.MakeIndex = int32(100 + i)
		player.BagItems = append(player.BagItems, actor.ToActorItem(ui))
	}

	handleUserMakeDrugItem(sess, &SessionData{Player: player}, encodeTextBody("强效金创药"))

	found := false
	for _, it := range player.BagItems {
		attr := item.GetItemByIndex(int(it.Index))
		if attr != nil && attr.Name == "强效金创药" {
			found = true
		}
		if attr != nil && attr.Name == "金创药(小)" {
			t.Fatal("materials should be consumed")
		}
	}
	if !found {
		t.Fatal("crafted item should be in bag")
	}
}

func TestHandleUserMakeDrugItemMissingMaterials(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9806, "poor")

	handleUserMakeDrugItem(sess, &SessionData{Player: player}, encodeTextBody("强效金创药"))

	if len(player.BagItems) != 0 {
		t.Fatal("nothing should be crafted without materials")
	}
}

func TestHandleHorseRun(t *testing.T) {
	m, err := loadTestMap("946")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := actor.NewPlayer(9807, "rider")
	player.MapName = "946"
	player.X, player.Y = 10, 10
	player.OnHorse = true
	m.AddPlayer(player)
	t.Cleanup(func() { m.DelPlayer(player.ID) })

	sess, ch := newTestSession()

	prevSessions := Sessions
	Sessions = map[int32]*SessionData{sess.SessionID: {Player: player, Session: sess}}
	t.Cleanup(func() { Sessions = prevSessions })

	handleHorseRun(sess, Sessions[sess.SessionID], 12, 10, 0)

	if player.X != 12 {
		t.Fatalf("expected move to x=12, got %d", player.X)
	}
	if len(receivePackets(ch)) == 0 {
		t.Fatal("horse run should broadcast")
	}
}

func TestHandleHorseRunRequiresHorse(t *testing.T) {
	m, err := loadTestMap("947")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := actor.NewPlayer(9808, "walker")
	player.MapName = "947"
	player.X, player.Y = 10, 10
	m.AddPlayer(player)
	t.Cleanup(func() { m.DelPlayer(player.ID) })

	sess, ch := newTestSession()
	handleHorseRun(sess, &SessionData{Player: player}, 12, 10, 0)

	if player.X != 10 {
		t.Fatal("player without horse should not move")
	}
	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("expected action failure response without horse")
	}
}

func TestConsumeMaterials(t *testing.T) {
	player := actor.NewPlayer(9809, "crafter")

	for i := 0; i < 2; i++ {
		ui := item.NewUserItem(40)
		ui.MakeIndex = int32(200 + i)
		player.BagItems = append(player.BagItems, actor.ToActorItem(ui))
	}

	if !consumeMaterials(player, []string{"金创药(小)", "金创药(小)"}) {
		t.Fatal("materials should be consumed")
	}
	if len(player.BagItems) != 0 {
		t.Fatalf("expected empty bag, got %d", len(player.BagItems))
	}

	if consumeMaterials(player, []string{"金创药(小)"}) {
		t.Fatal("should fail without materials")
	}
}
