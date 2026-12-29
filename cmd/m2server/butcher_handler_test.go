package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestHandleButch(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	ensureButcherItems()

	m, err := gamemap.GetMapManager().LoadMap("949", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := actor.NewPlayer(9961, "butcher")
	player.MapName = "949"
	player.X, player.Y = 10, 10
	player.Alive = true

	corpse := actor.NewMonster(9962, "corpse", 1)
	corpse.MapName = "949"
	corpse.X, corpse.Y = 11, 10
	corpse.Alive = false
	corpse.BodyLeathery = 50
	corpse.MeatQuality = 500

	m.AddMonster(corpse)
	m.AddPlayer(player)
	actor.GetMonsterManager().AddMonster(corpse)
	t.Cleanup(func() {
		m.DelMonster(corpse.ID)
		m.DelPlayer(player.ID)
		actor.GetMonsterManager().DelMonster(corpse.ID)
	})

	sess, ch := newTestSession()
	handleButch(sess, &SessionData{Player: player}, uint16(corpse.ID), 0, 0)

	if len(player.BagItems) == 0 {
		t.Fatal("butcher should add items to bag")
	}

	pkts := receivePackets(ch)
	if len(pkts) == 0 {
		t.Fatal("butcher should send a response")
	}
}

func TestHandleButchInvalidTarget(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(9963, "butcher")
	player.MapName = "0"
	player.X, player.Y = 10, 10

	sess, ch := newTestSession()
	handleButch(sess, &SessionData{Player: player}, 12345, 0, 0)

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_BUTCH {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestEnsureButcherItems(t *testing.T) {
	ensureButcherItems()
	ensureButcherItems()

	if item.FindItem("兽皮") == nil {
		t.Fatal("leather item should exist")
	}
	if item.FindItem("生肉") == nil {
		t.Fatal("meat item should exist")
	}
}
