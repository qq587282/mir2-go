package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestLoadCommandAliases(t *testing.T) {
	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:    "TESTCMD",
		Handler: func(player *actor.Player, params []string) bool { return true },
	})

	dir := t.TempDir()
	path := filepath.Join(dir, "Command.ini")
	content := "[Command]\nTESTCMD=AliasCmd\n; comment\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := loadCommandAliasesFrom(path); got != 1 {
		t.Fatalf("expected 1 alias, got %d", got)
	}

	if cmd := game.DefaultCommandManager.GetCommand("AliasCmd"); cmd == nil {
		t.Fatal("alias command should be registered")
	}
}

func TestLoadCommandAliasesMissingFile(t *testing.T) {
	if got := loadCommandAliasesFrom(filepath.Join(t.TempDir(), "missing.ini")); got != 0 {
		t.Fatalf("expected 0 aliases, got %d", got)
	}
}
