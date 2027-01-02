package actor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestMonsterTemplateRaceImgDrivesFeature(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Monster.txt")
	content := "Name,Race,RaceImg,Appr,Lvl,HP,WalkSpd,WalkStep,WalkWait,AttackSpd\n" +
		"TestDisplayMonster,81,19,214,50,2400,800,1,0,1800\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	db := DefaultMonsterTemplateDB
	prev := db.Templates
	t.Cleanup(func() {
		db.Mutex.Lock()
		db.Templates = prev
		db.Mutex.Unlock()
	})

	if err := db.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	mon := NewMonsterFromTemplate("TestDisplayMonster")
	if mon == nil {
		t.Fatal("monster missing")
	}
	if mon.RaceServer != 81 || mon.RaceImg != 19 || mon.Appr != 214 {
		t.Fatalf("unexpected monster race fields: %+v", mon)
	}
	feature := mon.GetFeature()
	if byte(feature) != 19 {
		t.Fatalf("feature raceimg = %d, want 19", byte(feature))
	}
	if uint16(uint32(feature)>>16) != 214 {
		t.Fatalf("feature appr = %d, want 214", uint16(uint32(feature)>>16))
	}
}

func TestGuardRacesUseGuardAI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Monster.txt")
	content := "Name,Race,RaceImg,Appr,Lvl,HP,WalkSpd,WalkStep,WalkWait,AttackSpd\n" +
		"TestGuard,11,12,0,99,9999,500,1,0,4000\n" +
		"TestArcherGuard,112,45,71,99,5000,500,1,0,1200\n" +
		"TestNormalMonster,80,19,214,10,100,800,1,0,1800\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	db := DefaultMonsterTemplateDB
	prev := db.Templates
	t.Cleanup(func() {
		db.Mutex.Lock()
		db.Templates = prev
		db.Mutex.Unlock()
	})
	if err := db.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if mon := NewMonsterFromTemplate("TestGuard"); mon == nil || mon.AIMode != AI_MODE_GUARD {
		t.Fatalf("guard template should use guard AI: %+v", mon)
	}
	if mon := NewMonsterFromTemplate("TestArcherGuard"); mon == nil || mon.AIMode != AI_MODE_GUARD {
		t.Fatalf("archer guard template should use guard AI: %+v", mon)
	}
	if mon := NewMonsterFromTemplate("TestNormalMonster"); mon == nil || mon.AIMode != AI_MODE_NORMAL {
		t.Fatalf("normal template should not use guard AI: %+v", mon)
	}
}

func TestDiagonalAdjacentMonsterAttacksWithoutStepping(t *testing.T) {
	if _, err := gamemap.GetMapManager().LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("load map: %v", err)
	}

	mon := NewMonster(10084, "diag-attacker", 12)
	mon.MapName = "0"
	mon.X = 30
	mon.Y = 40
	mon.WalkSpeed = 1
	mon.WalkTick = time.Now().Add(-time.Second)

	player := NewPlayer(10085, "diag-victim")
	player.MapName = "0"
	player.X = 31
	player.Y = 41
	player.HP = 100
	player.MaxHP = 100
	GetPlayerManager().AddPlayer(player)
	defer GetPlayerManager().DelPlayer(player.ID)

	mon.TargetID = player.ID
	mon.AIState = AI_STATE_TRACE
	mon.AIThinkTick = time.Now().Add(-time.Second)
	mon.Think()

	if mon.X != 30 || mon.Y != 40 {
		t.Fatalf("monster stepped onto diagonal target cell: %d,%d", mon.X, mon.Y)
	}
}

func TestMonsterTraceUsesWalkPacketAndSingleStep(t *testing.T) {
	if _, err := gamemap.GetMapManager().LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("load map: %v", err)
	}

	mon := NewMonster(10080, "walker", 12)
	mon.MapName = "0"
	mon.X = 10
	mon.Y = 10
	mon.RaceImg = 19
	mon.WalkSpeed = 100
	mon.WalkTick = time.Now().Add(-time.Second)

	target := NewMonster(10081, "target", 1)
	target.MapName = "0"
	target.X = 10
	target.Y = 5
	target.Alive = true

	var got []byte
	var gotRange int
	SendPacketToMap = func(mapName string, x, y, viewRange int, data []byte) {
		got = data
		gotRange = viewRange
	}
	defer func() { SendPacketToMap = nil }()

	mon.TraceTarget(target)

	if mon.X != 10 || mon.Y != 9 {
		t.Fatalf("unexpected monster position %d,%d", mon.X, mon.Y)
	}
	if len(got) == 0 {
		t.Fatal("no movement packet sent")
	}
	msg := protocol.UnpackDefaultMessage(got)
	if msg == nil || msg.Ident != protocol.SM_WALK {
		t.Fatalf("expected SM_WALK, got %+v", msg)
	}
	if msg.Param != 10 || msg.Tag != 9 || msg.Series != 0 {
		t.Fatalf("unexpected walk packet fields: %+v", msg)
	}
	if gotRange != defaultViewRange {
		t.Fatalf("broadcast range = %d, want %d", gotRange, defaultViewRange)
	}
}

func TestMonsterAttackSendsOwnCoordinates(t *testing.T) {
	if _, err := gamemap.GetMapManager().LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("load map: %v", err)
	}

	mon := NewMonster(10082, "attacker", 12)
	mon.MapName = "0"
	mon.X = 30
	mon.Y = 40
	mon.Direction = 2

	player := NewPlayer(10083, "victim")
	player.MapName = "0"
	player.X = 31
	player.Y = 40
	player.HP = 1000
	player.MaxHP = 1000
	GetPlayerManager().AddPlayer(player)
	defer GetPlayerManager().DelPlayer(player.ID)

	var captured [][]byte
	SendPacketToMap = func(mapName string, x, y, viewRange int, data []byte) {
		captured = append(captured, data)
	}
	defer func() { SendPacketToMap = nil }()

	mon.Attack(player)

	foundHit := false
	for _, data := range captured {
		msg := protocol.UnpackDefaultMessage(data)
		if msg == nil || msg.Ident != protocol.SM_HIT {
			continue
		}
		foundHit = true
		if msg.Param != 30 || msg.Tag != 40 {
			t.Fatalf("SM_HIT coords = %d,%d, want 30,40", msg.Param, msg.Tag)
		}
		if msg.Series != 2 {
			t.Fatalf("SM_HIT series = %d, want 2", msg.Series)
		}
	}
	if !foundHit {
		t.Fatal("SM_HIT not broadcast")
	}
}
