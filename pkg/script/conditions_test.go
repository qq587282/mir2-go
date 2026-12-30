package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func runCondition(t *testing.T, player *actor.Player, script string) (bool, []string) {
	t.Helper()

	se := NewScriptEngine()
	parsed, err := se.ParseScript("cond.txt", script)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(player)
	if err := se.RunScript(parsed, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}
	return len(ctx.SayText) > 0, ctx.SayText
}

func TestConditionCheckItemW(t *testing.T) {
	item.AddItem(item.ItemAttr{Name: "条件测试剑", StdMode: 5, Shape: 1, DuraMax: 20})
	attr := item.FindItem("条件测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	player := actor.NewPlayer(85001, "wear")
	player.UseItems[protocol.U_WEAPON] = actor.TItem{MakeIndex: 1, Index: uint16(attr.Index), Dura: 20, DuraMax: 20}

	ok, _ := runCondition(t, player, "[@main]\n#IF\nCHECKITEMW 条件测试剑\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("CHECKITEMW should match equipped weapon")
	}

	ok, _ = runCondition(t, player, "[@main]\n#IF\nCHECKITEMW 不存在的武器\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("CHECKITEMW should not match unknown item")
	}
}

func TestConditionCheckBaggage(t *testing.T) {
	player := actor.NewPlayer(85002, "bag")

	ok, _ := runCondition(t, player, "[@main]\n#IF\nCHECKBAGGAGE\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("empty bag should satisfy CHECKBAGGAGE")
	}

	for i := 0; i < actor.MaxBagItems; i++ {
		player.BagItems = append(player.BagItems, &actor.TItem{MakeIndex: int32(i + 1)})
	}

	ok, _ = runCondition(t, player, "[@main]\n#IF\nCHECKBAGGAGE\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("full bag should fail CHECKBAGGAGE")
	}
}

func TestConditionCheckLuckyPoint(t *testing.T) {
	player := actor.NewPlayer(85003, "luck")
	player.AddAbility.Luck = 3

	ok, _ := runCondition(t, player, "[@main]\n#IF\nCHECKLUCKYPOINT 3\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("luck 3 should satisfy CHECKLUCKYPOINT 3")
	}

	ok, _ = runCondition(t, player, "[@main]\n#IF\nCHECKLUCKYPOINT 4\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("luck 3 should not satisfy CHECKLUCKYPOINT 4")
	}
}

func TestConditionCheckDura(t *testing.T) {
	item.AddItem(item.ItemAttr{Name: "耐久测试剑", StdMode: 5, Shape: 1, DuraMax: 40})
	attr := item.FindItem("耐久测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	player := actor.NewPlayer(85008, "dura")
	player.UseItems[protocol.U_WEAPON] = actor.TItem{MakeIndex: 2, Index: uint16(attr.Index), Dura: 15, DuraMax: 40}

	ok, _ := runCondition(t, player, "[@main]\n#IF\nCHECKDURA 耐久测试剑 10\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("dura 15 should satisfy CHECKDURA 10")
	}

	ok, _ = runCondition(t, player, "[@main]\n#IF\nCHECKDURA 耐久测试剑 20\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("dura 15 should not satisfy CHECKDURA 20")
	}
}

func TestConditionCheckHum(t *testing.T) {
	manager := actor.GetPlayerManager()
	a := actor.NewPlayer(85004, "hum_a")
	a.MapName = "0"
	a.Alive = true
	b := actor.NewPlayer(85005, "hum_b")
	b.MapName = "0"
	b.Alive = true
	manager.AddPlayer(a)
	manager.AddPlayer(b)
	t.Cleanup(func() {
		manager.DelPlayer(a.ID)
		manager.DelPlayer(b.ID)
	})

	ok, _ := runCondition(t, a, "[@main]\n#IF\nCHECKHUM 0 2\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("two players on map 0 should satisfy CHECKHUM 0 2")
	}

	ok, _ = runCondition(t, a, "[@main]\n#IF\nCHECKHUM 999 1\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("empty map should not satisfy CHECKHUM")
	}
}

func TestConditionCheckMonMap(t *testing.T) {
	manager := actor.GetMonsterManager()
	mon := actor.NewMonster(85006, "条件测试怪", 1)
	mon.MapName = "0"
	mon.Alive = true
	manager.AddMonster(mon)
	t.Cleanup(func() { manager.DelMonster(mon.ID) })

	player := actor.NewPlayer(85007, "hunter")
	player.MapName = "0"

	ok, _ := runCondition(t, player, "[@main]\n#IF\nCHECKMONMAP 0 条件测试怪 1\n#ACT\nSAY yes\n")
	if !ok {
		t.Fatal("one monster on map should satisfy CHECKMONMAP")
	}

	ok, _ = runCondition(t, player, "[@main]\n#IF\nCHECKMONMAP 0 条件测试怪 2\n#ACT\nSAY yes\n")
	if ok {
		t.Fatal("CHECKMONMAP should compare counts")
	}
}
