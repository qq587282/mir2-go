package main

import (
	"strings"
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestRespawnDeadPlayerSendsMapNameBody(t *testing.T) {
	_, _, ch, player := setupViewTest(t)
	player.HP = 0

	respawnDeadPlayers()

	if !player.Alive || player.HP <= 0 {
		t.Fatalf("player should be alive after respawn: alive=%v hp=%d", player.Alive, player.HP)
	}
	if player.MapName != "0" || player.X != 289 || player.Y != 618 {
		t.Fatalf("unexpected respawn position: %s %d,%d", player.MapName, player.X, player.Y)
	}

	found := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg == nil || msg.Ident != protocol.SM_NEWMAP || msg.Recog != player.ID {
			continue
		}
		found = true
		if msg.Param != 289 || msg.Tag != 618 {
			t.Fatalf("unexpected respawn coords in SM_NEWMAP: %d,%d", msg.Param, msg.Tag)
		}
		if len(pkt) <= 6+protocol.SizeDefaultMessage {
			t.Fatal("SM_NEWMAP respawn packet missing map name body")
		}
		raw, err := protocol.DecodeBuffer(string(pkt[6+protocol.SizeDefaultMessage:]))
		if err != nil {
			t.Fatalf("decode map name: %v", err)
		}
		if got := strings.TrimRight(string(raw), "\x00"); got != "0" {
			t.Fatalf("respawn map name = %q, want 0", got)
		}
	}
	if !found {
		t.Fatal("SM_NEWMAP not sent on respawn")
	}
}
