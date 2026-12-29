package script

import (
	"strings"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
)

const npcSampleScript = `; 测试 NPC 脚本
[@main]
#IF CHECKLEVELEX > 5
SAY 你好，冒险者
BUTTON @givegift
#ELSE
SAY 你需要更高等级
#ENDIF

[@givegift]
#IF CHECKITEM 金创药(小) 1
SAY 你已经有了
#ELSE
GIVE 金创药(小) 2
SAY 送你药水
#ENDIF
`

func TestRunScriptWithConditions(t *testing.T) {
	se := NewScriptEngine()

	script, err := se.ParseScript("test.txt", npcSampleScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7001, "tester")
	player.Level = 10

	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "你好") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
	if len(ctx.Buttons) != 1 || ctx.Buttons[0] != "@givegift" {
		t.Fatalf("unexpected buttons: %v", ctx.Buttons)
	}
}

func TestRunScriptElseBranch(t *testing.T) {
	se := NewScriptEngine()
	script, err := se.ParseScript("test.txt", npcSampleScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7002, "lowlevel")
	player.Level = 1

	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "更高等级") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptGiveItem(t *testing.T) {
	se := NewScriptEngine()
	script, err := se.ParseScript("test.txt", npcSampleScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7003, "giver")
	player.Level = 10

	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "givegift"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 2 {
		t.Fatalf("expected 2 items, got %d", len(player.BagItems))
	}
	for _, it := range player.BagItems {
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil || attr.Name != "金创药(小)" {
			t.Fatalf("unexpected item: %+v", attr)
		}
	}
}

func TestScriptCheckItemBranch(t *testing.T) {
	se := NewScriptEngine()
	script, err := se.ParseScript("test.txt", npcSampleScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7004, "haser")
	player.Level = 10

	heal := item.NewUserItem(40)
	heal.MakeIndex = 1
	player.BagItems = append(player.BagItems, actor.ToActorItem(heal))

	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "givegift"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(player.BagItems) != 1 {
		t.Fatalf("item should not be added, got %d items", len(player.BagItems))
	}
	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "已经有了") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptTakeGold(t *testing.T) {
	const takeGoldScript = `[@main]
#IF CHECKGOLD > 100
TAKE GOLD 100
SAY 已收取 100 金币
#ELSE
SAY 金币不足
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("gold.txt", takeGoldScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7005, "rich")
	player.Gold = 500

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.Gold != 400 {
		t.Fatalf("expected 400 gold, got %d", player.Gold)
	}
}

func TestScriptMapMove(t *testing.T) {
	const moveScript = `[@main]
MAPMOVE 3 100 200
`

	se := NewScriptEngine()
	script, err := se.ParseScript("move.txt", moveScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7006, "mover")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.MapName != "3" || player.X != 100 || player.Y != 200 {
		t.Fatalf("unexpected position: %s %d %d", player.MapName, player.X, player.Y)
	}
}

func TestScriptVariables(t *testing.T) {
	const varScript = `[@main]
SETVAR count 5
#IF CMPVAR count > 3
SAY 变量大于三
#ELSE
SAY 变量小于等于三
#ENDIF
`

	se := NewScriptEngine()
	script, err := se.ParseScript("var.txt", varScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7007, "varuser")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "大于三") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptGoto(t *testing.T) {
	const gotoScript = `[@main]
GOTO @second
SAY 不会显示

[@second]
SAY 第二段
`

	se := NewScriptEngine()
	script, err := se.ParseScript("goto.txt", gotoScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7008, "jumper")
	ctx := NewContext(player)

	if err := se.RunScriptAt(script, ctx, "main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "第二段") {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}

func TestScriptClose(t *testing.T) {
	const closeScript = `[@main]
SAY 关闭前
CLOSE
SAY 关闭后
`

	se := NewScriptEngine()
	script, err := se.ParseScript("close.txt", closeScript)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7009, "closer")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 {
		t.Fatalf("expected single say before close, got %v", ctx.SayText)
	}
}
