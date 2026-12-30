package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptQuestFlagCheckAndSet(t *testing.T) {
	const src = `[@main]
SET [500] 1
#IF
check [500] 1
#ACT
SAY quest accepted
`

	se := NewScriptEngine()
	parsed, err := se.ParseScript("quest.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(83001, "quester")
	ctx := NewContext(player)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if got := player.GetQuestFlag(500); got != 1 {
		t.Fatalf("quest flag should be 1, got %d", got)
	}
	if len(ctx.SayText) == 0 || ctx.SayText[0] != "quest accepted" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptQuestFlagCheckFailsWhenMismatch(t *testing.T) {
	const src = `[@main]
#IF
check [501] 1
#ACT
SAY should not show
`

	se := NewScriptEngine()
	parsed, err := se.ParseScript("quest2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(83002, "quester2")
	ctx := NewContext(player)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 0 {
		t.Fatalf("condition should fail, say=%v", ctx.SayText)
	}
}
