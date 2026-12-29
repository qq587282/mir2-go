package item

import (
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/protocol"
)

func newDrop(makeIndex int32, ownerID int32) *ItemDrop {
	return &ItemDrop{
		Item:       &TUserItem{MakeIndex: makeIndex, Index: 3},
		MakeIndex:  makeIndex,
		MapName:    "0",
		X:          10,
		Y:          10,
		OwnerID:    ownerID,
		CanPick:    true,
		CreateTime: time.Now(),
		ProtectFor: DefaultPickupProtect,
	}
}

func TestItemDropOwnershipProtection(t *testing.T) {
	drop := newDrop(1, 100)

	if !drop.CanBePickedBy(100, time.Now()) {
		t.Fatal("owner should pick up immediately")
	}
	if drop.CanBePickedBy(200, time.Now()) {
		t.Fatal("other player should be blocked during protection")
	}

	later := time.Now().Add(DefaultPickupProtect + time.Second)
	if !drop.CanBePickedBy(200, later) {
		t.Fatal("protection should expire")
	}
}

func TestItemDropExpiry(t *testing.T) {
	drop := newDrop(2, 0)

	if !drop.CanBePickedBy(1, time.Now()) {
		t.Fatal("fresh drop should be pickable")
	}

	old := time.Now().Add(-DefaultFloorItemLifetime - time.Second)
	drop.CreateTime = old
	if drop.CanBePickedBy(1, time.Now()) {
		t.Fatal("old drop should expire")
	}
}

func TestItemDropTimedItemExpiry(t *testing.T) {
	drop := newDrop(3, 0)
	drop.ExpiredAt = time.Now().Add(-time.Second)

	if drop.CanBePickedBy(1, time.Now()) {
		t.Fatal("expired item should not be pickable")
	}
}

func TestItemManagerGetPickableItems(t *testing.T) {
	mgr := NewItemManager()

	owned := newDrop(11, 500)
	other := newDrop(12, 999)
	mgr.Items[11] = owned
	mgr.Items[12] = other

	got := mgr.GetPickableItems("0", 10, 10, 500)
	if len(got) != 1 || got[0].MakeIndex != 11 {
		t.Fatalf("unexpected pickable items: %+v", got)
	}
}

func TestItemManagerClearExpired(t *testing.T) {
	mgr := NewItemManager()

	fresh := newDrop(21, 0)
	old := newDrop(22, 0)
	old.CreateTime = time.Now().Add(-DefaultFloorItemLifetime - time.Second)

	mgr.Items[21] = fresh
	mgr.Items[22] = old

	if removed := mgr.ClearExpired(time.Now()); removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}
	if len(mgr.Items) != 1 {
		t.Fatalf("expected 1 remaining item, got %d", len(mgr.Items))
	}
}

func TestDropItemSetsTimes(t *testing.T) {
	mgr := NewItemManager()

	ui := &TUserItem{MakeIndex: 1, Index: 3}
	mgr.DropItem(ui, "0", 5, 5, 77, true)

	drop := mgr.GetItem(1)
	if drop == nil {
		t.Fatal("drop not stored")
	}
	if drop.OwnerID != 77 || drop.ProtectFor != DefaultPickupProtect {
		t.Fatalf("unexpected drop meta: %+v", drop)
	}
	if drop.CreateTime.IsZero() {
		t.Fatal("create time should be set")
	}
}

func TestDropItemTimedExpiry(t *testing.T) {
	mgr := NewItemManager()

	ui := &TUserItem{MakeIndex: 2, Index: 3}
	ui.AddValue[0] = 1
	ui.MaxDate = protocol.DateTimeToDouble(time.Now().Add(-time.Hour))

	id := mgr.DropItem(ui, "0", 5, 5, 0, true)

	drop := mgr.GetItem(id)
	if drop == nil {
		t.Fatal("drop not stored")
	}
	if drop.CanBePickedBy(0, time.Now()) {
		t.Fatal("expired timed item should not be pickable")
	}
}
