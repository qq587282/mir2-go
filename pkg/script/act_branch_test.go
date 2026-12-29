package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

const actBranchScript = `[@main]
#IF CHECKLEVELEX > 5
#ACT
GIVE 金创药(小) 1
#ELSEACT
GIVE 金创药(小) 2
#ENDIF
`

func TestActBranchTrue(t *testing.T) {
	se := NewScriptEngine()
	script, err := se.ParseScript("actbranch.txt", actBranchScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7911, "high")
	player.Level = 10

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 item on true branch, got %d", len(player.BagItems))
	}
}

func TestActBranchFalse(t *testing.T) {
	se := NewScriptEngine()
	script, err := se.ParseScript("actbranch2.txt", actBranchScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7912, "low")
	player.Level = 1

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 2 {
		t.Fatalf("expected 2 items on else branch, got %d", len(player.BagItems))
	}
}

func TestActBranchNoElse(t *testing.T) {
	const src = `[@main]
#IF CHECKLEVELEX > 5
#ACT
GIVE 金创药(小) 1
#ENDIF
SAY 结束
`

	se := NewScriptEngine()
	script, err := se.ParseScript("actbranch3.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	high := actor.NewPlayer(7913, "high")
	high.Level = 10
	highCtx := NewContext(high)
	if err := se.RunScript(script, highCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(high.BagItems) != 1 {
		t.Fatalf("expected 1 item, got %d", len(high.BagItems))
	}

	low := actor.NewPlayer(7914, "low")
	low.Level = 1
	lowCtx := NewContext(low)
	if err := se.RunScript(script, lowCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(low.BagItems) != 0 {
		t.Fatalf("false branch should give nothing, got %d", len(low.BagItems))
	}
	if len(lowCtx.SayText) != 1 || lowCtx.SayText[0] != "结束" {
		t.Fatalf("script should continue after endif: %v", lowCtx.SayText)
	}
}

func TestNestedActBranches(t *testing.T) {
	const src = `[@main]
#IF CHECKLEVELEX > 5
#IF CHECKGOLD > 100
#ACT
GIVE 金创药(小) 1
#ELSEACT
GIVE 金创药(小) 2
#ENDIF
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("actbranch4.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	rich := actor.NewPlayer(7915, "rich")
	rich.Level = 10
	rich.Gold = 200
	richCtx := NewContext(rich)
	if err := se.RunScript(script, richCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(rich.BagItems) != 1 {
		t.Fatalf("expected 1 item, got %d", len(rich.BagItems))
	}

	poor := actor.NewPlayer(7916, "poor")
	poor.Level = 10
	poor.Gold = 10
	poorCtx := NewContext(poor)
	if err := se.RunScript(script, poorCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(poor.BagItems) != 2 {
		t.Fatalf("expected 2 items, got %d", len(poor.BagItems))
	}
}
