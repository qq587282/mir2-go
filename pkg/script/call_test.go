package script

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestCallExternalScript(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub.txt")
	content := `[@give]
GIVE 金创药(小) 1
SAY 子脚本执行
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	prev := ExternalScriptLoader
	ExternalScriptLoader = func(name string) (*Script, error) {
		if name != "sub.txt" {
			return nil, errors.New("not found")
		}
		se := NewScriptEngine()
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return se.ParseScript(name, string(data))
	}
	t.Cleanup(func() { ExternalScriptLoader = prev })

	const main = `[@main]
SAY 主脚本
CALL sub.txt give
SAY 返回主脚本
`

	se := NewScriptEngine()
	script, err := se.ParseScript("main.txt", main)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7601, "caller")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 1 {
		t.Fatalf("external script should give an item, got %d", len(player.BagItems))
	}
	if len(ctx.SayText) != 3 {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
	if ctx.SayText[1] != "子脚本执行" {
		t.Fatalf("unexpected order: %v", ctx.SayText)
	}
}

func TestCallExternalScriptMissing(t *testing.T) {
	prev := ExternalScriptLoader
	ExternalScriptLoader = nil
	t.Cleanup(func() { ExternalScriptLoader = prev })

	const main = `[@main]
CALL missing.txt label
SAY 继续
`

	se := NewScriptEngine()
	script, err := se.ParseScript("main2.txt", main)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7602, "caller"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "继续" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestPerformExternalScript(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "perform.txt")
	if err := os.WriteFile(path, []byte("[@run]\nSAY 执行完成\n"), 0o644); err != nil {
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
PERFORM perform.txt run
`

	se := NewScriptEngine()
	script, err := se.ParseScript("main3.txt", main)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7603, "performer"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "执行完成" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}
