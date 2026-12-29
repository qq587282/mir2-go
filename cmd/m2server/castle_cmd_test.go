package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestHandleGameCommandRouting(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevSessions := Sessions
	prevHook := actor.SendMessageToPlayer
	Sessions = make(map[int32]*SessionData)
	actor.SendMessageToPlayer = sendSystemMessageToPlayer
	t.Cleanup(func() {
		Sessions = prevSessions
		actor.SendMessageToPlayer = prevHook
	})

	sess, ch := newTestSession()
	player := actor.NewPlayer(9801, "gm")
	player.Permission = 10

	sd := &SessionData{Player: player, Session: sess}
	Sessions[1] = sd

	handleSay(sess, sd, "@CASTLEINFO")

	found := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_SYSMESSAGE {
			found = true
		}
	}
	if !found {
		t.Fatal("expected SM_SYSMESSAGE reply for @CASTLEINFO")
	}
}

func TestHandleGameCommandIgnoresUnknown(t *testing.T) {
	player := actor.NewPlayer(9802, "gm")
	if handleGameCommand(player, "@NOTACOMMAND") {
		t.Fatal("unknown command should not be handled")
	}
	if handleGameCommand(player, "hello") {
		t.Fatal("plain chat should not be handled")
	}
}
