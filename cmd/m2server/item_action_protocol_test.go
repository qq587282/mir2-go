package main

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestHandleEatByMakeIndex(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "协议测试药", StdMode: 0, Shape: 0, HP: 30, DuraMax: 1})
	attr := item.FindItem("协议测试药")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(89701, "eater")
	player.Alive = true
	player.HP, player.MaxHP = 50, 100

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 1111
	ui.Dura = 1
	// 放在下标 1，证明按 MakeIndex 而不是下标查找
	player.BagItems = append(player.BagItems, &actor.TItem{MakeIndex: 999}, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	body := []byte(protocol.EncodeBuffer([]byte(attr.Name)))
	handleEat(sess, sd, 1111, 0, body)

	if player.HP != 80 {
		t.Fatalf("expected HP 80, got %d", player.HP)
	}
	if len(player.BagItems) != 1 {
		t.Fatalf("potion should be consumed, bag=%d", len(player.BagItems))
	}
	if len(receivePackets(ch)) == 0 {
		t.Fatal("expected response packet")
	}
}

func TestHandleDropItemByMakeIndex(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "协议丢弃剑", StdMode: 5, Shape: 0, DuraMax: 10})
	attr := item.FindItem("协议丢弃剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89702, "dropper")
	player.MapName = "0"
	player.X, player.Y = 60, 60

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 2222
	ui.Dura, ui.DuraMax = 10, 10
	player.BagItems = append(player.BagItems, &actor.TItem{MakeIndex: 888}, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	handleDropItem(sess, sd, 2222, 0)

	if len(player.BagItems) != 1 || player.BagItems[0].MakeIndex != 888 {
		t.Fatalf("only target item should be dropped: %+v", player.BagItems)
	}
}

func TestTakeOnAndOffByMakeIndex(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "协议穿戴剑", StdMode: 5, Shape: 0, DuraMax: 10, ItemType: item.ItemTypeWeapon})
	attr := item.FindItem("协议穿戴剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89703, "equipper")
	player.Level = 10

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 3333
	ui.Dura, ui.DuraMax = 10, 10
	player.BagItems = append(player.BagItems, &actor.TItem{MakeIndex: 777}, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	handleTakeOnItem(sess, sd, 3333, 0)

	if player.UseItems[protocol.U_WEAPON].MakeIndex != 3333 {
		t.Fatalf("weapon should be equipped, got %+v", player.UseItems[protocol.U_WEAPON])
	}

	handleTakeOffItem(sess, sd, 3333, 0)

	if player.UseItems[protocol.U_WEAPON].MakeIndex != 0 {
		t.Fatal("weapon should be unequipped")
	}
	if len(player.BagItems) != 2 {
		t.Fatalf("bag should have both items, got %d", len(player.BagItems))
	}
}

func TestHandlePickUpByCoords(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "协议拾取药", StdMode: 0, Shape: 0, HP: 10, DuraMax: 1})
	attr := item.FindItem("协议拾取药")
	if attr == nil {
		t.Fatal("item missing")
	}

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })
	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89704, "picker")
	player.MapName = "0"
	player.X, player.Y = 60, 60

	near := item.NewUserItem(attr.Index)
	near.MakeIndex = item.DefaultItemManager.GetNextIndex()
	near.Name = attr.Name
	far := item.NewUserItem(attr.Index)
	far.MakeIndex = item.DefaultItemManager.GetNextIndex()
	far.Name = attr.Name

	item.DefaultItemManager.AddItem(&item.ItemDrop{Item: near, MapName: "0", X: 60, Y: 60, CanPick: true, CreateTime: time.Now()})
	item.DefaultItemManager.AddItem(&item.ItemDrop{Item: far, MapName: "0", X: 61, Y: 60, CanPick: true, CreateTime: time.Now()})
	t.Cleanup(func() {
		item.DefaultItemManager.DelItem(near.MakeIndex)
		item.DefaultItemManager.DelItem(far.MakeIndex)
	})

	sd := &SessionData{Player: player, Session: sess}
	handlePickUp(sess, sd, 61, 60)

	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 picked item, got %d", len(player.BagItems))
	}
	if player.BagItems[0].MakeIndex != far.MakeIndex {
		t.Fatalf("should pick item at (11,10), got makeIndex %d", player.BagItems[0].MakeIndex)
	}
}
