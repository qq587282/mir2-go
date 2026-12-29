package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupMeleeTest(t *testing.T, mapName string) *gamemap.GameMap {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}
	if PlayerMgr == nil {
		PlayerMgr = actor.NewPlayerManager()
	}

	m, err := gamemap.GetMapManager().LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	return m
}

func newMeleePlayer(id int32, mapName string, x, y int) *actor.Player {
	p := actor.NewPlayer(id, "warrior")
	p.MapName = mapName
	p.X, p.Y = x, y
	p.HP, p.MaxHP = 500, 500
	p.MP, p.MaxMP = 200, 200
	p.Level = 10
	p.AddAbility.DC = 20
	return p
}

func TestMeleeSkillMPCost(t *testing.T) {
	setupMeleeTest(t, "920")

	player := newMeleePlayer(9201, "920", 10, 10)
	player.MagicList = append(player.MagicList, &protocol.THumMagic{MagIdx: protocol.SKILL_SLAYING, Level: 1})

	before := player.MP
	if _, ok := castMeleeSkill(player, protocol.CM_LONGHIT); !ok {
		t.Fatal("thrusting skill should be castable with magic")
	}
	if player.MP != before-25 {
		t.Fatalf("expected 25 MP cost, got %d", player.MP)
	}
}

func TestMeleeSkillRequiresMagic(t *testing.T) {
	setupMeleeTest(t, "921")

	player := newMeleePlayer(9211, "921", 10, 10)

	if _, ok := castMeleeSkill(player, protocol.CM_LONGHIT); ok {
		t.Fatal("thrusting should require the magic")
	}
}

func TestMeleeSkillInsufficientMP(t *testing.T) {
	setupMeleeTest(t, "922")

	player := newMeleePlayer(9221, "922", 10, 10)
	player.MagicList = append(player.MagicList, &protocol.THumMagic{MagIdx: protocol.SKILL_FIRESWORD, Level: 1})
	player.MP = 10

	if _, ok := castMeleeSkill(player, protocol.CM_FIREHIT); ok {
		t.Fatal("fire sword should fail without enough MP")
	}
}

func TestMeleeDamageMultiplier(t *testing.T) {
	setupMeleeTest(t, "923")

	player := newMeleePlayer(9231, "923", 10, 10)

	base := meleeDamage(player, meleeSkill{PowerMul: 1})
	fire := meleeDamage(player, meleeSkills[protocol.CM_FIREHIT])

	if fire <= base {
		t.Fatalf("fire sword should deal more damage: base=%d fire=%d", base, fire)
	}
}

func TestWideHitHitsAdjacent(t *testing.T) {
	m := setupMeleeTest(t, "924")

	player := newMeleePlayer(9241, "924", 10, 10)
	player.MagicList = append(player.MagicList, &protocol.THumMagic{MagIdx: protocol.SKILL_CROSSHALFMOON, Level: 1})
	target := actor.NewMonster(9242, "target", 1)
	target.MapName = "924"
	target.X, target.Y = 11, 10
	target.HP, target.MaxHP = 500, 500
	target.Alive = true

	m.AddMonster(target)
	t.Cleanup(func() { m.DelMonster(target.ID) })

	if _, ok := castMeleeSkill(player, protocol.CM_WIDEHIT); !ok {
		t.Fatal("wide hit should be castable")
	}

	before := target.HP
	attackAdjacent(player, meleeDamage(player, meleeSkills[protocol.CM_WIDEHIT]))

	if target.HP >= before {
		t.Fatalf("wide hit should damage adjacent monster, hp %d -> %d", before, target.HP)
	}
}

func TestLongHitHitsLine(t *testing.T) {
	m := setupMeleeTest(t, "925")

	player := newMeleePlayer(9251, "925", 10, 10)
	player.MagicList = append(player.MagicList, &protocol.THumMagic{MagIdx: protocol.SKILL_SLAYING, Level: 1})

	first := actor.NewMonster(9252, "first", 1)
	first.MapName = "925"
	first.X, first.Y = 11, 10
	first.HP, first.MaxHP = 500, 500
	first.Alive = true

	second := actor.NewMonster(9253, "second", 1)
	second.MapName = "925"
	second.X, second.Y = 12, 10
	second.HP, second.MaxHP = 500, 500
	second.Alive = true

	m.AddMonster(first)
	m.AddMonster(second)
	t.Cleanup(func() {
		m.DelMonster(first.ID)
		m.DelMonster(second.ID)
	})

	attackMeleeSkill(player, protocol.CM_LONGHIT, uint16(first.ID))

	if first.HP >= 500 {
		t.Fatal("first target should be hit")
	}
	if second.HP >= 500 {
		t.Fatal("second target in line should be hit")
	}
}

func TestMeleeSkillUnknown(t *testing.T) {
	setupMeleeTest(t, "926")

	player := newMeleePlayer(9261, "926", 10, 10)
	if _, ok := castMeleeSkill(player, protocol.CM_HIT); ok {
		t.Fatal("plain hit should not be a melee skill")
	}
}

func TestMeleeSkillTable(t *testing.T) {
	for ident, skill := range meleeSkills {
		if skill.PowerMul <= 0 {
			t.Fatalf("skill %d should have a positive multiplier", ident)
		}
		if skill.MPCost < 0 {
			t.Fatalf("skill %d has negative MP cost", ident)
		}
	}
}

func TestDistanceChebyshev(t *testing.T) {
	if got := distanceChebyshev(0, 0, 3, 1); got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
	if got := distanceChebyshev(0, 0, 1, 4); got != 4 {
		t.Fatalf("expected 4, got %d", got)
	}
}
