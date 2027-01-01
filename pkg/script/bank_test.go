package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptSaveAndGetGold(t *testing.T) {
	const saveScript = `[@main]
SAVEGOLD 300
VIEWGOLD
`

	const getScript = `[@main]
GETGOLD 100
`

	se := NewScriptEngine()
	player := actor.NewPlayer(7701, "banker")
	player.Gold = 1000

	save, err := se.ParseScript("save.txt", saveScript)
	if err != nil {
		t.Fatalf("parse save: %v", err)
	}
	if err := se.RunScript(save, NewContext(player)); err != nil {
		t.Fatalf("run save: %v", err)
	}

	if player.Gold != 700 {
		t.Fatalf("expected 700 gold after deposit, got %d", player.Gold)
	}

	storage := actor.DefaultStorageManager.GetStorage(player.CharID)
	if storage == nil || storage.GetGold() != 300 {
		t.Fatalf("expected 300 in storage, got %+v", storage)
	}
	t.Cleanup(func() { actor.DefaultStorageManager.DeleteStorage(player.CharID) })

	get, err := se.ParseScript("get.txt", getScript)
	if err != nil {
		t.Fatalf("parse get: %v", err)
	}
	if err := se.RunScript(get, NewContext(player)); err != nil {
		t.Fatalf("run get: %v", err)
	}

	if player.Gold != 800 {
		t.Fatalf("expected 800 gold after withdraw, got %d", player.Gold)
	}
	if storage.GetGold() != 200 {
		t.Fatalf("expected 200 remaining in storage, got %d", storage.GetGold())
	}
}

func TestScriptSaveGoldRejectsInvalid(t *testing.T) {
	const src = `[@main]
SAVEGOLD 99999
SAVEGOLD -5
SAVEGOLD abc
`

	se := NewScriptEngine()
	script, err := se.ParseScript("save2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7702, "poor")
	player.Gold = 100
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.Gold != 100 {
		t.Fatalf("gold should be unchanged, got %d", player.Gold)
	}
	if storage := actor.DefaultStorageManager.GetStorage(player.CharID); storage != nil && storage.GetGold() != 0 {
		t.Fatalf("storage should be empty, got %d", storage.GetGold())
	}
}

func TestScriptGetGoldWithoutStorage(t *testing.T) {
	const src = `[@main]
GETGOLD 100
`

	se := NewScriptEngine()
	script, err := se.ParseScript("get2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7703, "nostorage")
	if err := se.RunScript(script, NewContext(player)); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.Gold != 0 {
		t.Fatalf("gold should stay 0, got %d", player.Gold)
	}
}

func TestScriptViewGold(t *testing.T) {
	const src = `[@main]
VIEWGOLD
`

	se := NewScriptEngine()
	script, err := se.ParseScript("view.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7704, "viewer")
	storage := actor.DefaultStorageManager.CreateStorage(player.CharID)
	storage.AddGold(456)
	t.Cleanup(func() { actor.DefaultStorageManager.DeleteStorage(player.CharID) })

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "仓库金币: 456" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptSendMsgWithType(t *testing.T) {
	const src = `[@main]
SENDMSG 5 系统提示
SENDMSG 无类型消息
`

	se := NewScriptEngine()
	script, err := se.ParseScript("sendmsg.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7705, "listener"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SystemText) != 1 || ctx.SystemText[0] != "系统提示" {
		t.Fatalf("unexpected system messages: %v", ctx.SystemText)
	}
	if len(ctx.SayText) != 1 || ctx.SayText[0] != "无类型消息" {
		t.Fatalf("default type should be dialog text: %v", ctx.SayText)
	}
}

func TestScriptActMarker(t *testing.T) {
	const src = `[@main]
#ACT
SAY 动作块
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("act.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7706, "actor"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "动作块" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}
