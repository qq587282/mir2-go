package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestProcessLineNotices(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevList := lineNoticeList
	prevPlayers := PlayerMgr
	prevSessions := Sessions
	lineNoticeList = []string{"R红色公告", "B蓝色公告"}
	PlayerMgr = actor.NewPlayerManager()
	t.Cleanup(func() {
		lineNoticeList = prevList
		PlayerMgr = prevPlayers
		Sessions = prevSessions
	})

	sess, ch := newTestSession()
	player := actor.NewPlayer(88001, "notice_player")
	player.Alive = true
	PlayerMgr.AddPlayer(player)
	Sessions = map[int32]*SessionData{player.ID: {Player: player, Session: sess}}

	processLineNotices()

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SYSMESSAGE {
		t.Fatalf("unexpected message: %+v", msg)
	}
	body, err := protocol.DecodeBuffer(string(pkts[0][6+protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if string(body) != "红色公告" {
		t.Fatalf("unexpected notice text: %q", string(body))
	}
	if player.LineNoticeIdx != 1 {
		t.Fatalf("index should advance, got %d", player.LineNoticeIdx)
	}
}
