package actor

import (
	"testing"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestGuardOnlyTargetsPkPlayers(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("900", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	criminal := NewPlayer(9101, "criminal")
	criminal.MapName = "900"
	criminal.X, criminal.Y = 50, 50
	criminal.PKPoint = 100

	innocent := NewPlayer(9102, "innocent")
	innocent.MapName = "900"
	innocent.X, innocent.Y = 51, 50

	m.AddPlayer(criminal)
	m.AddPlayer(innocent)
	t.Cleanup(func() {
		m.DelPlayer(criminal.ID)
		m.DelPlayer(innocent.ID)
	})

	guard := &TMonster{
		BaseObject: &BaseObject{
			ID:         9103,
			Name:       "guard",
			MapName:    "900",
			X:          50,
			Y:          52,
			Alive:      true,
			RaceServer: byte(RACE_NPC),
		},
		AIMode:      AI_MODE_GUARD,
		ViewRange:   10,
		AttackRange: 1,
	}

	target := guard.SearchTarget()
	if target == nil {
		t.Fatal("guard should find a PK player")
	}
	if target.GetID() != criminal.ID {
		t.Fatalf("guard targeted %d, expected criminal %d", target.GetID(), criminal.ID)
	}
}

func TestNormalMonsterTargetsAnyone(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("901", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	innocent := NewPlayer(9201, "innocent")
	innocent.MapName = "901"
	innocent.X, innocent.Y = 60, 60

	m.AddPlayer(innocent)
	t.Cleanup(func() { m.DelPlayer(innocent.ID) })

	mon := &TMonster{
		BaseObject: &BaseObject{
			ID:         9202,
			Name:       "monster",
			MapName:    "901",
			X:          60,
			Y:          61,
			Alive:      true,
			RaceServer: byte(RACE_MONSTER),
		},
		AIMode:    AI_MODE_NORMAL,
		ViewRange: 10,
	}

	target := mon.SearchTarget()
	if target == nil || target.GetID() != innocent.ID {
		t.Fatalf("normal monster should target any player, got %+v", target)
	}
}
