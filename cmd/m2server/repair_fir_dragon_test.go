package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func addFirDragon(t *testing.T, hero *actor.Hero) *item.ItemAttr {
	t.Helper()

	const name = "火龙鳞"
	attr := item.FindItem(name)
	if attr == nil {
		item.AddItem(item.ItemAttr{
			Name:    name,
			StdMode: 25,
			Shape:   0,
			Weight:  1,
			DuraMax: 100,
		})
		attr = item.FindItem(name)
	}
	if attr == nil {
		t.Fatal("fir dragon item missing")
	}

	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 7001
	ui.Dura = 100
	ui.DuraMax = 100
	hero.UseItems[protocol.U_BUJUK] = *actor.ToActorItem(ui)
	return attr
}

func TestHeroWearsFirDragon(t *testing.T) {
	player := actor.NewPlayer(9991, "master")
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	player.MyHero = hero

	if heroWearsFirDragon(hero) {
		t.Fatal("hero without scale should not pass")
	}

	addFirDragon(t, hero)
	if !heroWearsFirDragon(hero) {
		t.Fatal("hero with scale should pass")
	}
}

func TestHandleRepairFirDragon(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(9992, "master")
	player.MapName = "0"
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	player.MyHero = hero
	addFirDragon(t, hero)

	ui := item.NewUserItem(0) // 木剑
	ui.MakeIndex = 8001
	ui.Dura = 5
	ui.DuraMax = 20
	it := actor.ToActorItem(ui)
	player.BagItems = append(player.BagItems, it)

	sess, _ := newTestSession()
	handleRepairFirDragon(sess, &SessionData{Player: player}, uint16(it.MakeIndex), 2, 0, []byte("木剑"))

	if player.BagItems[0].Dura != 20 {
		t.Fatalf("item should be repaired, dura=%d", player.BagItems[0].Dura)
	}
	if hero.UseItems[protocol.U_BUJUK].Dura != 99 {
		t.Fatalf("scale dura should decrease, got %d", hero.UseItems[protocol.U_BUJUK].Dura)
	}
}

func TestHandleRepairFirDragonWithoutScale(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(9993, "master")
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	player.MyHero = hero

	ui := item.NewUserItem(0)
	ui.MakeIndex = 8002
	ui.Dura = 5
	it := actor.ToActorItem(ui)
	player.BagItems = append(player.BagItems, it)

	sess, _ := newTestSession()
	handleRepairFirDragon(sess, &SessionData{Player: player}, uint16(it.MakeIndex), 2, 0, []byte("木剑"))

	if player.BagItems[0].Dura != 5 {
		t.Fatalf("item should not be repaired without scale, dura=%d", player.BagItems[0].Dura)
	}
}

func TestHandleRepairFirDragonWrongName(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	player := actor.NewPlayer(9994, "master")
	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	player.MyHero = hero
	addFirDragon(t, hero)

	ui := item.NewUserItem(0)
	ui.MakeIndex = 8003
	ui.Dura = 5
	it := actor.ToActorItem(ui)
	player.BagItems = append(player.BagItems, it)

	sess, _ := newTestSession()
	handleRepairFirDragon(sess, &SessionData{Player: player}, uint16(it.MakeIndex), 2, 0, []byte("错误名称"))

	if player.BagItems[0].Dura != 5 {
		t.Fatal("item should not be repaired with wrong name")
	}
}
