package main

import (
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestLoadNpcsFromMerchantFile(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevNpc := NpcMgr
	prevMap := MapMgr
	NpcMgr = npc.NewNPCManager()
	MapMgr = gamemap.NewMapManager()
	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}
	t.Cleanup(func() {
		NpcMgr = prevNpc
		MapMgr = prevMap
	})

	count := loadNpcFile(filepath.Join("..", "..", "envir", "Merchant.txt"), true)
	if count == 0 {
		t.Fatal("expected merchants from Merchant.txt")
	}

	var target *npc.TNormNpc
	for _, np := range NpcMgr.GetNPCsInMap("0") {
		if np.Name == "Brittany" {
			target = np
			break
		}
	}
	if target == nil {
		t.Fatal("expected NPC Brittany on map 0")
	}
	if target.ScriptFile == "" {
		t.Fatal("npc should have a script file")
	}

	m := MapMgr.GetMap("0")
	if m == nil || len(m.GetNPCs()) == 0 {
		t.Fatal("npc should be added to map")
	}
}

func TestClickNpcRunsScript(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevNpc := NpcMgr
	prevMap := MapMgr
	NpcMgr = npc.NewNPCManager()
	MapMgr = gamemap.NewMapManager()
	m, err := MapMgr.LoadMap("0", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	t.Cleanup(func() {
		NpcMgr = prevNpc
		MapMgr = prevMap
	})

	count := loadNpcFile(filepath.Join("..", "..", "envir", "Merchant.txt"), true)
	if count == 0 {
		t.Fatal("expected merchants")
	}

	var target *npc.TNormNpc
	for _, np := range NpcMgr.GetNPCsInMap("0") {
		if np.ScriptFile != "" {
			target = np
			break
		}
	}
	if target == nil {
		t.Fatal("expected npc with script")
	}

	player := actor.NewPlayer(98001, "clicker")
	player.MapName = "0"
	player.X, player.Y = target.X, target.Y
	player.Alive = true
	m.AddPlayer(player)

	sess, ch := newTestSession()
	handleClickNPC(sess, &SessionData{Player: player, Session: sess}, uint16(target.ID))

	if len(receivePackets(ch)) == 0 {
		t.Fatal("expected npc script response")
	}

	if target.ID == castleOfficialNPCID {
		t.Fatal("unexpected castle npc")
	}
	_ = protocol.SM_TURN
}
