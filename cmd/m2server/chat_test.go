package main

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestBuildChatPacket(t *testing.T) {
	data := buildChatPacket(protocol.SM_HEAR, 123, 0, "hello")
	if len(data) < protocol.SizeDefaultMessage {
		t.Fatalf("packet too short: %d", len(data))
	}

	msg := protocol.UnpackDefaultMessage(data)
	if msg == nil {
		t.Fatal("expected valid default message")
	}
	if msg.Ident != protocol.SM_HEAR {
		t.Errorf("expected SM_HEAR, got %d", msg.Ident)
	}
	if msg.Recog != 123 {
		t.Errorf("expected recog 123, got %d", msg.Recog)
	}
	raw, err := protocol.DecodeBuffer(string(data[protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if string(raw) != "hello" {
		t.Errorf("expected body 'hello', got %q", string(raw))
	}
}

func TestBroadcastHear(t *testing.T) {
	var captured []byte
	var capturedMap string

	actor.SendPacketToMap = func(mapName string, x, y, viewRange int, data []byte) {
		capturedMap = mapName
		captured = data
	}
	defer func() { actor.SendPacketToMap = nil }()

	player := actor.NewPlayer(42, "talker")
	player.MapName = "0"
	player.X = 10
	player.Y = 20

	broadcastHear(player, "hello world")

	if captured == nil {
		t.Fatal("expected packet to be broadcast")
	}
	if capturedMap != "0" {
		t.Errorf("expected map 0, got %s", capturedMap)
	}

	msg := protocol.UnpackDefaultMessage(captured)
	if msg.Ident != protocol.SM_HEAR {
		t.Errorf("expected SM_HEAR, got %d", msg.Ident)
	}
	if msg.Recog != player.ID {
		t.Errorf("expected recog %d, got %d", player.ID, msg.Recog)
	}
	raw, err := protocol.DecodeBuffer(string(captured[protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if string(raw) != "hello world" {
		t.Errorf("expected body 'hello world', got %q", string(raw))
	}
}
