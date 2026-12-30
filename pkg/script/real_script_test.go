package script

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestParseRealMarketScript(t *testing.T) {
	path := filepath.Join("..", "..", "envir", "Market_def", "1Bme-0.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("market script not available: %v", err)
	}

	se := NewScriptEngine()
	script, err := se.ParseScript(path, string(data))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(84001, "tester")
	player.MapName = "0"
	ctx := NewContext(player)

	if err := se.RunScriptAt(script, ctx, "main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) == 0 {
		t.Fatalf("expected dialog text, parsed lines=%d", len(script.Lines))
	}
}

func TestParseRealMapQuestScript(t *testing.T) {
	path := filepath.Join("..", "..", "envir", "MapQuest_def", "Q1RedmoonEvil1.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("map quest script not available: %v", err)
	}

	se := NewScriptEngine()
	script, err := se.ParseScript(path, string(data))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(84002, "quester")
	player.SetQuestFlag(409, 1)
	ctx := NewContext(player)

	if err := se.RunScriptAt(script, ctx, "main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) == 0 || !strings.Contains(ctx.SayText[0], "strange") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
	if player.GetQuestFlag(410) != 1 {
		t.Fatalf("quest flag 410 should be set, got %d", player.GetQuestFlag(410))
	}
}
