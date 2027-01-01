package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptCheckBankCondition(t *testing.T) {
	const src = `[@main]
#IF CHECKBANK >= 500
SAY 仓库有钱
#ELSE
SAY 仓库没钱
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("checkbank.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7801, "banker")
	storage := actor.DefaultStorageManager.CreateStorage(player.CharID)
	storage.AddGold(600)
	t.Cleanup(func() { actor.DefaultStorageManager.DeleteStorage(player.CharID) })

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "仓库有钱" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptCheckBankWithoutStorage(t *testing.T) {
	const src = `[@main]
#IF CHECKBANK > 0
SAY 有钱
#ELSE
SAY 没钱
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("checkbank2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7802, "poor"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "没钱" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}
