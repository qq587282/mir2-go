package skill

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupTestMap(t *testing.T) *gamemap.GameMap {
	t.Helper()

	gm := gamemap.GetMapManager()
	if _, err := gm.LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("failed to load map: %v", err)
	}
	gameMap := gm.GetMap("0")
	if gameMap == nil {
		t.Fatal("map not loaded")
	}
	return gameMap
}

func TestCastFireballDamagesMonster(t *testing.T) {
	gameMap := setupTestMap(t)

	player := actor.NewPlayer(9001, "mage")
	player.MapName = "0"
	player.X = 300
	player.Y = 300
	player.MP = 100
	player.MaxMP = 100
	player.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_FIREBALL, Level: 1})
	gameMap.AddPlayer(player)
	defer gameMap.DelPlayer(player.ID)

	mon := actor.NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster template")
	}
	mon.MapName = "0"
	mon.X = 301
	mon.Y = 300
	actor.GetMonsterManager().AddMonster(mon)
	gameMap.AddMonster(mon)
	defer actor.GetMonsterManager().DelMonster(mon.ID)

	beforeHP := mon.HP
	beforeMP := player.MP

	if !GetMagicSystem().Cast(player, protocol.SKILL_FIREBALL, 301, 300) {
		t.Fatal("fireball cast should succeed")
	}

	if player.MP >= beforeMP {
		t.Errorf("expected MP decrease: before=%d after=%d", beforeMP, player.MP)
	}
	if mon.Alive && mon.HP >= beforeHP {
		t.Errorf("expected monster damage: before=%d after=%d", beforeHP, mon.HP)
	}
}

func TestCastHealingRestoresHP(t *testing.T) {
	setupTestMap(t)

	player := actor.NewPlayer(9002, "healer")
	player.MapName = "0"
	player.X = 320
	player.Y = 320
	player.HP = 50
	player.MaxHP = 100
	player.MP = 100
	player.MaxMP = 100
	player.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_HEALLING, Level: 1})

	if !GetMagicSystem().Cast(player, protocol.SKILL_HEALLING, player.X, player.Y) {
		t.Fatal("healing cast should succeed")
	}

	if player.HP <= 50 {
		t.Errorf("expected HP to increase, HP=%d", player.HP)
	}
}

func TestCastFailsWithoutMagic(t *testing.T) {
	setupTestMap(t)

	player := actor.NewPlayer(9003, "novice")
	player.MapName = "0"
	player.MP = 100
	player.MaxMP = 100

	if GetMagicSystem().Cast(player, protocol.SKILL_FIREBALL, 0, 0) {
		t.Error("cast should fail when player does not know the magic")
	}
}

func TestCastFailsWithoutMP(t *testing.T) {
	setupTestMap(t)

	player := actor.NewPlayer(9004, "poor")
	player.MapName = "0"
	player.MP = 0
	player.MaxMP = 100
	player.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_FIREBALL, Level: 1})

	if GetMagicSystem().Cast(player, protocol.SKILL_FIREBALL, 0, 0) {
		t.Error("cast should fail without enough MP")
	}
}

func TestCalcPowerScalesWithLevel(t *testing.T) {
	magic := &TMagic{Power: 20, MaxPower: 20}
	ms := NewMagicSystem()

	p1 := ms.CalcPower(magic, 1)
	p3 := ms.CalcPower(magic, 3)

	if p1 != 20 {
		t.Errorf("expected level 1 power 20, got %d", p1)
	}
	if p3 <= p1 {
		t.Errorf("expected level 3 power > level 1 power: %d vs %d", p3, p1)
	}
}
