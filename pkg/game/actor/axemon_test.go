package actor

import (
	"testing"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func newRangedMonster(t *testing.T, x, y int) *TMonster {
	t.Helper()

	return &TMonster{
		BaseObject: &BaseObject{
			ID:         9500,
			Name:       "axe",
			MapName:    "902",
			X:          x,
			Y:          y,
			Alive:      true,
			RaceServer: byte(RACE_MONSTER),
		},
		RangedAttack: true,
		AttackRange:  1,
		ViewRange:    12,
		WalkSpeed:    300,
		DC:           5,
		MaxDC:        5,
	}
}

func TestRangedMonsterUsesFlyAxe(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("902", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	target := NewPlayer(9501, "target")
	target.MapName = "902"
	target.X, target.Y = 100, 100
	target.HP = 500
	target.MaxHP = 500
	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	mon := newRangedMonster(t, 100, 105)
	mon.TargetID = target.ID

	before := target.HP
	mon.flyAxeAttack(target)

	if target.HP >= before {
		t.Fatalf("expected damage, hp %d -> %d", before, target.HP)
	}
	if mon.AttackCount != 1 {
		t.Fatalf("expected attack count 1, got %d", mon.AttackCount)
	}
}

func TestRangedAttackCountLimit(t *testing.T) {
	mon := newRangedMonster(t, 0, 0)
	mon.AttackMax = 2

	target := NewPlayer(9502, "dummy")
	target.Alive = true
	target.HP = 10000
	target.MaxHP = 10000

	mon.flyAxeAttack(target)
	mon.flyAxeAttack(target)
	if mon.AttackCount != 2 {
		t.Fatalf("expected 2 attacks, got %d", mon.AttackCount)
	}

	before := target.HP
	for i := 0; i < 10; i++ {
		mon.flyAxeAttack(target)
		if mon.AttackCount > mon.AttackMax {
			t.Fatalf("attack count should not exceed max: %d", mon.AttackCount)
		}
	}
	if target.HP > before {
		t.Fatal("target HP should never increase")
	}
}

func TestMeleeMonsterIgnoresRangedLogic(t *testing.T) {
	mon := &TMonster{
		BaseObject: &BaseObject{
			ID:         9503,
			Name:       "melee",
			MapName:    "902",
			X:          0,
			Y:          0,
			Alive:      true,
			RaceServer: byte(RACE_MONSTER),
		},
		ViewRange: 5,
	}
	if mon.RangedAttack {
		t.Fatal("monster should be melee by default")
	}
	if got := mon.rangedRange(); got != defaultRangedRange {
		t.Fatalf("unexpected ranged range: %d", got)
	}
}
