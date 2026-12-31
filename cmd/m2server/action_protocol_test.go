package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func makeActionRecog(x, y uint16) int32 {
	return int32(uint32(x) | uint32(y)<<16)
}

func TestMovementProtocolUsesRecogXYAndTagDir(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })
	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(89801, "walker")
	player.MapName = "0"
	player.X, player.Y = 10, 10
	player.Direction = 0
	MapMgr.GetMap("0").AddPlayer(player)
	t.Cleanup(func() { MapMgr.GetMap("0").DelPlayer(player.ID) })
	prevSessions := Sessions
	Sessions = map[int32]*SessionData{sess.SessionID: {Player: player, Session: sess}}
	t.Cleanup(func() { Sessions = prevSessions })

	// 官方客户端 SendActMsg：Recog=MakeLong(X,Y)，Tag=dir
	handleMessage(sess, protocol.CM_WALK, 0, 2, 0, makeActionRecog(11, 10), nil)

	if player.X != 11 || player.Y != 10 {
		t.Fatalf("expected move to (11,10), got (%d,%d)", player.X, player.Y)
	}
	if player.Direction != 2 {
		t.Fatalf("expected direction 2, got %d", player.Direction)
	}

	found := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_WALK {
			if msg.Param != 11 || msg.Tag != 10 || msg.Series != 2 {
				t.Fatalf("unexpected SM_WALK header: %+v", msg)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("SM_WALK broadcast not found")
	}

	// 转身：只改方向
	handleMessage(sess, protocol.CM_TURN, 0, 4, 0, makeActionRecog(11, 10), nil)
	if player.Direction != 4 {
		t.Fatalf("expected direction 4, got %d", player.Direction)
	}
}

func TestActionPacketTaggedDirection(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })
	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89802, "hitter")
	player.MapName = "0"
	player.X, player.Y = 10, 10
	MapMgr.GetMap("0").AddPlayer(player)
	t.Cleanup(func() { MapMgr.GetMap("0").DelPlayer(player.ID) })
	prevSessions := Sessions
	Sessions = map[int32]*SessionData{sess.SessionID: {Player: player, Session: sess}}
	t.Cleanup(func() { Sessions = prevSessions })

	handleMessage(sess, protocol.CM_HIT, 0, 4, 0, makeActionRecog(10, 10), nil)
	if player.Direction != 4 {
		t.Fatalf("expected attack to update direction to 4, got %d", player.Direction)
	}
}
