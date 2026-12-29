package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestSayBlockCollectsTextLines(t *testing.T) {
	const src = `[@main]
#SAY 第一行
第二行
第三行
BUTTON @ok

[@ok]
#SAY 完成
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sayblock.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var say *ScriptLine
	for i := range script.Lines {
		if script.Lines[i].Command == "SAY" {
			say = &script.Lines[i]
			break
		}
	}
	if say == nil {
		t.Fatal("say line not parsed")
	}
	if len(say.Params) != 3 {
		t.Fatalf("expected 3 text lines, got %v", say.Params)
	}

	player := actor.NewPlayer(7907, "reader")
	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 {
		t.Fatalf("expected single dialog, got %v", ctx.SayText)
	}
	if ctx.SayText[0] != "第一行 第二行 第三行" {
		t.Fatalf("unexpected dialog text: %q", ctx.SayText[0])
	}
}

func TestSayBlockStopsAtCommand(t *testing.T) {
	const src = `[@main]
#SAY 提示
BUTTON @ok

[@ok]
CLOSE
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sayblock2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var say *ScriptLine
	var button *ScriptLine
	for i := range script.Lines {
		switch script.Lines[i].Command {
		case "SAY":
			say = &script.Lines[i]
		case "BUTTON":
			button = &script.Lines[i]
		}
	}

	if say == nil || len(say.Params) != 1 || say.Params[0] != "提示" {
		t.Fatalf("unexpected say: %+v", say)
	}
	if button == nil || len(button.Params) != 1 || button.Params[0] != "@ok" {
		t.Fatalf("unexpected button: %+v", button)
	}
}

func TestSayBlockEmpty(t *testing.T) {
	const src = `[@main]
#SAY
BUTTON @ok
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sayblock3.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	for _, line := range script.Lines {
		if line.Command == "SAY" && len(line.Params) != 0 {
			t.Fatalf("empty say should have no params: %v", line.Params)
		}
	}
}

func TestActBlockMarker(t *testing.T) {
	const src = `[@main]
#IF CHECKLEVELEX > 1
#ACT
GIVE 金创药(小) 1
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("actblock.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7908, "giver")
	player.Level = 10
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 1 {
		t.Fatalf("expected item from #ACT block, got %d", len(player.BagItems))
	}
}
