package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupHeroBagTest(t *testing.T) (*actor.Player, *actor.Hero, *SessionData) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(9701, "master")
	player.MapName = "0"
	player.X, player.Y = 10, 10

	hero := actor.NewHero(player, "hero", actor.JobWarr, actor.GenderMan)
	hero.MapName = "0"
	hero.X, hero.Y = 11, 10
	hero.ID = 9702
	player.MyHero = hero

	sd := &SessionData{Player: player, Session: sess}
	return player, hero, sd
}

func addHeroBagItem(t *testing.T, hero *actor.Hero, makeIndex int32, itemIndex int) *actor.TItem {
	t.Helper()

	ui := item.NewUserItem(itemIndex)
	if ui == nil {
		t.Fatalf("item %d missing", itemIndex)
	}
	ui.MakeIndex = makeIndex
	it := actor.ToActorItem(ui)
	hero.HeroAddItem(it)
	return it
}

func TestHeroBagOperations(t *testing.T) {
	_, hero, _ := setupHeroBagTest(t)

	addHeroBagItem(t, hero, 1, 40)
	if hero.HeroBagItemCount() != 1 {
		t.Fatalf("expected 1 item, got %d", hero.HeroBagItemCount())
	}

	it := hero.HeroFindItem(1)
	if it == nil {
		t.Fatal("item should be found")
	}

	if hero.HeroDelItem(1) == nil {
		t.Fatal("item should be removed")
	}
	if hero.HeroBagItemCount() != 0 {
		t.Fatal("bag should be empty")
	}
}

func TestHeroTakeOnAndOff(t *testing.T) {
	_, hero, _ := setupHeroBagTest(t)

	// 木剑 → 武器位
	addHeroBagItem(t, hero, 2, 0)
	if !hero.HeroTakeOn(0) {
		t.Fatal("take on should succeed")
	}
	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 2 {
		t.Fatalf("weapon slot not equipped: %+v", hero.UseItems[protocol.U_WEAPON])
	}

	if !hero.HeroTakeOff(protocol.U_WEAPON) {
		t.Fatal("take off should succeed")
	}
	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 0 {
		t.Fatal("weapon slot should be empty")
	}
	if hero.HeroBagItemCount() != 1 {
		t.Fatalf("item should return to bag, got %d", hero.HeroBagItemCount())
	}
}

func TestHeroEat(t *testing.T) {
	_, hero, _ := setupHeroBagTest(t)

	hero.HP = 50
	addHeroBagItem(t, hero, 3, 40) // 金创药(小)

	if !hero.HeroEat(0) {
		t.Fatal("eat should succeed")
	}
	if hero.HP <= 50 {
		t.Fatalf("hero should be healed, hp=%d", hero.HP)
	}
	if hero.HeroBagItemCount() != 0 {
		t.Fatal("potion should be consumed")
	}
}

func TestHeroBagTransfer(t *testing.T) {
	player, hero, sd := setupHeroBagTest(t)

	ui := item.NewUserItem(40)
	ui.MakeIndex = 5
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))

	handleMasterBagToHeroBag(sd.Session, sd, 5, 0, nil)

	if len(player.BagItems) != 0 {
		t.Fatalf("master bag should be empty, got %d", len(player.BagItems))
	}
	if hero.HeroBagItemCount() != 1 {
		t.Fatalf("hero bag should have 1 item, got %d", hero.HeroBagItemCount())
	}

	handleHeroBagToMasterBag(sd.Session, sd, 5, 0, nil)

	if len(player.BagItems) != 1 {
		t.Fatalf("master bag should have item back, got %d", len(player.BagItems))
	}
	if hero.HeroBagItemCount() != 0 {
		t.Fatalf("hero bag should be empty, got %d", hero.HeroBagItemCount())
	}
}

func TestHeroTakeOnFromMaster(t *testing.T) {
	player, hero, sd := setupHeroBagTest(t)

	ui := item.NewUserItem(0) // 木剑
	ui.MakeIndex = 6
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))

	handleHeroTakeOnFromMaster(sd.Session, sd, 6, 0, nil)

	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 6 {
		t.Fatalf("hero should equip the weapon: %+v", hero.UseItems[protocol.U_WEAPON])
	}
	if len(player.BagItems) != 0 {
		t.Fatal("master bag should be empty")
	}

	handleHeroTakeOffToMaster(sd.Session, sd, 6, protocol.U_WEAPON, nil)

	if len(player.BagItems) != 1 {
		t.Fatal("weapon should return to master bag")
	}
	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 0 {
		t.Fatal("hero weapon slot should be empty")
	}
}

func TestHeroClientActionsByMakeIndex(t *testing.T) {
	_, hero, sd := setupHeroBagTest(t)

	hero.HP = 50
	addHeroBagItem(t, hero, 444, 40) // 金创药(小)，先占下标 0
	addHeroBagItem(t, hero, 555, 0)  // 木剑，下标 1

	handleHeroEat(sd.Session, sd, 444, 0, nil)
	if hero.HP <= 50 {
		t.Fatalf("hero should be healed by makeIndex, hp=%d", hero.HP)
	}
	if hero.HeroBagItemCount() != 1 {
		t.Fatalf("only potion should be consumed, got %d", hero.HeroBagItemCount())
	}

	handleHeroTakeOn(sd.Session, sd, 555, protocol.U_WEAPON)
	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 555 {
		t.Fatalf("hero should equip weapon by makeIndex: %+v", hero.UseItems[protocol.U_WEAPON])
	}
	if hero.HeroBagItemCount() != 0 {
		t.Fatalf("hero bag should be empty, got %d", hero.HeroBagItemCount())
	}

	handleHeroTakeOff(sd.Session, sd, 555, protocol.U_WEAPON)
	if hero.UseItems[protocol.U_WEAPON].MakeIndex != 0 {
		t.Fatal("hero weapon should be unequipped")
	}
	if hero.HeroBagItemCount() != 1 || hero.Bag[0].MakeIndex != 555 {
		t.Fatalf("weapon should return to hero bag: %+v", hero.Bag)
	}
}

func TestHeroDropByMakeIndex(t *testing.T) {
	player, hero, sd := setupHeroBagTest(t)
	player.MapName = "0"
	player.X, player.Y = 10, 10

	addHeroBagItem(t, hero, 777, 40)
	addHeroBagItem(t, hero, 888, 40)

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })
	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	handleHeroDropItem(sd.Session, sd, 777, 0, nil)
	t.Cleanup(func() {
		for id, drop := range item.DefaultItemManager.Items {
			if drop != nil && drop.MapName == "0" {
				item.DefaultItemManager.DelItem(id)
			}
		}
	})

	if hero.HeroBagItemCount() != 1 || hero.Bag[0].MakeIndex != 888 {
		t.Fatalf("only makeIndex 777 should be dropped, bag=%+v", hero.Bag)
	}
}

func TestQueryHeroBagWithoutHero(t *testing.T) {
	sess, _ := newTestSession()
	player := actor.NewPlayer(9703, "master")
	sd := &SessionData{Player: player, Session: sess}

	handleQueryHeroBag(sess, sd)

	if len(receivePackets(sess.SendChan)) != 0 {
		t.Fatal("should not send anything without hero")
	}
}
