package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

// addTestBox 给玩家放入一个宝箱物品（StdMode 40、Shape 12+）。
func addTestBox(t *testing.T, player *actor.Player, makeIndex int32, shape byte) *actor.TItem {
	t.Helper()

	const boxName = "测试宝箱"
	attr := item.FindItem(boxName)
	if attr == nil {
		item.AddItem(item.ItemAttr{
			Name:    boxName,
			StdMode: item.BoxItemStdMode,
			Shape:   shape,
			Weight:  1,
			DuraMax: 1,
		})
		attr = item.FindItem(boxName)
	}
	if attr == nil {
		t.Fatal("box item template missing")
	}

	ui := item.NewUserItem(attr.Index)
	if ui == nil {
		t.Fatal("box item creation failed")
	}
	ui.MakeIndex = makeIndex
	it := actor.ToActorItem(ui)
	player.BagItems = append(player.BagItems, it)
	return it
}

func TestIsBoxItem(t *testing.T) {
	item.AddItem(item.ItemAttr{Name: "测试宝箱A", StdMode: item.BoxItemStdMode, Shape: 12, DuraMax: 1})
	attr := item.FindItem("测试宝箱A")
	if attr == nil {
		t.Fatal("box item template missing")
	}
	if !item.IsBoxItem(attr) {
		t.Fatal("item should be a box")
	}
	if item.BoxTypeOf(attr) != 0 {
		t.Fatalf("unexpected box type: %d", item.BoxTypeOf(attr))
	}

	normal := item.GetItemByIndex(0)
	if item.IsBoxItem(normal) {
		t.Fatal("normal item should not be a box")
	}
}

func TestOpenBoxCreatesSlots(t *testing.T) {
	player := actor.NewPlayer(9901, "boxer")

	if !player.OpenBox(0) {
		t.Fatal("open box should succeed")
	}
	if !player.IsBoxOpen() {
		t.Fatal("box should be open")
	}

	count := 0
	for i := 0; i < item.BoxSlotCount; i++ {
		if player.BoxSlots[i] != nil {
			count++
		}
	}
	if count == 0 {
		t.Fatal("box should contain items")
	}
	if player.BoxRemaining() != count {
		t.Fatalf("remaining mismatch: %d vs %d", player.BoxRemaining(), count)
	}
}

func TestTakeBoxItem(t *testing.T) {
	player := actor.NewPlayer(9902, "boxer")
	player.OpenBox(0)

	index := player.BoxAvailableIndex()
	if index < 0 {
		t.Fatal("should have available slot")
	}

	it := player.TakeBoxItem(index)
	if it == nil {
		t.Fatal("should take item")
	}
	if player.TakeBoxItem(index) != nil {
		t.Fatal("same slot should not be taken twice")
	}
}

func TestCloseBoxReturnsRemaining(t *testing.T) {
	player := actor.NewPlayer(9903, "boxer")
	player.OpenBox(0)

	before := player.BoxRemaining()
	remaining := player.CloseBox()
	if len(remaining) != before {
		t.Fatalf("expected %d remaining items, got %d", before, len(remaining))
	}
	if player.IsBoxOpen() {
		t.Fatal("box should be closed")
	}
}

func TestHandleOpenItemBox(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9904, "boxer")
	addTestBox(t, player, 500, 12)

	handleOpenItemBox(sess, &SessionData{Player: player}, 500, encodeTextBody("测试宝箱"))

	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("expected open box response")
	}

	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_OPENITEMBOX_OK {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if !player.IsBoxOpen() {
		t.Fatal("box should be open")
	}
}

func TestHandleOpenItemBoxNotBox(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9905, "boxer")

	ui := item.NewUserItem(0) // 木剑
	ui.MakeIndex = 501
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))

	handleOpenItemBox(sess, &SessionData{Player: player}, 501, encodeTextBody("木剑"))

	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("expected failure response")
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_OPENITEMBOX_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if player.IsBoxOpen() {
		t.Fatal("box should not open")
	}
}

func TestHandleGetSelBoxItemNum(t *testing.T) {
	sess, ch := newTestSession()
	player := actor.NewPlayer(9906, "boxer")
	player.OpenBox(0)

	handleGetSelBoxItemNum(sess, &SessionData{Player: player})

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}

	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_GETSELBOXITEMNUM {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Recog >= int32(item.BoxSlotCount) {
		t.Fatalf("unexpected index: %d", msg.Recog)
	}
}

func TestHandleGetSelBoxItem(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9907, "boxer")
	player.OpenBox(0)

	index := player.BoxAvailableIndex()
	if index < 0 {
		t.Fatal("no available slot")
	}

	handleGetSelBoxItem(sess, &SessionData{Player: player}, int32(index))

	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 item in bag, got %d", len(player.BagItems))
	}
}

func TestHandleGetBackItemBox(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9908, "boxer")
	player.OpenBox(0)

	remaining := player.BoxRemaining()
	handleGetBackItemBox(sess, &SessionData{Player: player})

	if player.IsBoxOpen() {
		t.Fatal("box should be closed")
	}
	if len(player.BagItems) != remaining {
		t.Fatalf("expected %d items returned, got %d", remaining, len(player.BagItems))
	}
}

func TestHandleGetBackItemBoxNotOpen(t *testing.T) {
	sess, ch := newTestSession()
	player := actor.NewPlayer(9909, "boxer")

	handleGetBackItemBox(sess, &SessionData{Player: player})

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_GETBACKITEMBOX_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}
