package game

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestSpawnCastleDefenders(t *testing.T) {
	mm := gamemap.GetMapManager()
	if _, err := mm.LoadMap("909", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	castle := newTestCastle()
	castle.MapName = "909"
	castle.Palace = &MapPoint{MapName: "909", X: 40, Y: 40}

	defense := NewCastleDefense(castle)

	before := len(actor.GetMonsterManager().GetAllMonsters())
	spawned := defense.SpawnCastleDefenders()
	if spawned != castleGuardMax+castleArcherMax {
		t.Fatalf("expected %d defenders, got %d", castleGuardMax+castleArcherMax, spawned)
	}

	after := len(actor.GetMonsterManager().GetAllMonsters())
	if after-before != spawned {
		t.Fatalf("monster manager count mismatch: %d -> %d", before, after)
	}

	m := mm.GetMap("909")
	if m == nil {
		t.Fatal("map missing")
	}
	if len(m.GetMonsters()) < spawned {
		t.Fatalf("map should contain spawned defenders, got %d", len(m.GetMonsters()))
	}

	removed := defense.DespawnCastleDefenders()
	if removed != spawned {
		t.Fatalf("expected %d removed, got %d", spawned, removed)
	}
}

func TestSpawnCastleDefendersWithoutPalace(t *testing.T) {
	castle := newTestCastle()
	castle.Palace = nil
	defense := NewCastleDefense(castle)

	if spawned := defense.SpawnCastleDefenders(); spawned != 0 {
		t.Fatalf("expected no spawn without palace, got %d", spawned)
	}
}
