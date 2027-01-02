package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
)

func TestDuelScriptCommands(t *testing.T) {
	prevResolve := ResolveDuelMapFunc
	prevClear := ClearDuelMapFunc
	prevClaim := ClaimDuelItemsFunc
	t.Cleanup(func() {
		ResolveDuelMapFunc = prevResolve
		ClearDuelMapFunc = prevClear
		ClaimDuelItemsFunc = prevClaim
	})

	var clearedMap string
	claimCount := 0
	ResolveDuelMapFunc = func(player *actor.Player) (string, bool) {
		return "duel_room", true
	}
	ClearDuelMapFunc = func(player *actor.Player, mapName string) {
		clearedMap = mapName
	}
	ClaimDuelItemsFunc = func(player *actor.Player) bool {
		claimCount++
		return true
	}

	const content = `[@main]
#IF
GETDUELMAP S01
#ACT
GETDUELMAP S01
MAPMOVE <$STR(S01)> 14 14
CLEARDUELMAP S01
GETDUELITEMS
`
	se := NewScriptEngine()
	script, err := se.ParseScript("duel.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	player := actor.NewPlayer(7101, "duel-script")
	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if ctx.Variables["S01"] != "duel_room" {
		t.Fatalf("S01 = %q, want duel_room", ctx.Variables["S01"])
	}
	if player.MapName != "duel_room" || player.X != 14 || player.Y != 14 {
		t.Fatalf("unexpected position: %s %d,%d", player.MapName, player.X, player.Y)
	}
	if clearedMap != "duel_room" {
		t.Fatalf("CLEARDUELMAP map = %q", clearedMap)
	}
	if claimCount != 1 {
		t.Fatalf("GETDUELITEMS called %d times", claimCount)
	}
}

func TestDuelScriptConditionFailsWhenNoMap(t *testing.T) {
	prev := ResolveDuelMapFunc
	ResolveDuelMapFunc = func(player *actor.Player) (string, bool) { return "", false }
	t.Cleanup(func() { ResolveDuelMapFunc = prev })

	const content = `[@main]
#IF
GETDUELMAP S01
#SAY
map-ok
#ELSEACT
SENDMSG 6 no-map
`
	se := NewScriptEngine()
	script, err := se.ParseScript("duel_fail.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(actor.NewPlayer(7102, "duel-fail"))
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(ctx.SayText) != 0 {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
	if len(ctx.SystemText) != 1 || ctx.SystemText[0] != "no-map" {
		t.Fatalf("expected elseact message, got %v", ctx.SystemText)
	}
}

func TestChangeItemNewAddValueScript(t *testing.T) {
	prevUpdate := SendUpdateChangeItemFunc
	prevFail := SendChangeItemFailFunc
	t.Cleanup(func() {
		SendUpdateChangeItemFunc = prevUpdate
		SendChangeItemFailFunc = prevFail
	})

	updates := 0
	fails := 0
	SendUpdateChangeItemFunc = func(player *actor.Player, bagItem *actor.TItem) {
		updates++
	}
	SendChangeItemFailFunc = func(player *actor.Player) {
		fails++
	}

	player := actor.NewPlayer(7103, "item-upgrade")
	ui := item.NewUserItem(3)
	if ui == nil {
		t.Fatal("item missing")
	}
	ui.MakeIndex = 4321
	bagItem := actor.ToActorItem(ui)
	player.BagItems = append(player.BagItems, bagItem)
	player.UpgradeItemIndex = 4321

	const content = `[@main]
CHANGEITEMNEWADDVALUE 1 = 100
CHANGEITEMNEWADDVALUE 2 + 5
CHANGEITEMNEWADDVALUE 6 = 20
CHANGEITEMNEWADDVALUE 17 = 1
`
	se := NewScriptEngine()
	script, err := se.ParseScript("upgrade.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}

	if bagItem.AddPoint[1] != 2 || bagItem.AddPoint[2] != 105 {
		t.Fatalf("unexpected AddPoint: %v", bagItem.AddPoint)
	}
	if bagItem.AddPoint[3] != 20 {
		t.Fatalf("expected AddPoint[3]=20, got %d", bagItem.AddPoint[3])
	}
	if updates != 3 {
		t.Fatalf("update callbacks = %d, want 3", updates)
	}
	if fails != 1 {
		t.Fatalf("fail callbacks = %d, want 1", fails)
	}
}

func TestChangeItemsAction(t *testing.T) {
	prevUpdate := SendUpdateChangeItemFunc
	prevFail := SendChangeItemFailFunc
	t.Cleanup(func() {
		SendUpdateChangeItemFunc = prevUpdate
		SendChangeItemFailFunc = prevFail
	})

	updates := 0
	fails := 0
	SendUpdateChangeItemFunc = func(player *actor.Player, bagItem *actor.TItem) { updates++ }
	SendChangeItemFailFunc = func(player *actor.Player) { fails++ }

	attr := item.FindItem("炼狱")
	if attr == nil {
		t.Skip("炼狱 item missing")
	}
	ui := item.NewUserItem(attr.Index)
	if ui == nil {
		t.Fatal("new user item failed")
	}
	ui.MakeIndex = 4322
	bagItem := actor.ToActorItem(ui)
	player := actor.NewPlayer(7105, "change-items")
	player.BagItems = append(player.BagItems, bagItem)
	player.UpgradeItemIndex = 4322

	const content = `[@main]
CHANGEITEMS 1 1 = 3
CHANGEITEMS 1 1 + 2
CHANGEITEMS 4 1 = 3
`
	se := NewScriptEngine()
	script, err := se.ParseScript("changeitems.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if bagItem.AddValue[1] != 1 || bagItem.AddValue[4] != 5 {
		t.Fatalf("unexpected AddValue: %v", bagItem.AddValue)
	}
	if updates != 2 || fails != 1 {
		t.Fatalf("callbacks updates=%d fails=%d", updates, fails)
	}
}

func TestScriptMovIncDec(t *testing.T) {
	const content = `[@main]
MOV D6 2
INC D6 3
DEC D6 1
MOV P0 7
MOVR D7 4
`
	se := NewScriptEngine()
	script, err := se.ParseScript("vars.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(actor.NewPlayer(7104, "vars"))
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if ctx.Variables["D6"] != "4" {
		t.Fatalf("D6 = %q, want 4", ctx.Variables["D6"])
	}
	if ctx.Variables["P0"] != "7" {
		t.Fatalf("P0 = %q, want 7", ctx.Variables["P0"])
	}
	if v := ctx.Variables["D7"]; v != "0" && v != "1" && v != "2" && v != "3" {
		t.Fatalf("D7 = %q, want 0..3", v)
	}
}
