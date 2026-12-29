package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptSetStatus(t *testing.T) {
	const src = `[@main]
SETSTATUS 9 50 10
CLEARSTATUS 9
`

	se := NewScriptEngine()
	script, err := se.ParseScript("status.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7401, "status")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.HasStatus(actor.StatusDefenceUp) {
		t.Fatal("status should be cleared by script")
	}
}

func TestScriptSetStatusActive(t *testing.T) {
	const src = `[@main]
SETSTATUS 8 1 10
`

	se := NewScriptEngine()
	script, err := se.ParseScript("status2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7402, "status")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !player.IsTransparent() {
		t.Fatal("transparent status should be active")
	}
	if player.StatusValue(actor.StatusTransparent) != 1 {
		t.Fatalf("unexpected value: %d", player.StatusValue(actor.StatusTransparent))
	}
}

func TestScriptSetStatusInvalidParams(t *testing.T) {
	const src = `[@main]
SETSTATUS a b c
SETSTATUS 9
`

	se := NewScriptEngine()
	script, err := se.ParseScript("status3.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7403, "status")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.HasStatus(actor.StatusDefenceUp) {
		t.Fatal("invalid params should not set status")
	}
}
