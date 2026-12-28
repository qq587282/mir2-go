package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func setupHeroMap(t *testing.T) *gamemap.GameMap {
	t.Helper()

	gm := gamemap.GetMapManager()
	if _, err := gm.LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("load map failed: %v", err)
	}
	gameMap := gm.GetMap("0")
	if gameMap == nil {
		t.Fatal("map not loaded")
	}
	return gameMap
}

func TestHeroFollowsOwner(t *testing.T) {
	setupHeroMap(t)

	owner := NewPlayer(6001, "owner")
	owner.MapName = "0"
	owner.X = 300
	owner.Y = 300

	hero := NewHero(owner, "hero", JobWarr, GenderMan)
	hero.ID = 6002
	hero.MapName = "0"
	hero.X = 295
	hero.Y = 295
	hero.WalkSpeed = 1
	hero.WalkTick = time.Now().Add(-time.Second)

	before := Distance(hero.X, hero.Y, owner.X, owner.Y)

	for i := 0; i < 5; i++ {
		hero.WalkTick = time.Now().Add(-time.Second)
		hero.ProcessAI()
	}

	after := Distance(hero.X, hero.Y, owner.X, owner.Y)
	if after >= before {
		t.Errorf("expected hero to move closer: before=%d after=%d", before, after)
	}
}

func TestHeroAttacksMonster(t *testing.T) {
	gameMap := setupHeroMap(t)

	owner := NewPlayer(6003, "owner2")
	owner.MapName = "0"
	owner.X = 300
	owner.Y = 300

	hero := NewHero(owner, "hero2", JobWarr, GenderMan)
	hero.ID = 6004
	hero.MapName = "0"
	hero.X = 300
	hero.Y = 300
	hero.HitSpeed = 1

	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster template")
	}
	mon.MapName = "0"
	mon.X = 301
	mon.Y = 300
	GetMonsterManager().AddMonster(mon)
	gameMap.AddMonster(mon)
	defer GetMonsterManager().DelMonster(mon.ID)

	beforeHP := mon.HP

	for i := 0; i < 6; i++ {
		hero.SearchTick = time.Now().Add(-time.Second)
		hero.AttackTick = time.Now().Add(-time.Second)
		hero.ProcessAI()
	}

	if mon.Alive && mon.HP >= beforeHP {
		t.Errorf("expected hero to damage monster: before=%d after=%d", beforeHP, mon.HP)
	}
}

func TestHeroTeleportsWhenTooFar(t *testing.T) {
	setupHeroMap(t)

	owner := NewPlayer(6005, "owner3")
	owner.MapName = "0"
	owner.X = 400
	owner.Y = 400

	hero := NewHero(owner, "hero3", JobWarr, GenderMan)
	hero.ID = 6006
	hero.MapName = "0"
	hero.X = 100
	hero.Y = 100

	hero.ProcessAI()

	if hero.X != owner.X || hero.Y != owner.Y {
		t.Errorf("expected hero teleported to owner: hero=(%d,%d) owner=(%d,%d)", hero.X, hero.Y, owner.X, owner.Y)
	}
}
