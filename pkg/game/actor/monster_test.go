package actor

import (
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestMonsterTemplateLookup(t *testing.T) {
	tpl := GetMonsterTemplate("鸡")
	if tpl == nil {
		t.Fatal("expected template for 鸡")
	}
	if tpl.Appr == 0 {
		t.Error("expected non-zero appearance")
	}

	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster created from template")
	}
	if mon.MaxHP != tpl.HP {
		t.Errorf("expected MaxHP %d, got %d", tpl.HP, mon.MaxHP)
	}
	if mon.RaceServer != tpl.Race {
		t.Errorf("expected race %d, got %d", tpl.Race, mon.RaceServer)
	}
}

func TestGetActorByIDUnknownReturnsNil(t *testing.T) {
	if got := GetActorByID(1 << 30); got != nil {
		t.Fatalf("expected nil actor for unknown id, got %T", got)
	}
}

func TestMonsterFeature(t *testing.T) {
	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster")
	}

	feature := mon.GetFeature()
	if byte(feature) != mon.RaceServer {
		t.Errorf("expected race byte %d, got %d", mon.RaceServer, byte(feature))
	}
	if uint16(uint32(feature)>>16) != mon.Appr {
		t.Errorf("expected appr %d, got %d", mon.Appr, uint16(uint32(feature)>>16))
	}
}

func TestMonsterGenSpawns(t *testing.T) {
	gm := gamemap.GetMapManager()
	if _, err := gm.LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("failed to load map: %v", err)
	}

	// Ensure a clean manager for this test.
	mg := NewMonsterGenManager()
	mg.LoadDefaults()
	if len(mg.GetGenList()) == 0 {
		t.Fatal("expected default monster spawn points")
	}

	mg.Process()

	total := 0
	for _, gen := range mg.GetGenList() {
		total += gen.AliveCount()
	}
	if total == 0 {
		t.Fatal("expected monsters to spawn")
	}
}

func TestMonsterStruckAndDeath(t *testing.T) {
	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster")
	}
	mon.MapName = "0"
	mon.X = 300
	mon.Y = 600

	attacker := NewPlayer(999, "attacker")
	attacker.Ability.DC = 100

	before := len(item.DefaultItemManager.GetMapItems("0", 0, 0))
	mon.StruckBy(attacker, mon.HP)
	after := len(item.DefaultItemManager.GetMapItems("0", 0, 0))

	if mon.Alive {
		t.Error("expected monster to be dead")
	}
	if after < before {
		t.Errorf("item count decreased: before=%d after=%d", before, after)
	}
	if attacker.Ability.Exp == 0 {
		t.Error("expected attacker to gain exp")
	}
}

func TestMonsterAttackPlayer(t *testing.T) {
	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster")
	}
	mon.DC = 5
	mon.MaxDC = 5

	player := NewPlayer(998, "victim")
	player.MaxHP = 100
	player.HP = 100

	mon.Attack(player)

	if player.HP >= 100 {
		t.Errorf("expected player to take damage, HP=%d", player.HP)
	}
	if !mon.Alive {
		t.Error("monster should not die when attacking a player")
	}
}

func TestMonsterBroadcastPackets(t *testing.T) {
	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster")
	}

	var captured []byte
	SendPacketToMap = func(mapName string, x, y, viewRange int, data []byte) {
		captured = data
	}
	defer func() { SendPacketToMap = nil }()

	mon.MapName = "0"
	mon.X = 10
	mon.Y = 20
	mon.BroadcastAppear()

	if len(captured) < protocol.SizeDefaultMessage {
		t.Fatalf("expected appear packet, got %d bytes", len(captured))
	}

	msg := protocol.UnpackDefaultMessage(captured)
	if msg == nil {
		t.Fatal("expected valid default message")
	}
	if msg.Ident != protocol.SM_TURN {
		t.Errorf("expected SM_TURN, got %d", msg.Ident)
	}
	if msg.Recog != mon.ID {
		t.Errorf("expected recog %d, got %d", mon.ID, msg.Recog)
	}
}

func TestMonsterCastSkill(t *testing.T) {
	gameMap := setupHeroMap(t)

	mon := NewMonsterFromTemplate("火焰蜥蜴")
	if mon == nil {
		t.Fatal("expected monster template")
	}
	if len(mon.SkillList) == 0 {
		t.Fatal("expected monster to have skills")
	}

	player := NewPlayer(9101, "skilltarget")
	player.MapName = "0"
	player.X = 305
	player.Y = 300
	player.MaxHP = 100
	player.HP = 100
	GetPlayerManager().AddPlayer(player)
	defer GetPlayerManager().DelPlayer(player.ID)
	gameMap.AddPlayer(player)
	defer gameMap.DelPlayer(player.ID)

	mon.MapName = "0"
	mon.X = 300
	mon.Y = 300

	beforeHP := player.HP

	if !mon.tryCastSkill(player) {
		t.Fatal("expected monster to cast a skill")
	}
	if player.HP >= beforeHP {
		t.Errorf("expected skill damage, before=%d after=%d", beforeHP, player.HP)
	}
}

func TestMonsterCastSkillCooldown(t *testing.T) {
	gameMap := setupHeroMap(t)

	mon := NewMonsterFromTemplate("火焰蜥蜴")
	if mon == nil {
		t.Fatal("expected monster template")
	}

	player := NewPlayer(9102, "cooldowntarget")
	player.MapName = "0"
	player.X = 301
	player.Y = 300
	player.MaxHP = 1000
	player.HP = 1000
	GetPlayerManager().AddPlayer(player)
	defer GetPlayerManager().DelPlayer(player.ID)
	gameMap.AddPlayer(player)
	defer gameMap.DelPlayer(player.ID)

	mon.MapName = "0"
	mon.X = 300
	mon.Y = 300

	if !mon.tryCastSkill(player) {
		t.Fatal("expected first skill cast to succeed")
	}
	if mon.tryCastSkill(player) {
		t.Error("expected second cast to fail during cooldown")
	}
}

func TestMonsterAIAttacksNearbyPlayer(t *testing.T) {
	gm := gamemap.GetMapManager()
	if _, err := gm.LoadMap("0", "nonexistent.map"); err != nil {
		t.Fatalf("failed to load map: %v", err)
	}
	gameMap := gm.GetMap("0")
	if gameMap == nil {
		t.Fatal("map not loaded")
	}

	mon := NewMonsterFromTemplate("鸡")
	if mon == nil {
		t.Fatal("expected monster")
	}
	mon.MapName = "0"
	mon.X = 300
	mon.Y = 300
	mon.HomeX = 300
	mon.HomeY = 300

	player := NewPlayer(1, "target")
	player.MapName = "0"
	player.X = 301
	player.Y = 300
	player.MaxHP = 100
	player.HP = 100
	GetPlayerManager().AddPlayer(player)
	defer GetPlayerManager().DelPlayer(player.ID)
	gameMap.AddPlayer(player)
	defer gameMap.DelPlayer(player.ID)

	for i := 0; i < 12; i++ {
		now := time.Now()
		mon.AIThinkTick = now.Add(-time.Second)
		mon.SearchTick = now.Add(-3 * time.Second)
		mon.WalkTick = now.Add(-time.Second)
		mon.AttackTick = now.Add(-time.Second)
		mon.Think()
	}

	if player.HP >= 100 {
		t.Errorf("expected monster to attack nearby player, HP=%d", player.HP)
	}
}
