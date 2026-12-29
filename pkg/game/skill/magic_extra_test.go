package skill

import (
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupExtraTest(t *testing.T, mapName string) *gamemap.GameMap {
	t.Helper()
	m, err := gamemap.GetMapManager().LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	return m
}

func TestVampHealsCaster(t *testing.T) {
	m := setupExtraTest(t, "932")

	caster := actor.NewPlayer(9501, "vamp")
	caster.MapName = "932"
	caster.HP, caster.MaxHP = 100, 500

	target := actor.NewMonster(9502, "target", 1)
	target.MapName = "932"
	target.HP, target.MaxHP = 500, 500
	target.Alive = true
	m.AddMonster(target)
	t.Cleanup(func() { m.DelMonster(target.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_VAMP}, Target: target, Power: 100}
	if !GetMagicSystem().ApplyMagicByID(ctx) {
		t.Fatal("vamp should be handled")
	}

	if caster.HP <= 100 {
		t.Fatalf("vamp should heal caster, hp=%d", caster.HP)
	}
	if target.HP >= 500 {
		t.Fatal("vamp should damage target")
	}
}

func TestCurseAppliesStatuses(t *testing.T) {
	setupExtraTest(t, "933")

	caster := actor.NewPlayer(9504, "curser")
	target := actor.NewPlayer(9503, "cursed")
	target.Alive = true
	target.HP, target.MaxHP = 500, 500

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_CURSE}, Target: target, Power: 20}
	GetMagicSystem().ApplyEffect(ctx)

	if !target.HasStatus(actor.StatusChaos) || !target.HasStatus(actor.StatusBlind) {
		t.Fatal("curse should apply chaos and blind statuses")
	}
	if target.HP >= 500 {
		t.Fatal("curse should also deal damage")
	}
}

func TestReincarnationRevives(t *testing.T) {
	setupExtraTest(t, "934")

	target := actor.NewPlayer(9505, "dead")
	target.Alive = false
	target.HP = 0
	target.MaxHP = 400

	ctx := &CastContext{
		Caster:  actor.NewPlayer(9506, "priest"),
		Magic:   &TMagic{MagicID: protocol.SKILL_REINCARNATION},
		Target:  target,
		MagicLv: 1,
	}

	GetMagicSystem().ApplyEffect(ctx)

	if !target.Alive {
		t.Fatal("reincarnation should revive the target")
	}
	if target.HP != 200 {
		t.Fatalf("expected half HP (200), got %d", target.HP)
	}
}

func TestSpaceLockPreventsMovement(t *testing.T) {
	m := setupExtraTest(t, "935")

	caster := actor.NewPlayer(9507, "locker")
	caster.MapName = "935"
	caster.X, caster.Y = 10, 10

	target := actor.NewPlayer(9508, "locked")
	target.MapName = "935"
	target.X, target.Y = 11, 10
	target.Alive = true

	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_SPACELOCK}, Power: 10}
	GetMagicSystem().ApplyEffect(ctx)

	if target.CanMove() {
		t.Fatal("space lock should prevent movement")
	}
}

func TestRecallMobMovesSummons(t *testing.T) {
	m := setupExtraTest(t, "936")

	caster := actor.NewPlayer(9509, "master")
	caster.MapName = "936"
	caster.X, caster.Y = 20, 20

	summon := actor.NewMonster(9510, "summon", 1)
	summon.MapName = "936"
	summon.X, summon.Y = 5, 5
	summon.MakeSummon(caster, time.Hour)
	m.AddMonster(summon)
	t.Cleanup(func() { m.DelMonster(summon.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_RECALLMOB}, Power: 10}
	GetMagicSystem().ApplyEffect(ctx)

	if summon.X != 20 || summon.Y != 20 {
		t.Fatalf("summon should be recalled, got %d,%d", summon.X, summon.Y)
	}
}

func TestMirrorAndPurification(t *testing.T) {
	setupExtraTest(t, "937")

	caster := actor.NewPlayer(9511, "mirror")
	caster.MakeStatus(actor.StatusPoisonDecHealth, 1, 10)

	GetMagicSystem().ApplyEffect(&CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_MIRRORING}, Power: 10})
	if !caster.HasStatus(actor.StatusProtectionField) {
		t.Fatal("mirroring should apply protection field")
	}

	GetMagicSystem().ApplyEffect(&CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_PURIFICATION}, Power: 10})
	if caster.HasStatus(actor.StatusPoisonDecHealth) {
		t.Fatal("purification should clear statuses")
	}
}

func TestIceThrustSlows(t *testing.T) {
	m := setupExtraTest(t, "938")

	caster := actor.NewPlayer(9512, "icer")
	target := actor.NewPlayer(9513, "target")
	target.MapName = "938"
	target.Alive = true
	target.HP, target.MaxHP = 500, 500
	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_ICETHRUST}, Target: target, Power: 50}
	GetMagicSystem().ApplyEffect(ctx)

	if !target.HasStatus(actor.StatusSlowdown) {
		t.Fatal("ice thrust should slow the target")
	}
}
