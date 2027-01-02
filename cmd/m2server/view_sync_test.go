package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func newViewTestSession() (*network.GateSession, chan []byte) {
	ch := make(chan []byte, 256)
	return &network.GateSession{Alive: true, SendChan: ch}, ch
}

func setupViewTest(t *testing.T) (*gamemap.GameMap, *network.GateSession, chan []byte, *actor.Player) {
	t.Helper()
	if logger == nil {
		logger = zap.NewNop()
	}

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })

	m, err := MapMgr.LoadMap("viewtest", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	sess, ch := newViewTestSession()
	player := actor.NewPlayer(0, "viewer")
	player.MapName = "viewtest"
	player.X, player.Y = 10, 10
	m.AddPlayer(player)

	prevSessions := Sessions
	Sessions = map[int32]*SessionData{sess.SessionID: {Player: player, Session: sess}}
	t.Cleanup(func() { Sessions = prevSessions })
	return m, sess, ch, player
}

func TestSyncPlayerViewSendsStationaryObjectsAndDisappear(t *testing.T) {
	m, sess, ch, player := setupViewTest(t)

	nearMon := actor.NewMonster(10050, "near-mon", 1)
	nearMon.MapName = m.MapName
	nearMon.X, nearMon.Y = 20, 10
	m.AddMonster(nearMon)

	farMon := actor.NewMonster(10051, "far-mon", 1)
	farMon.MapName = m.MapName
	farMon.X, farMon.Y = 50, 10
	m.AddMonster(farMon)

	np := npc.NewNormNpc(5001, "test-npc", m.MapName, 11, 10)
	m.AddNPC(np)

	nearDrop := &item.ItemDrop{Item: &item.TUserItem{Name: "near-drop"}, MapName: m.MapName, X: 11, Y: 10}
	nearDrop.MakeIndex = item.DefaultItemManager.AddItem(nearDrop)
	t.Cleanup(func() { item.DefaultItemManager.DelItem(nearDrop.MakeIndex) })
	farDrop := &item.ItemDrop{Item: &item.TUserItem{Name: "far-drop"}, MapName: m.MapName, X: 50, Y: 10}
	farDrop.MakeIndex = item.DefaultItemManager.AddItem(farDrop)
	t.Cleanup(func() { item.DefaultItemManager.DelItem(farDrop.MakeIndex) })

	sendMapObjects(sess, player)
	pkts := receivePackets(ch)

	seen := make(map[uint16]map[int32]bool)
	for _, pkt := range pkts {
		msg := decodeDefault(pkt)
		if msg == nil {
			continue
		}
		if seen[msg.Ident] == nil {
			seen[msg.Ident] = make(map[int32]bool)
		}
		seen[msg.Ident][msg.Recog] = true
	}

	if !seen[protocol.SM_TURN][nearMon.ID] {
		t.Fatal("near monster appear not sent on login")
	}
	if !seen[protocol.SM_TURN][np.ID] {
		t.Fatal("near NPC appear not sent on login")
	}
	if seen[protocol.SM_TURN][farMon.ID] {
		t.Fatal("far monster appear should not be sent on login")
	}
	if !seen[protocol.SM_ITEMSHOW][nearDrop.MakeIndex] {
		t.Fatal("near drop not sent on login")
	}
	if seen[protocol.SM_ITEMSHOW][farDrop.MakeIndex] {
		t.Fatal("far drop should not be sent on login")
	}

	player.X, player.Y = 40, 10
	syncPlayerView(sess, player, false)
	pkts = receivePackets(ch)
	seen = make(map[uint16]map[int32]bool)
	for _, pkt := range pkts {
		msg := decodeDefault(pkt)
		if msg == nil {
			continue
		}
		if seen[msg.Ident] == nil {
			seen[msg.Ident] = make(map[int32]bool)
		}
		seen[msg.Ident][msg.Recog] = true
	}

	if !seen[protocol.SM_DISAPPEAR][nearMon.ID] {
		t.Fatal("near monster disappear not sent after moving away")
	}
	if !seen[protocol.SM_TURN][farMon.ID] {
		t.Fatal("far monster appear not sent after moving closer")
	}
	if !seen[protocol.SM_DISAPPEAR][np.ID] {
		t.Fatal("NPC disappear not sent after moving away")
	}
	if !seen[protocol.SM_ITEMHIDE][nearDrop.MakeIndex] {
		t.Fatal("near drop hide not sent after moving away")
	}
	if !seen[protocol.SM_ITEMSHOW][farDrop.MakeIndex] {
		t.Fatal("far drop appear not sent after moving closer")
	}
}

func TestWalkSyncsViewToStationaryMonster(t *testing.T) {
	m, sess, ch, player := setupViewTest(t)

	mon := actor.NewMonster(10060, "idle-mon", 1)
	mon.MapName = m.MapName
	mon.X, mon.Y = 20, 10
	m.AddMonster(mon)

	sendMapObjects(sess, player)
	receivePackets(ch)

	handleMessage(sess, protocol.CM_WALK, 0, 2, 0, makeActionRecog(40, 10), nil)
	if player.X != 40 || player.Y != 10 {
		t.Fatalf("unexpected move to %d,%d", player.X, player.Y)
	}

	foundDisappear := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_DISAPPEAR && msg.Recog == mon.ID {
			foundDisappear = true
		}
	}
	if !foundDisappear {
		t.Fatal("walking away from stationary monster should hide it")
	}
	if _, ok := player.VisibleActors[mon.ID]; ok {
		t.Fatal("monster should no longer be tracked as visible")
	}
}

func TestSpaceMovePlayerSendsChangeMapAndObjects(t *testing.T) {
	m, sess, ch, player := setupViewTest(t)
	_ = m

	dest, err := MapMgr.LoadMap("viewdest", "")
	if err != nil {
		t.Fatalf("load dest map: %v", err)
	}
	mon := actor.NewMonster(10070, "dest-mon", 1)
	mon.MapName = dest.MapName
	mon.X, mon.Y = 16, 15
	dest.AddMonster(mon)

	if !spaceMovePlayer(sess, player, "viewdest", 15, 15, false) {
		t.Fatal("space move failed")
	}

	foundChangeMap := false
	foundAppear := false
	for _, pkt := range receivePackets(ch) {
		msg := decodeDefault(pkt)
		if msg == nil {
			continue
		}
		if msg.Ident == protocol.RM_CHANGEMAP {
			t.Fatal("internal RM_CHANGEMAP must not be sent to client")
		}
		if msg.Ident == protocol.SM_CHANGEMAP {
			foundChangeMap = true
			if msg.Param != 15 || msg.Tag != 15 {
				t.Fatalf("unexpected change map coordinates: %d,%d", msg.Param, msg.Tag)
			}
			raw, err := protocol.DecodeBuffer(string(pkt[6+protocol.SizeDefaultMessage:]))
			if err != nil || strings.TrimRight(string(raw), "\x00") != "viewdest" {
				t.Fatalf("unexpected change map body: %q err=%v", string(raw), err)
			}
		}
		if msg.Ident == protocol.SM_TURN && msg.Recog == mon.ID {
			foundAppear = true
		}
	}
	if !foundChangeMap {
		t.Fatal("SM_CHANGEMAP not sent")
	}
	if !foundAppear {
		t.Fatal("destination map objects not sent after teleport")
	}
}
