package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestSummonFollowsMaster(t *testing.T) {
	m, err := gamemap.GetMapManager().LoadMap("939", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	master := NewPlayer(9601, "master")
	master.MapName = "939"
	master.X, master.Y = 50, 50
	master.Alive = true

	summon := NewMonster(9602, "summon", 1)
	summon.MapName = "939"
	summon.X, summon.Y = 45, 45
	summon.MakeSummon(master, time.Hour)
	summon.WalkSpeed = 100

	m.AddMonster(summon)
	m.AddPlayer(master)
	t.Cleanup(func() {
		m.DelMonster(summon.ID)
		m.DelPlayer(master.ID)
	})

	before := Distance(summon.X, summon.Y, master.X, master.Y)
	summon.followMaster()

	if !summon.followMaster() {
		t.Fatal("summon far from master should keep following")
	}
	if after := Distance(summon.X, summon.Y, master.X, master.Y); after > before {
		t.Fatalf("summon should get closer: %d -> %d", before, after)
	}
}

func TestSummonTeleportsWhenTooFar(t *testing.T) {
	m, err := gamemap.GetMapManager().LoadMap("940", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	master := NewPlayer(9603, "master")
	master.MapName = "940"
	master.X, master.Y = 100, 100
	master.Alive = true

	summon := NewMonster(9604, "summon", 1)
	summon.MapName = "940"
	summon.X, summon.Y = 0, 0
	summon.MakeSummon(master, time.Hour)

	m.AddMonster(summon)
	m.AddPlayer(master)
	t.Cleanup(func() {
		m.DelMonster(summon.ID)
		m.DelPlayer(master.ID)
	})

	if !summon.followMaster() {
		t.Fatal("far summon should return true")
	}
	if summon.X != master.X || summon.Y != master.Y {
		t.Fatalf("summon should teleport near master, got %d,%d", summon.X, summon.Y)
	}
}

func TestSummonDoesNotFollowDeadMaster(t *testing.T) {
	master := NewPlayer(9605, "dead")
	master.Alive = false

	summon := NewMonster(9606, "summon", 1)
	summon.MakeSummon(master, time.Hour)

	if summon.followMaster() {
		t.Fatal("summon should not follow a dead master")
	}
}

func TestFollowMasterWithoutMaster(t *testing.T) {
	summon := NewMonster(9607, "plain", 1)
	if summon.followMaster() {
		t.Fatal("monster without master should not follow")
	}
}
