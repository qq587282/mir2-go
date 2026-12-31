package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestHandleClickEventIconRunsQFunction(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	dir := t.TempDir()
	cfg.Market.Def = dir
	reloadQFunction()
	t.Cleanup(func() { reloadQFunction() })

	content := "[@MyEvent]\nSENDMSG 6 事件触发\n"
	if err := os.WriteFile(filepath.Join(dir, "QFunction-0.txt"), []byte(content), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	prevSessions := Sessions
	Sessions = map[int32]*SessionData{sess.SessionID: sd}
	t.Cleanup(func() { Sessions = prevSessions })

	handleMessage(sess, protocol.CM_CLICKEVENTICON, 0, 0, 0, 0, encodeTextBody("@MyEvent"))

	if player.Name == "" {
		t.Fatal("player should exist")
	}

	pkts := receivePackets(sess.SendChan)
	found := false
	for _, pkt := range pkts {
		if msg := decodeDefault(pkt); msg != nil && msg.Ident == protocol.SM_SYSMESSAGE {
			found = true
		}
	}
	if !found {
		t.Fatal("expected system message from event icon trigger")
	}
}
