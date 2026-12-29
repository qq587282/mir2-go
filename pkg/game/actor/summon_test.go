package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestMakeSummon(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("927", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	owner := NewPlayer(9301, "owner")
	owner.MapName = "927"
	owner.X, owner.Y = 10, 10
	m.AddPlayer(owner)
	t.Cleanup(func() { m.DelPlayer(owner.ID) })

	summon := NewMonster(9302, "summon", 1)
	summon.MakeSummon(owner, time.Minute)

	if !summon.IsSummon {
		t.Fatal("monster should be marked as summon")
	}
	if summon.SummonOwnerID != owner.ID {
		t.Fatalf("unexpected owner: %d", summon.SummonOwnerID)
	}
	if summon.Master != owner {
		t.Fatal("master should be set")
	}
	if summon.SummonExpired(time.Now()) {
		t.Fatal("summon should not expire immediately")
	}
}

func TestSummonExpiry(t *testing.T) {
	summon := NewMonster(9303, "summon", 1)
	summon.MakeSummon(NewPlayer(9304, "owner"), time.Second)

	if !summon.SummonExpired(time.Now().Add(2 * time.Second)) {
		t.Fatal("summon should expire after duration")
	}

	plain := NewMonster(9305, "plain", 1)
	if plain.SummonExpired(time.Now().Add(24 * time.Hour)) {
		t.Fatal("non-summon should never expire")
	}
}

func TestProcessSummonsRemovesExpired(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("928", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	owner := NewPlayer(9306, "owner")
	owner.MapName = "928"
	m.AddPlayer(owner)
	t.Cleanup(func() { m.DelPlayer(owner.ID) })

	summon := NewMonster(9307, "summon", 1)
	summon.MapName = "928"
	summon.X, summon.Y = 10, 10
	summon.MakeSummon(owner, time.Second)
	GetMonsterManager().AddMonster(summon)
	m.AddMonster(summon)

	if removed := ProcessSummons(time.Now()); removed != 0 {
		t.Fatalf("nothing should be removed yet, got %d", removed)
	}

	if removed := ProcessSummons(time.Now().Add(2 * time.Second)); removed != 1 {
		t.Fatalf("expected 1 summon removed, got %d", removed)
	}

	if GetMonsterManager().GetMonster(summon.ID) != nil {
		t.Fatal("expired summon should be removed from manager")
	}
}

func TestDismissSummons(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("929", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	owner := NewPlayer(9308, "owner")
	owner.MapName = "929"
	m.AddPlayer(owner)
	t.Cleanup(func() { m.DelPlayer(owner.ID) })

	summon := NewMonster(9309, "summon", 1)
	summon.MapName = "929"
	summon.MakeSummon(owner, time.Hour)
	GetMonsterManager().AddMonster(summon)
	m.AddMonster(summon)

	if removed := DismissSummons(owner.ID); removed != 1 {
		t.Fatalf("expected 1 dismissed summon, got %d", removed)
	}
	if GetMonsterManager().GetMonster(summon.ID) != nil {
		t.Fatal("dismissed summon should be removed")
	}

	if removed := DismissSummons(0); removed != 0 {
		t.Fatalf("invalid owner should remove nothing, got %d", removed)
	}
}
