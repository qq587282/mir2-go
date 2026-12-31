package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptTargetCommandsAndGamePoint(t *testing.T) {
	manager := actor.GetPlayerManager()

	target := actor.NewPlayer(87001, "mail_target")
	target.MapName = "0150"
	target.Alive = true
	manager.AddPlayer(target)
	t.Cleanup(func() { manager.DelPlayer(target.ID) })

	var received []string
	prevHook := actor.SendMessageToPlayer
	actor.SendMessageToPlayer = func(p *actor.Player, msg string) {
		if p == target {
			received = append(received, msg)
		}
	}
	t.Cleanup(func() { actor.SendMessageToPlayer = prevHook })

	player := actor.NewPlayer(87002, "mail_sender")
	player.MapName = "0"
	player.GamePoint = 20

	const src = `[@main]
#IF
S0.CHECKONLINE
S0.CHECKMAPNAME 0150
#ACT
S0.GIVE 金创药(小) 1
S0.SENDMSG 7 hello target
GAMEPOINT - 10
#IF
CHECKGAMEPOINT < 15
#ACT
SAY point ok
`

	se := NewScriptEngine()
	parsed, err := se.ParseScript("target.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(player)
	ctx.Variables["S0"] = "mail_target"

	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(target.BagItems) != 1 {
		t.Fatalf("target should receive 1 item, got %d", len(target.BagItems))
	}
	if len(received) == 0 || received[0] != "hello target" {
		t.Fatalf("target should receive message, got %v", received)
	}
	if player.GamePoint != 10 {
		t.Fatalf("game point should be 10, got %d", player.GamePoint)
	}
	if len(ctx.SayText) == 0 || ctx.SayText[0] != "point ok" {
		t.Fatalf("CHECKGAMEPOINT should pass after deduction: %v", ctx.SayText)
	}
}

func TestScriptMessageBox(t *testing.T) {
	player := actor.NewPlayer(87003, "boxer")
	const src = "[@main]\nMESSAGEBOX hello box\n"

	se := NewScriptEngine()
	parsed, err := se.ParseScript("msgbox.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(player)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SystemText) == 0 || ctx.SystemText[0] != "hello box" {
		t.Fatalf("MESSAGEBOX should add system text, got %v", ctx.SystemText)
	}
}
