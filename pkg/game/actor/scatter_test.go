package actor

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/item"
)

func TestPlayerDeathScattersBagItems(t *testing.T) {
	prevRate := DieScatterBagRate
	DieScatterBagRate = 1
	t.Cleanup(func() { DieScatterBagRate = prevRate })

	player := NewPlayer(80001, "victim")
	player.MapName = "0"
	player.X, player.Y = 10, 10
	player.Alive = true

	item.AddItem(item.ItemAttr{Name: "测试散落物", StdMode: 5, Shape: 0, DuraMax: 10})
	attr := item.FindItem("测试散落物")
	if attr == nil {
		t.Fatal("scatter item missing")
	}

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 90001
	ui.Dura = 10
	ui.DuraMax = 10
	player.BagItems = append(player.BagItems, ToActorItem(ui))

	player.HP = 0
	player.Die(nil)

	if len(player.BagItems) != 0 {
		t.Fatalf("bag should be cleared, got %d", len(player.BagItems))
	}

	drops := item.DefaultItemManager.GetMapItems("0", 10, 10)
	if len(drops) == 0 {
		t.Fatal("scatter item should be dropped on ground")
	}
}

func TestPlayerDeathKeepsBagWhenRateHigh(t *testing.T) {
	prevRate := DieScatterBagRate
	DieScatterBagRate = 1000
	t.Cleanup(func() { DieScatterBagRate = prevRate })

	player := NewPlayer(80002, "lucky")
	player.MapName = "0"
	player.X, player.Y = 10, 10
	player.Alive = true

	item.AddItem(item.ItemAttr{Name: "测试保留物", StdMode: 5, Shape: 0, DuraMax: 10})
	attr := item.FindItem("测试保留物")
	if attr == nil {
		t.Fatal("keep item missing")
	}

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 90002
	ui.Dura = 10
	ui.DuraMax = 10
	player.BagItems = append(player.BagItems, ToActorItem(ui))

	player.HP = 0
	player.Die(nil)

	if len(player.BagItems) != 1 {
		t.Fatalf("unscattered item should stay in bag, got %d", len(player.BagItems))
	}
}
