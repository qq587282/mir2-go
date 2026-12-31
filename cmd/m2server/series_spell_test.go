package main

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestHandleSendFindItemInfo(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9971, "finder")

	handleSendFindItemInfo(sess, &SessionData{Player: player}, encodeTextBody("炼狱"))

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDFINDITEMINFO_OK {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if len(pkts[0]) <= 6+protocol.SizeDefaultMessage {
		t.Fatal("response should include encoded item")
	}
}

func TestHandleSendFindItemInfoMissing(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9972, "finder")

	handleSendFindItemInfo(sess, &SessionData{Player: player}, encodeTextBody("不存在的物品"))

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDFINDITEMINFO_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestHandleStartSeriesSpell(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9973, "caster")
	player.LastMagicID = protocol.SKILL_FIREBALL

	handleStartSeriesSpell(sess, &SessionData{Player: player}, 0)

	if !player.SeriesSpell {
		t.Fatal("series spell should be enabled")
	}

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_STARTSERIESPELL_OK {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestHandleStartSeriesSpellWithoutMagic(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(9974, "novice")

	handleStartSeriesSpell(sess, &SessionData{Player: player}, 0)

	if player.SeriesSpell {
		t.Fatal("series spell should not start without a magic")
	}

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_STARTSERIESPELL_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestHandleStopSeriesSpell(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9975, "caster")
	player.SeriesSpell = true

	handleStopSeriesSpell(sess, &SessionData{Player: player})

	if player.SeriesSpell {
		t.Fatal("series spell should be disabled")
	}
}

func TestProcessSeriesSpell(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	m, err := loadTestMap("950")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := actor.NewPlayer(9976, "caster")
	player.MapName = "950"
	player.X, player.Y = 10, 10
	player.HP, player.MaxHP = 500, 500
	player.MP, player.MaxMP = 500, 500
	player.LastMagicID = protocol.SKILL_FIREBALL
	player.SeriesSpell = true
	player.SeriesNextTick = time.Now().Add(-2 * time.Second)
	player.MagicList = append(player.MagicList, &protocol.THumMagic{MagIdx: protocol.SKILL_FIREBALL, Level: 1})

	m.AddPlayer(player)
	actor.GetPlayerManager().AddPlayer(player)

	prevMgr := PlayerMgr
	PlayerMgr = actor.GetPlayerManager()
	t.Cleanup(func() {
		PlayerMgr = prevMgr
		m.DelPlayer(player.ID)
		actor.GetPlayerManager().DelPlayer(player.ID)
	})

	before := player.MP
	processSeriesSpell()

	if player.MP >= before {
		t.Fatalf("series spell should consume MP: %d -> %d", before, player.MP)
	}
}

func TestHandleHeroGroupAttack(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	m, err := loadTestMap("950")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9977, "master")
	player.MapName = "950"
	player.X, player.Y = 10, 10

	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	hero.MapName = "950"
	player.MyHero = hero

	target := actor.NewMonster(9978, "target", 1)
	target.MapName = "950"
	target.X, target.Y = 12, 10
	target.Alive = true
	m.AddMonster(target)
	actor.GetMonsterManager().AddMonster(target)
	t.Cleanup(func() {
		m.DelMonster(target.ID)
		actor.GetMonsterManager().DelMonster(target.ID)
	})

	handleHeroGroupAttack(sess, &SessionData{Player: player}, target.ID, 0, 0)

	if hero.TargetID != target.ID {
		t.Fatalf("hero target should be set, got %d", hero.TargetID)
	}
}

func TestHandleHeroMagicKeyChange(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9978, "master")
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	hero.MagicList = append(hero.MagicList, &protocol.THumMagic{MagIdx: 1, Level: 1})
	player.MyHero = hero

	handleHeroMagicKeyChange(sess, &SessionData{Player: player}, 1)

	if hero.MagicList[0].Key != 0x70 {
		t.Fatalf("magic key should be updated, got %d", hero.MagicList[0].Key)
	}
}

func TestHandleHeroMagicKeyChangeMissing(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9979, "master")
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	player.MyHero = hero

	handleHeroMagicKeyChange(sess, &SessionData{Player: player}, 99)

	if len(hero.MagicList) != 0 {
		t.Fatal("unknown magic should not be added")
	}
}

func TestCastSeriesSpellStopsWithoutMP(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(9980, "caster")
	player.MP = 0
	player.LastMagicID = protocol.SKILL_FIREBALL
	player.SeriesSpell = true

	castSeriesSpell(player)

	if player.SeriesSpell {
		t.Fatal("series spell should stop when cast fails")
	}
}
