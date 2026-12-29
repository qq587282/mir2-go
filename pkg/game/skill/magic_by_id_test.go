package skill

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupMagicTest(t *testing.T, mapName string) *gamemap.GameMap {
	t.Helper()

	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	return m
}

func newCaster(id int32, mapName string, x, y int) *actor.Player {
	p := actor.NewPlayer(id, "caster")
	p.MapName = mapName
	p.X, p.Y = x, y
	p.HP, p.MaxHP = 500, 500
	p.MP, p.MaxMP = 500, 500
	return p
}

func TestMagicShieldAppliesBubbleStatus(t *testing.T) {
	setupMagicTest(t, "910")

	caster := newCaster(9101, "910", 10, 10)
	ms := GetMagicSystem()

	ctx := &CastContext{
		Caster:  caster,
		Magic:   &TMagic{MagicID: protocol.SKILL_SOULSHIELD},
		MagicLv: 2,
		Power:   10,
	}

	ms.ApplyEffect(ctx)

	if !caster.HasStatus(actor.StatusBubbleDefenceUp) {
		t.Fatal("magic shield should apply bubble defence status")
	}
	if caster.StatusValue(actor.StatusBubbleDefenceUp) != 50 {
		t.Fatalf("unexpected shield value: %d", caster.StatusValue(actor.StatusBubbleDefenceUp))
	}
}

func TestHideAppliesTransparent(t *testing.T) {
	setupMagicTest(t, "911")

	caster := newCaster(9111, "911", 10, 10)
	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_CLOAK}, MagicLv: 1}

	GetMagicSystem().ApplyEffect(ctx)

	if !caster.IsTransparent() {
		t.Fatal("cloak should make the caster transparent")
	}
}

func TestGroupHealHealsNearbyPlayers(t *testing.T) {
	m := setupMagicTest(t, "912")

	caster := newCaster(9121, "912", 10, 10)
	ally := actor.NewPlayer(9122, "ally")
	ally.MapName = "912"
	ally.X, ally.Y = 11, 10
	ally.HP, ally.MaxHP = 100, 500

	far := actor.NewPlayer(9123, "far")
	far.MapName = "912"
	far.X, far.Y = 50, 50
	far.HP, far.MaxHP = 100, 500

	m.AddPlayer(ally)
	m.AddPlayer(far)
	t.Cleanup(func() {
		m.DelPlayer(ally.ID)
		m.DelPlayer(far.ID)
	})

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_BIGHEALLING}, Power: 80}
	GetMagicSystem().ApplyEffect(ctx)

	if ally.HP != 180 {
		t.Fatalf("ally should be healed, got %d", ally.HP)
	}
	if far.HP != 100 {
		t.Fatalf("far player should not be healed, got %d", far.HP)
	}
}

func TestRepulsionPushesTarget(t *testing.T) {
	m := setupMagicTest(t, "913")

	caster := newCaster(9131, "913", 10, 10)
	target := actor.NewPlayer(9132, "target")
	target.MapName = "913"
	target.X, target.Y = 11, 10
	target.HP, target.MaxHP = 500, 500

	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_REPULSION}, Power: 20}
	GetMagicSystem().ApplyEffect(ctx)

	if target.X <= 11 {
		t.Fatalf("target should be pushed away, got x=%d", target.X)
	}
}

func TestLionRoarStunsPlayers(t *testing.T) {
	m := setupMagicTest(t, "914")

	caster := newCaster(9141, "914", 10, 10)
	target := actor.NewPlayer(9142, "target")
	target.MapName = "914"
	target.X, target.Y = 11, 10
	target.HP, target.MaxHP = 500, 500

	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_LIONROAR}, Power: 20}
	GetMagicSystem().ApplyEffect(ctx)

	if !target.HasStatus(actor.StatusStone) {
		t.Fatal("lion roar should stun nearby players")
	}
}

func TestRageBuff(t *testing.T) {
	setupMagicTest(t, "915")

	caster := newCaster(9151, "915", 10, 10)
	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_RAGE}, MagicLv: 1}

	GetMagicSystem().ApplyEffect(ctx)

	if !caster.HasStatus(actor.StatusRageDamageUp) {
		t.Fatal("rage should apply damage bonus status")
	}
}

func TestUnknownMagicNotHandledByID(t *testing.T) {
	setupMagicTest(t, "916")

	caster := newCaster(9161, "916", 10, 10)
	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_FENCING}, Power: 10}

	if GetMagicSystem().ApplyMagicByID(ctx) {
		t.Fatal("fencing is a melee skill and should not be handled here")
	}
}

func TestSummonSpawnsMonster(t *testing.T) {
	m := setupMagicTest(t, "917")

	caster := newCaster(9171, "917", 10, 10)
	ctx := &CastContext{Caster: caster, Magic: &TMagic{MagicID: protocol.SKILL_SINSU}, Power: 10}

	before := len(m.GetMonsters())
	GetMagicSystem().ApplyEffect(ctx)

	if len(m.GetMonsters()) <= before {
		t.Fatal("summon should add a monster to the map")
	}
}

func TestPushAway(t *testing.T) {
	m := setupMagicTest(t, "918")

	source := newCaster(9181, "918", 10, 10)
	target := actor.NewPlayer(9182, "target")
	target.MapName = "918"
	target.X, target.Y = 11, 10

	pushAway(m, source, target, 2)
	if target.X != 13 {
		t.Fatalf("expected target pushed to x=13, got %d", target.X)
	}
}
