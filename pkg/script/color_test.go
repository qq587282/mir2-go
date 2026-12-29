package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestSendMsgColorMapping(t *testing.T) {
	const src = `[@main]
SENDMSG 5 红色
SENDMSG 6 绿色
SENDMSG 7 蓝色
`

	se := NewScriptEngine()
	script, err := se.ParseScript("colors.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7909, "colorful"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SystemText) != 3 {
		t.Fatalf("expected 3 messages, got %v", ctx.SystemText)
	}
	if len(ctx.SystemColors) != 3 {
		t.Fatalf("expected 3 colors, got %v", ctx.SystemColors)
	}

	want := []byte{ColorRed, ColorGreen, ColorBlue}
	for i, c := range want {
		if ctx.SystemColors[i] != c {
			t.Fatalf("message %d color mismatch: got %d want %d", i, ctx.SystemColors[i], c)
		}
	}
}

func TestSendMsgWithoutColor(t *testing.T) {
	const src = `[@main]
SENDMSG 0 广播
`

	se := NewScriptEngine()
	script, err := se.ParseScript("colors2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7910, "plain"))

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SystemText) != 1 {
		t.Fatalf("broadcast without hook should fall back to system message: %v", ctx.SystemText)
	}
	if ctx.SystemColors[0] != 0 {
		t.Fatalf("broadcast should use default color, got %d", ctx.SystemColors[0])
	}
}
