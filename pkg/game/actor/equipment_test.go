package actor

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func addNewItem(t *testing.T, p *Player, name string, makeIndex int32) *TItem {
	t.Helper()

	attr := item.FindItem(name)
	if attr == nil {
		t.Fatalf("item %s not found", name)
	}

	userItem := item.NewUserItem(attr.Index)
	if userItem == nil {
		t.Fatalf("failed to create user item %s", name)
	}
	userItem.MakeIndex = makeIndex

	actorItem := ToActorItem(userItem)
	if actorItem == nil {
		t.Fatalf("failed to convert item %s", name)
	}
	if !p.AddItem(actorItem) {
		t.Fatalf("failed to add item %s to bag", name)
	}
	return actorItem
}

func TestTakeOnAndTakeOffWeapon(t *testing.T) {
	p := NewPlayer(8001, "equipper")
	p.Level = 10

	addNewItem(t, p, "木剑", 1)

	if !p.TakeOnItem(0) {
		t.Fatal("take on weapon failed")
	}
	if p.UseItems[protocol.U_WEAPON].MakeIndex != 1 {
		t.Errorf("expected weapon equipped, got makeIndex %d", p.UseItems[protocol.U_WEAPON].MakeIndex)
	}
	if len(p.BagItems) != 0 {
		t.Errorf("expected bag empty after equip, got %d", len(p.BagItems))
	}

	if !p.TakeOffItem(protocol.U_WEAPON) {
		t.Fatal("take off weapon failed")
	}
	if p.UseItems[protocol.U_WEAPON].Index != 0 {
		t.Error("expected weapon slot empty after take off")
	}
	if len(p.BagItems) != 1 {
		t.Errorf("expected item back in bag, got %d", len(p.BagItems))
	}
}

func TestTakeOnArmor(t *testing.T) {
	p := NewPlayer(8002, "armored")
	p.Level = 20

	addNewItem(t, p, "轻型盔甲(男)", 2)

	if !p.TakeOnItem(0) {
		t.Fatal("take on armor failed")
	}
	if p.UseItems[protocol.U_DRESS].MakeIndex != 2 {
		t.Errorf("expected armor equipped, got makeIndex %d", p.UseItems[protocol.U_DRESS].MakeIndex)
	}
}

func TestTakeOnReplacesExisting(t *testing.T) {
	p := NewPlayer(8003, "swapper")
	p.Level = 30

	addNewItem(t, p, "木剑", 3)
	if !p.TakeOnItem(0) {
		t.Fatal("first take on failed")
	}

	addNewItem(t, p, "铁剑", 4)
	if !p.TakeOnItem(0) {
		t.Fatal("second take on failed")
	}

	if p.UseItems[protocol.U_WEAPON].MakeIndex != 4 {
		t.Errorf("expected new weapon equipped, got %d", p.UseItems[protocol.U_WEAPON].MakeIndex)
	}

	foundOld := false
	for _, it := range p.BagItems {
		if it != nil && it.MakeIndex == 3 {
			foundOld = true
			break
		}
	}
	if !foundOld {
		t.Error("expected old weapon returned to bag")
	}
}

func TestTakeOnRejectsLowLevel(t *testing.T) {
	p := NewPlayer(8004, "lowlevel")
	p.Level = 1

	addNewItem(t, p, "炼狱", 5)

	if p.TakeOnItem(0) {
		t.Error("expected take on to fail for insufficient level")
	}
	if len(p.BagItems) != 1 {
		t.Error("expected item to remain in bag")
	}
}
