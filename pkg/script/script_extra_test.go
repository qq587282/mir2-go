package script

import (
	"strings"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestScriptVariableComparisons(t *testing.T) {
	const content = `[@main]
MOV D0 2
MOV D1 1
#IF
EQUAL D0 2
LARGE D0 D1
SMALL D1 D0
#ACT
SAY ok
#ELSEACT
SENDMSG 6 fail
`
	se := NewScriptEngine()
	script, err := se.ParseScript("cmp.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(actor.NewPlayer(7201, "cmp"))
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(ctx.SayText) != 1 || !strings.Contains(ctx.SayText[0], "ok") {
		t.Fatalf("unexpected say: %v, systems: %v", ctx.SayText, ctx.SystemText)
	}
}

func TestScriptConditionInlineAndGender(t *testing.T) {
	const content = `[@main]
#IF EQUAL D0 1 LARGE D1 0
#ACT
SAY inline
#ELSEACT
SENDMSG 6 inline-fail

[@gender]
#IF
GENDER man
#ACT
SAY man
#ELSEACT
SAY woman
`
	se := NewScriptEngine()
	script, err := se.ParseScript("inline.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	player := actor.NewPlayer(7202, "cmp2")
	player.Gender = actor.GenderMan
	ctx := NewContext(player)
	ctx.Variables["D0"] = "1"
	ctx.Variables["D1"] = "1"
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(ctx.SayText) != 1 || ctx.SayText[0] != "inline" {
		t.Fatalf("inline condition failed: %v", ctx.SayText)
	}

	ctx.SayText = nil
	ctx.SystemText = nil
	if err := se.RunScriptAt(script, ctx, "@gender"); err != nil {
		t.Fatalf("run gender: %v", err)
	}
	if len(ctx.SayText) != 1 || ctx.SayText[0] != "man" {
		t.Fatalf("gender condition failed: %v", ctx.SayText)
	}
}

func TestScriptResetAndParamActions(t *testing.T) {
	const content = `[@main]
PARAM1 hello
PARAM2 42
PARAM3 7
RESET [201] 2
`
	se := NewScriptEngine()
	script, err := se.ParseScript("reset.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	player := actor.NewPlayer(7203, "reset")
	player.SetQuestFlag(201, 1)
	player.SetQuestFlag(202, 1)
	player.SetQuestFlag(203, 1)
	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if ctx.Param1 != "hello" || ctx.Param2Int != 42 || ctx.Param3Int != 7 {
		t.Fatalf("unexpected params: %q %d %d", ctx.Param1, ctx.Param2Int, ctx.Param3Int)
	}
	if player.GetQuestFlag(201) != 0 || player.GetQuestFlag(202) != 0 || player.GetQuestFlag(203) != 1 {
		t.Fatalf("unexpected flags: %d %d %d", player.GetQuestFlag(201), player.GetQuestFlag(202), player.GetQuestFlag(203))
	}
}

func TestScriptMonClear(t *testing.T) {
	mapName := "script_monclear_map"
	m, err := gamemap.GetMapManager().LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	mon := actor.NewMonster(9100, "clear-mon", 1)
	mon.MapName = mapName
	mon.X, mon.Y = 10, 10
	actor.GetMonsterManager().AddMonster(mon)
	m.AddMonster(mon)
	t.Cleanup(func() {
		actor.GetMonsterManager().DelMonster(mon.ID)
		m.DelMonster(mon.ID)
	})

	const content = `[@main]
MONCLEAR script_monclear_map
`
	se := NewScriptEngine()
	script, err := se.ParseScript("monclear.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(actor.NewPlayer(7204, "monclear"))
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if mon.Alive {
		t.Fatal("monster should be killed by MONCLEAR")
	}
}

func TestScriptMapAndTimeRecall(t *testing.T) {
	prevExchange := actor.OnExchangeMap
	var exchanged string
	actor.OnExchangeMap = func(player *actor.Player, mapName string) {
		exchanged = mapName
	}
	t.Cleanup(func() { actor.OnExchangeMap = prevExchange })

	const content = `[@main]
MAP 3
TIMERECALL 5
`
	se := NewScriptEngine()
	script, err := se.ParseScript("maprecall.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	player := actor.NewPlayer(7205, "maprecall")
	player.MapName = "0"
	player.X, player.Y = 100, 200
	ctx := NewContext(player)
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if exchanged != "3" {
		t.Fatalf("MAP action = %q, want 3", exchanged)
	}
	if !player.TimeRecallEnabled || player.TimeRecallMap != "0" || player.TimeRecallX != 100 || player.TimeRecallY != 200 {
		t.Fatalf("unexpected time recall state: %+v", player)
	}
	if d := time.Until(player.TimeRecallAt); d < 4*time.Minute || d > 6*time.Minute {
		t.Fatalf("unexpected time recall delay: %v", d)
	}

	const breakScript = `[@main]
BREAKTIMERECALL
`
	script2, err := se.ParseScript("brk.txt", breakScript)
	if err != nil {
		t.Fatalf("parse brk: %v", err)
	}
	if err := se.RunScriptAt(script2, ctx, "@main"); err != nil {
		t.Fatalf("run brk: %v", err)
	}
	if player.TimeRecallEnabled {
		t.Fatal("BREAKTIMERECALL should disable timer")
	}
}

func TestScriptTakeWAndPlayDice(t *testing.T) {
	prevUse := SendUseItemsFunc
	prevDice := SendPlayDiceFunc
	t.Cleanup(func() {
		SendUseItemsFunc = prevUse
		SendPlayDiceFunc = prevDice
	})

	useCalls := 0
	SendUseItemsFunc = func(player *actor.Player) { useCalls++ }
	var gotCount int
	var gotDice [10]byte
	var gotLabel string
	var gotNPC int32
	SendPlayDiceFunc = func(player *actor.Player, npcID int32, count int, dice [10]byte, label string) {
		gotNPC, gotCount, gotDice, gotLabel = npcID, count, dice, label
	}

	attr := item.FindItem("炼狱")
	if attr == nil {
		t.Skip("炼狱 item missing")
	}
	player := actor.NewPlayer(7206, "takew")
	ui := item.NewUserItem(attr.Index)
	if ui == nil {
		t.Fatal("new item failed")
	}
	ui.MakeIndex = 9123
	player.UseItems[0] = *actor.ToActorItem(ui)

	const content = `[@main]
TAKEW 炼狱 1
MOV D0 6
MOV D1 5
MOV D2 4
PLAYDICE 3 @roll
`
	se := NewScriptEngine()
	script, err := se.ParseScript("takew.txt", content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(player)
	ctx.NPCID = 777
	if err := se.RunScriptAt(script, ctx, "@main"); err != nil {
		t.Fatalf("run: %v", err)
	}
	if player.UseItems[0].MakeIndex != 0 || useCalls != 1 {
		t.Fatalf("TAKEW failed: slot=%d calls=%d", player.UseItems[0].MakeIndex, useCalls)
	}
	if gotNPC != 777 || gotCount != 3 || gotDice[0] != 6 || gotDice[1] != 5 || gotDice[2] != 4 || gotLabel != "@roll" {
		t.Fatalf("PLAYDICE hook: npc=%d count=%d dice=%v label=%q", gotNPC, gotCount, gotDice, gotLabel)
	}
	if !ctx.Closed {
		t.Fatal("PLAYDICE should stop current script")
	}
}
