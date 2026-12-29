package main

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestReloadNPCScriptsClearsCache(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	path := filepath.Join(t.TempDir(), "npc.txt")
	if err := os.WriteFile(path, []byte("[@main]\nSAY 你好\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if script := loadNPCScript(path); script == nil {
		t.Fatal("script should be cached")
	}

	reloaded := reloadNPCScripts()
	if reloaded == 0 {
		t.Fatal("cache should have been cleared")
	}

	if script := loadNPCScript(path); script == nil {
		t.Fatal("script should be reloaded after cache clear")
	}
}

func TestCmdReloadNPC(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(8902, "admin")
	player.Permission = 10

	var messages []string
	prev := actor.SendMessageToPlayer
	actor.SendMessageToPlayer = func(_ *actor.Player, msg string) {
		messages = append(messages, msg)
	}
	t.Cleanup(func() { actor.SendMessageToPlayer = prev })

	if !cmdReloadNPC(player, nil) {
		t.Fatal("reload command should succeed")
	}
	if len(messages) == 0 {
		t.Fatal("command should send a reply")
	}
}

func TestReloadCommandsRegistered(t *testing.T) {
	for _, name := range []string{"RELOADNPC", "RELOADMONGEN", "RELOADITEM"} {
		cmd := game.DefaultCommandManager.GetCommand(name)
		if cmd == nil {
			t.Fatalf("command %s should be registered", name)
		}
		if cmd.MinPerm < 8 {
			t.Fatalf("command %s should require admin permission", name)
		}
	}
}

func TestCmdReloadItem(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(8903, "admin")
	var messages []string
	prev := actor.SendMessageToPlayer
	actor.SendMessageToPlayer = func(_ *actor.Player, msg string) {
		messages = append(messages, msg)
	}
	t.Cleanup(func() { actor.SendMessageToPlayer = prev })

	cmdReloadItem(player, nil)

	if len(messages) == 0 {
		t.Fatal("command should send a reply")
	}
}
