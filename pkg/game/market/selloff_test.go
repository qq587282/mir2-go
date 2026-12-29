package market

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
)

func newTestEngine(t *testing.T) *SellEngine {
	t.Helper()
	return NewSellEngine(Config{
		TaxRate:  10,
		MaxCount: 3,
		DataDir:  t.TempDir(),
	})
}

func newBagItem(makeIndex int32, index uint16) *item.TUserItem {
	ui := item.NewUserItem(int(index))
	if ui == nil {
		return nil
	}
	ui.MakeIndex = makeIndex
	return ui
}

func TestSellEngineAddAndList(t *testing.T) {
	e := newTestEngine(t)

	weapon := newBagItem(1, 3)
	if got := e.Add("hero", weapon, 1000); got != AddOK {
		t.Fatalf("expected AddOK, got %d", got)
	}

	armor := newBagItem(2, 10)
	if got := e.Add("hero", armor, 500); got != AddOK {
		t.Fatalf("expected AddOK, got %d", got)
	}

	if e.Count() != 2 || e.CharCount() != 1 {
		t.Fatalf("unexpected counts: %d/%d", e.Count(), e.CharCount())
	}

	list, pages := e.List(ListTypeAll, 0)
	if len(list) != 2 || pages != 1 {
		t.Fatalf("unexpected list: %d pages=%d", len(list), pages)
	}

	weapons, _ := e.List(ListTypeWeapon, 0)
	if len(weapons) != 1 || weapons[0].UserItem.MakeIndex != 1 {
		t.Fatalf("unexpected weapon list: %+v", weapons)
	}

	jewels, _ := e.List(ListTypeJewel, 0)
	if len(jewels) != 0 {
		t.Fatalf("expected empty jewel list, got %d", len(jewels))
	}
}

func TestSellEngineCountLimit(t *testing.T) {
	e := newTestEngine(t)

	for i := int32(1); i <= 3; i++ {
		if got := e.Add("hero", newBagItem(i, 10), 100); got != AddOK {
			t.Fatalf("add %d: got %d", i, got)
		}
	}

	if got := e.Add("hero", newBagItem(4, 10), 100); got != AddFailCountLimit {
		t.Fatalf("expected AddFailCountLimit, got %d", got)
	}
}

func TestSellEngineDeleteAndFind(t *testing.T) {
	e := newTestEngine(t)

	ui := newBagItem(42, 3)
	e.Add("hero", ui, 800)

	if found := e.Find(42, "炼狱"); found == nil {
		t.Fatalf("expected to find item by name")
	}
	if found := e.Find(42, "铁剑"); found != nil {
		t.Fatalf("name mismatch should not match")
	}

	if !e.Delete("hero", 42) {
		t.Fatalf("delete failed")
	}
	if e.Find(42, "") != nil {
		t.Fatalf("item still present after delete")
	}
}

func TestSellEnginePagination(t *testing.T) {
	e := newTestEngine(t)
	e.cfg.MaxCount = 100

	for i := int32(1); i <= 25; i++ {
		e.Add("hero", newBagItem(i, 10), 100)
	}

	if pages := PageCount(25); pages != 3 {
		t.Fatalf("expected 3 pages, got %d", pages)
	}

	list, pages := e.List(ListTypeAll, 1)
	if pages != 3 || len(list) != 10 {
		t.Fatalf("unexpected page: len=%d pages=%d", len(list), pages)
	}

	list, _ = e.List(ListTypeAll, 2)
	if len(list) != 5 {
		t.Fatalf("expected 5 items on last page, got %d", len(list))
	}

	list, _ = e.List(ListTypeAll, 3)
	if len(list) != 0 {
		t.Fatalf("expected empty page, got %d", len(list))
	}
}

func TestSellEngineBuyFlow(t *testing.T) {
	e := newTestEngine(t)

	ui := newBagItem(7, 3)
	e.Add("seller", ui, 1000)

	info := e.Find(7, "")
	if info == nil {
		t.Fatalf("item not found")
	}
	if !e.MoveToSold(info) {
		t.Fatalf("move to sold failed")
	}
	if e.Count() != 0 {
		t.Fatalf("item still listed after sale")
	}

	gold, tax, ok := e.TakeGold("seller", 7)
	if !ok {
		t.Fatalf("take gold failed")
	}
	if gold != 900 || tax != 100 {
		t.Fatalf("unexpected gold/tax: %d/%d", gold, tax)
	}

	if _, _, ok := e.TakeGold("seller", 7); ok {
		t.Fatalf("gold should only be taken once")
	}
}

func TestSellEngineExpiredCleanup(t *testing.T) {
	e := newTestEngine(t)

	ui := newBagItem(9, 10)
	ui.AddValue[0] = 1
	ui.MaxDate = 1

	e.Add("hero", ui, 100)
	e.Add("hero", newBagItem(10, 10), 100)

	if removed := e.RemoveExpired(time.Now()); removed != 1 {
		t.Fatalf("expected 1 expired record, got %d", removed)
	}
	if e.Count() != 1 {
		t.Fatalf("expected 1 remaining record, got %d", e.Count())
	}
}

func TestSellEnginePersist(t *testing.T) {
	dir := t.TempDir()
	e := NewSellEngine(Config{TaxRate: 10, MaxCount: 10, DataDir: dir})

	ui := newBagItem(33, 3)
	e.Add("hero", ui, 1234)

	if err := e.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded := NewSellEngine(Config{TaxRate: 10, MaxCount: 10, DataDir: dir})
	if err := loaded.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}

	if loaded.Count() != 1 {
		t.Fatalf("expected 1 record after load, got %d", loaded.Count())
	}

	info := loaded.Find(33, "")
	if info == nil || info.SellGold != 1234 || info.CharName != "hero" {
		t.Fatalf("unexpected loaded record: %+v", info)
	}
}

func TestSellEngineSaveMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "market")
	e := NewSellEngine(Config{MaxCount: 10, DataDir: dir})
	e.Add("hero", newBagItem(1, 10), 10)

	if err := e.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
}
