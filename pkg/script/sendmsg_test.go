package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptSendMsgTypes(t *testing.T) {
	const src = `[@main]
SENDMSG 0 全服消息
SENDMSG 1 带星号
SENDMSG 2 带NPC名
SENDMSG 3 带玩家名
SENDMSG 5 红色消息
SENDMSG 8 行会消息
SENDMSG 4 对话内容
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sendmsg2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7901, "speaker")
	ctx := NewContext(player)
	ctx.NPCName = "测试NPC"

	var broadcasts []string
	ctx.Broadcast = func(text string) { broadcasts = append(broadcasts, text) }

	var guildMessages []string
	ctx.GuildMessage = func(_ *actor.Player, text string) { guildMessages = append(guildMessages, text) }

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(broadcasts) != 4 {
		t.Fatalf("expected 4 broadcasts, got %v", broadcasts)
	}
	if broadcasts[0] != "全服消息" {
		t.Fatalf("type 0 mismatch: %q", broadcasts[0])
	}
	if broadcasts[1] != "(*) 带星号" {
		t.Fatalf("type 1 mismatch: %q", broadcasts[1])
	}
	if broadcasts[2] != "[测试NPC]带NPC名" {
		t.Fatalf("type 2 mismatch: %q", broadcasts[2])
	}
	if broadcasts[3] != "[speaker]带玩家名" {
		t.Fatalf("type 3 mismatch: %q", broadcasts[3])
	}

	if len(ctx.SystemText) != 1 || ctx.SystemText[0] != "红色消息" {
		t.Fatalf("unexpected system messages: %v", ctx.SystemText)
	}
	if len(guildMessages) != 1 || guildMessages[0] != "行会消息" {
		t.Fatalf("unexpected guild messages: %v", guildMessages)
	}
	if len(ctx.SayText) != 1 || ctx.SayText[0] != "对话内容" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptSendMsgVariables(t *testing.T) {
	const src = `[@main]
SENDMSG 5 %s 在 %m %x,%y 见到了 %d
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sendmsg3.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7902, "tester")
	player.MapName = "3"
	player.X, player.Y = 120, 240

	ctx := NewContext(player)
	ctx.NPCName = "药师"

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	want := "tester 在 3 120,240 见到了 药师"
	if len(ctx.SystemText) != 1 || ctx.SystemText[0] != want {
		t.Fatalf("unexpected message: %v", ctx.SystemText)
	}
}

func TestScriptChangeMode(t *testing.T) {
	const src = `[@main]
CHANGEMODE 1 1
CHANGEMODE 2 1
CHANGEMODE 3 1
CHANGEMODE 1 0
`

	se := NewScriptEngine()
	script, err := se.ParseScript("mode.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7903, "gm")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.AdminMode {
		t.Fatal("admin mode should be off")
	}
	if !player.SuperMan {
		t.Fatal("super man mode should be on")
	}
	if !player.Observer {
		t.Fatal("observer mode should be on")
	}
	if len(ctx.SystemText) != 4 {
		t.Fatalf("expected 4 system messages, got %v", ctx.SystemText)
	}
}

func TestScriptChangeModeInvalid(t *testing.T) {
	const src = `[@main]
CHANGEMODE 9 1
CHANGEMODE 1
`

	se := NewScriptEngine()
	script, err := se.ParseScript("mode2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7904, "gm")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.AdminMode || player.SuperMan || player.Observer {
		t.Fatal("invalid modes should not change state")
	}
}
