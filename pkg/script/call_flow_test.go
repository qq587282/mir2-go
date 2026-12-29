package script

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestCallReturnsToCallerLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub.txt")
	if err := os.WriteFile(path, []byte("[@go]\nSAY 子脚本\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	prev := ExternalScriptLoader
	ExternalScriptLoader = func(name string) (*Script, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return NewScriptEngine().ParseScript(name, string(data))
	}
	t.Cleanup(func() { ExternalScriptLoader = prev })

	const main = `[@main]
SAY 第一段
CALL sub.txt go
SAY 第二段
CALL sub.txt go
SAY 第三段
`

	se := NewScriptEngine()
	script, err := se.ParseScript("main.txt", main)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7917, "caller"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	want := []string{"第一段", "子脚本", "第二段", "子脚本", "第三段"}
	if len(ctx.SayText) != len(want) {
		t.Fatalf("expected %d lines, got %v", len(want), ctx.SayText)
	}
	for i, w := range want {
		if ctx.SayText[i] != w {
			t.Fatalf("line %d: got %q want %q (all=%v)", i, ctx.SayText[i], w, ctx.SayText)
		}
	}
}

func TestCallInsideBranch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub2.txt")
	if err := os.WriteFile(path, []byte("[@go]\nGIVE 金创药(小) 1\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	prev := ExternalScriptLoader
	ExternalScriptLoader = func(name string) (*Script, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return NewScriptEngine().ParseScript(name, string(data))
	}
	t.Cleanup(func() { ExternalScriptLoader = prev })

	const main = `[@main]
#IF CHECKLEVELEX > 5
#ACT
CALL sub2.txt go
SAY 高等级
#ELSEACT
SAY 低等级
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("main2.txt", main)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	high := actor.NewPlayer(7918, "high")
	high.Level = 10
	highCtx := NewContext(high)
	if err := se.RunScript(script, highCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(high.BagItems) != 1 {
		t.Fatalf("high level should get item, got %d", len(high.BagItems))
	}
	if len(highCtx.SayText) != 1 || highCtx.SayText[0] != "高等级" {
		t.Fatalf("unexpected say: %v", highCtx.SayText)
	}

	low := actor.NewPlayer(7919, "low")
	low.Level = 1
	lowCtx := NewContext(low)
	if err := se.RunScript(script, lowCtx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(low.BagItems) != 0 {
		t.Fatalf("low level should get nothing, got %d", len(low.BagItems))
	}
	if len(lowCtx.SayText) != 1 || lowCtx.SayText[0] != "低等级" {
		t.Fatalf("unexpected say: %v", lowCtx.SayText)
	}
}
