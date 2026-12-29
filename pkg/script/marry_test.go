package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptMarryAndDivorce(t *testing.T) {
	manager := actor.GetPlayerManager()

	man := actor.NewPlayer(82001, "script_man")
	man.Gender = actor.GenderMan
	man.MapName = "0"
	man.Alive = true

	woman := actor.NewPlayer(82002, "script_woman")
	woman.Gender = actor.GenderWoman
	woman.MapName = "0"
	woman.Alive = true

	manager.AddPlayer(man)
	manager.AddPlayer(woman)
	t.Cleanup(func() {
		manager.DelPlayer(man.ID)
		manager.DelPlayer(woman.ID)
	})

	const marryScript = `[@main]
MARRY script_woman
`
	se := NewScriptEngine()
	parsed, err := se.ParseScript("marry.txt", marryScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(man)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if man.SpouseName != woman.Name {
		t.Fatalf("marry command failed, spouse=%q", man.SpouseName)
	}

	const divorceScript = `[@main]
DIVORCE
`
	parsed, err = se.ParseScript("divorce.txt", divorceScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx = NewContext(man)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if man.SpouseName != "" {
		t.Fatalf("divorce command failed, spouse=%q", man.SpouseName)
	}
}
