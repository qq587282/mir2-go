package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/protocol"
)

const testNPCScript = `[@main]
#IF CHECKLEVELEX > 5
SAY 欢迎，强者
BUTTON @reward
#ELSE
SAY 回去练级吧
#ENDIF

[@reward]
GIVE 金创药(小) 1
SAY 这是你的奖励
`

func setupNPCScriptTest(t *testing.T) (*actor.Player, *SessionData, *npc.TNormNpc) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	path := filepath.Join(t.TempDir(), "Npc_test.txt")
	if err := os.WriteFile(path, []byte(testNPCScript), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9601, "scripter")
	player.Level = 10
	sd := &SessionData{Player: player, Session: sess}

	np := npc.NewNormNpc(500, "测试NPC", "0", 10, 10)
	np.ScriptFile = path

	return player, sd, np
}

func decodeMerchantSay(pkt []byte) (string, string, bool) {
	if len(pkt) <= 6+protocol.SizeDefaultMessage {
		return "", "", false
	}
	raw, err := protocol.DecodeBuffer(string(pkt[6+protocol.SizeDefaultMessage:]))
	if err != nil {
		return "", "", false
	}
	body := string(raw)
	idx := strings.Index(body, "/")
	if idx < 0 {
		return "", body, true
	}
	return body[:idx], body[idx+1:], true
}

func TestTryNPCScriptSendsDialog(t *testing.T) {
	_, sd, np := setupNPCScriptTest(t)

	if !tryNPCScript(sd.Session, sd, np) {
		t.Fatal("script should be handled")
	}

	var says []string
	for _, pkt := range receivePackets(sd.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg == nil || msg.Ident != protocol.SM_MERCHANTSAY {
			continue
		}
		npcName, text, ok := decodeMerchantSay(pkt)
		if !ok {
			continue
		}
		if npcName != "测试NPC" {
			t.Fatalf("unexpected npc name: %q", npcName)
		}
		says = append(says, text)
	}

	if len(says) == 0 {
		t.Fatal("expected merchant say packets")
	}
	if !strings.HasPrefix(says[0], "欢迎，强者") {
		t.Fatalf("unexpected say text: %q", says[0])
	}
	if !strings.Contains(says[0], "@reward") {
		t.Fatalf("expected button markup in say text: %q", says[0])
	}
}

func TestTryNPCScriptMissingFile(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9602, "nobody")
	sd := &SessionData{Player: player, Session: sess}

	np := npc.NewNormNpc(501, "无脚本NPC", "0", 0, 0)
	np.ScriptFile = filepath.Join(t.TempDir(), "missing.txt")

	if tryNPCScript(sess, sd, np) {
		t.Fatal("missing script should not be handled")
	}
}

func TestContinueNPCScript(t *testing.T) {
	player, sd, np := setupNPCScriptTest(t)

	if !tryNPCScript(sd.Session, sd, np) {
		t.Fatal("script should be handled")
	}
	receivePackets(sd.Session.SendChan)

	if !continueNPCScript(sd.Session, sd, "@reward") {
		t.Fatal("script should continue")
	}

	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 reward item, got %d", len(player.BagItems))
	}

	var says []string
	for _, pkt := range receivePackets(sd.Session.SendChan) {
		msg := decodeDefault(pkt)
		if msg == nil || msg.Ident != protocol.SM_MERCHANTSAY {
			continue
		}
		if _, text, ok := decodeMerchantSay(pkt); ok {
			says = append(says, text)
		}
	}
	if len(says) == 0 || says[0] != "这是你的奖励" {
		t.Fatalf("unexpected say text: %v", says)
	}
}

func TestContinueNPCScriptWithoutScript(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9603, "plain")
	sd := &SessionData{Player: player, Session: sess}

	if continueNPCScript(sess, sd, "@main") {
		t.Fatal("no script should not be continued")
	}
}
