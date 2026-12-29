package skill

import (
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupPendingTest(t *testing.T, mapName string) *gamemap.GameMap {
	t.Helper()

	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	return m
}

func TestDelayedAreaDamage(t *testing.T) {
	m := setupPendingTest(t, "930")

	caster := actor.NewPlayer(9401, "caster")
	caster.MapName = "930"
	caster.X, caster.Y = 10, 10
	m.AddPlayer(caster)
	t.Cleanup(func() { m.DelPlayer(caster.ID) })

	actor.GetPlayerManager().AddPlayer(caster)
	t.Cleanup(func() { actor.GetPlayerManager().DelPlayer(caster.ID) })

	target := actor.NewMonster(9402, "target", 1)
	target.MapName = "930"
	target.X, target.Y = 10, 10
	target.HP, target.MaxHP = 500, 500
	target.Alive = true
	m.AddMonster(target)
	t.Cleanup(func() { m.DelMonster(target.ID) })

	ms := GetMagicSystem()
	start := time.Now()
	ms.ScheduleArea(start, caster, 10, 10, 2, 100, 500*time.Millisecond, protocol.RM_MAGICFIRE)

	if ms.PendingCount() != 1 {
		t.Fatalf("expected 1 pending area, got %d", ms.PendingCount())
	}

	ms.ProcessPending(start.Add(100 * time.Millisecond))
	if target.HP != 500 {
		t.Fatalf("damage should not apply before delay, hp=%d", target.HP)
	}
	if ms.PendingCount() != 1 {
		t.Fatalf("area should still be pending, got %d", ms.PendingCount())
	}

	ms.ProcessPending(start.Add(600 * time.Millisecond))
	if target.HP >= 500 {
		t.Fatalf("damage should apply after delay, hp=%d", target.HP)
	}
	if ms.PendingCount() != 0 {
		t.Fatalf("area should be consumed, got %d", ms.PendingCount())
	}
}

func TestMeteorSchedulesArea(t *testing.T) {
	setupPendingTest(t, "931")

	caster := actor.NewPlayer(9403, "caster")
	caster.MapName = "931"
	caster.X, caster.Y = 10, 10

	ms := GetMagicSystem()
	ctx := &CastContext{
		Caster:  caster,
		Magic:   &TMagic{MagicID: protocol.SKILL_METEORSTRIKE},
		MagicLv: 1,
		TargetX: 12,
		TargetY: 12,
		Power:   50,
	}

	ms.ApplyEffect(ctx)

	if ms.PendingCount() == 0 {
		t.Fatal("meteor should schedule a delayed area")
	}

	ms.ProcessPending(time.Now().Add(2 * time.Second))
}

func TestProcessPendingEmpty(t *testing.T) {
	ms := GetMagicSystem()
	ms.ProcessPending(time.Now())

	if ms.PendingCount() != 0 {
		t.Fatal("no pending effects expected")
	}
}
