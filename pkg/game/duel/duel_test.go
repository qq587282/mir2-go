package duel

import (
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
)

func newItem(t *testing.T, makeIndex int32, index uint16) *item.TUserItem {
	t.Helper()
	ui := item.NewUserItem(int(index))
	if ui == nil {
		t.Fatalf("unknown item index %d", index)
	}
	ui.MakeIndex = makeIndex
	return ui
}

func TestEngineAddAndFind(t *testing.T) {
	e := NewEngine(t.TempDir())

	if !e.Add("a", "b", 100, 200) {
		t.Fatal("add failed")
	}
	if e.Add("a", "b", 100, 200) {
		t.Fatal("duplicate duel should be rejected")
	}

	info := e.FindAny("a", "b")
	if info == nil {
		t.Fatal("duel not found")
	}
	if info.Owner.Gold != 100 || info.Duel.Gold != 200 {
		t.Fatalf("unexpected gold: %+v", info)
	}
	if found := e.Find("a", "c"); found != nil {
		t.Fatal("unexpected duel found")
	}
}

func TestEngineDefeatAndSettle(t *testing.T) {
	e := NewEngine(t.TempDir())

	e.Add("a", "b", 100, 200)
	e.AddItem("a", "b", newItem(t, 1, 3))
	e.AddItem("a", "b", newItem(t, 2, 10))

	if !e.Defeat("b", "a") {
		t.Fatal("defeat failed")
	}

	info := e.FindAny("a", "b")
	if info == nil || !info.Finish {
		t.Fatalf("expected finished duel: %+v", info)
	}

	items, gold, ok := e.Settle("b")
	if ok {
		t.Fatalf("loser should not settle, got %+v", items)
	}

	items, gold, ok = e.Settle("a")
	if !ok {
		t.Fatal("winner should settle")
	}
	if gold != 300 {
		t.Fatalf("expected 300 gold, got %d", gold)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if e.Count() != 0 {
		t.Fatalf("duel should be removed after settle")
	}

	if _, _, ok := e.Settle("a"); ok {
		t.Fatal("duel should only settle once")
	}
}

func TestEngineReverseDefeat(t *testing.T) {
	e := NewEngine(t.TempDir())

	e.Add("a", "b", 10, 20)

	if !e.Defeat("a", "b") {
		t.Fatal("defeat failed")
	}

	info := e.FindAny("b", "a")
	if info == nil || info.Owner.Victory || !info.Duel.Victory {
		t.Fatalf("unexpected result: %+v", info)
	}

	if _, gold, ok := e.Settle("b"); !ok || gold != 30 {
		t.Fatalf("unexpected settle: gold=%d ok=%v", gold, ok)
	}
}

func TestEnginePersist(t *testing.T) {
	dir := t.TempDir()
	e := NewEngine(dir)

	e.Add("a", "b", 10, 20)
	e.AddItem("a", "b", newItem(t, 5, 3))

	if err := e.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded := NewEngine(dir)
	if err := loaded.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}

	info := loaded.Find("a", "b")
	if info == nil {
		t.Fatal("duel not restored")
	}
	if len(info.Items) != 1 || info.Items[0].MakeIndex != 5 {
		t.Fatalf("unexpected items: %+v", info.Items)
	}
}

func TestInfoHas(t *testing.T) {
	info := &Info{Owner: Side{CharName: "a"}, Duel: Side{CharName: "b"}}
	if !info.Has("a") || !info.Has("b") || info.Has("c") {
		t.Fatal("Has mismatch")
	}
	if info.StartTime.IsZero() {
		info.StartTime = time.Now()
	}
}
