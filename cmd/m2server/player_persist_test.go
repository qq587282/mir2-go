package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func newPersistPlayer(t *testing.T) *actor.Player {
	t.Helper()

	p := actor.NewPlayer(8101, "persisted")
	p.CharID = p.ID
	p.Level = 12
	p.Ability.Level = 12
	p.Ability.Exp = 3456
	p.Gold = 7890
	p.HP = 555
	p.MP = 222
	p.MapName = "3"
	p.X, p.Y = 120, 240
	p.Direction = 5
	p.PKPoint = 30
	p.Hair = 2

	weapon := item.NewUserItem(3)
	weapon.MakeIndex = 501
	weapon.Dura = 44
	weapon.DuraMax = 50
	p.BagItems = append(p.BagItems, actor.ToActorItem(weapon))

	armor := item.NewUserItem(10)
	armor.MakeIndex = 502
	p.UseItems[protocol.U_DRESS] = *actor.ToActorItem(armor)

	p.MagicList = append(p.MagicList, &protocol.THumMagic{MagIdx: 1, Level: 3, Key: 7})

	p.QuestFlag[1] = 9
	p.QuestFlags = map[int32]int32{42: 7}
	p.HorseType = 3
	p.BonusAbil.DC = 11
	p.BonusAbil.HP = 22
	p.BunusPoint = 5

	storage := actor.DefaultStorageManager.CreateStorage(p.ID)
	stored := item.NewUserItem(40)
	stored.MakeIndex = 503
	storage.AddItem(actor.ToActorItem(stored))
	storage.AddGold(1234)

	hero := actor.NewHero(p, "HeroOne", actor.JobWarr, actor.GenderMan)
	hero.Level = 9
	hero.HP = 321
	hero.MP = 123
	heroHair := byte(3)
	hero.Hair = heroHair
	heroBag := item.NewUserItem(1)
	heroBag.MakeIndex = 701
	hero.Bag = append(hero.Bag, actor.ToActorItem(heroBag))
	p.HeroRecord = hero
	p.HeroName = hero.Name

	t.Cleanup(func() { actor.DefaultStorageManager.DeleteStorage(p.ID) })

	return p
}

func TestPlayerSnapshotRoundTrip(t *testing.T) {
	src := newPersistPlayer(t)

	snap := buildPlayerSnapshot(src)
	if snap == nil {
		t.Fatal("snapshot should not be nil")
	}
	if len(snap.Bag) != 1 || len(snap.UseItems) != 1 || len(snap.Magics) != 1 {
		t.Fatalf("unexpected snapshot contents: %+v", snap)
	}
	if len(snap.Storage) != 1 || snap.StorageGold != 1234 {
		t.Fatalf("storage not captured: %+v", snap)
	}

	dst := actor.NewPlayer(8102, "restored")
	dst.CharID = src.CharID
	applyPlayerSnapshot(dst, snap)

	if dst.Level != 12 || dst.Ability.Exp != 3456 || dst.Gold != 7890 {
		t.Fatalf("basic stats not restored: %+v", dst.Ability)
	}
	if dst.HP != 555 || dst.MP != 222 || dst.PKPoint != 30 || dst.Hair != 2 {
		t.Fatalf("state not restored: hp=%d mp=%d pk=%d hair=%d", dst.HP, dst.MP, dst.PKPoint, dst.Hair)
	}
	if dst.QuestFlag[1] != 9 || dst.QuestFlags[42] != 7 {
		t.Fatalf("quest flags not restored: %v %v", dst.QuestFlag, dst.QuestFlags)
	}
	if dst.HorseType != 3 {
		t.Fatalf("horse type = %d, want 3", dst.HorseType)
	}
	if dst.BonusAbil.DC != 11 || dst.BonusAbil.HP != 22 || dst.BunusPoint != 5 {
		t.Fatalf("bonus ability not restored: %+v point=%d", dst.BonusAbil, dst.BunusPoint)
	}
	if dst.MapName != "3" || dst.X != 120 || dst.Y != 240 || dst.Direction != 5 {
		t.Fatalf("position not restored: %s %d %d %d", dst.MapName, dst.X, dst.Y, dst.Direction)
	}
	if len(dst.BagItems) != 1 || dst.BagItems[0].MakeIndex != 501 {
		t.Fatalf("bag not restored: %+v", dst.BagItems)
	}
	if dst.UseItems[protocol.U_DRESS].MakeIndex != 502 {
		t.Fatalf("equipment not restored: %+v", dst.UseItems[protocol.U_DRESS])
	}
	if dst.HeroRecord == nil || dst.HeroRecord.Name != "HeroOne" || dst.HeroRecord.Level != 9 || dst.HeroRecord.HP != 321 {
		t.Fatalf("hero not restored: %+v", dst.HeroRecord)
	}
	if len(dst.HeroRecord.Bag) != 1 || dst.HeroRecord.Bag[0].MakeIndex != 701 {
		t.Fatalf("hero bag not restored: %+v", dst.HeroRecord.Bag)
	}
	if len(dst.MagicList) != 1 || dst.MagicList[0].MagIdx != 1 || dst.MagicList[0].Level != 3 {
		t.Fatalf("magics not restored: %+v", dst.MagicList)
	}

	storage := actor.DefaultStorageManager.GetStorage(dst.CharID)
	if storage == nil || storage.GetItemCount() != 1 || storage.GetGold() != 1234 {
		t.Fatalf("storage not restored: %+v", storage)
	}
}

func TestPlayerSnapshotDBRoundTrip(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	mem, err := db.NewDatabase(db.DBConfig{Type: "memory"})
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}

	prevDB := database
	database = mem
	t.Cleanup(func() { database = prevDB })

	char := &db.Character{Name: "persisted", Job: actor.JobWarr, Level: 1, MapName: "0", X: 10, Y: 10}
	if err := database.CreateCharacter(char); err != nil {
		t.Fatalf("create character: %v", err)
	}

	src := newPersistPlayer(t)
	if err := savePlayerSnapshot(src); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}

	dst := actor.NewPlayer(8103, "persisted")
	if !loadPlayerSnapshot(dst) {
		t.Fatal("load snapshot failed")
	}

	if dst.Level != 12 || dst.Gold != 7890 || len(dst.BagItems) != 1 {
		t.Fatalf("unexpected restored player: level=%d gold=%d bag=%d", dst.Level, dst.Gold, len(dst.BagItems))
	}
}

func TestPlayerSnapshotWithoutDatabase(t *testing.T) {
	prevDB := database
	database = nil
	t.Cleanup(func() { database = prevDB })

	player := actor.NewPlayer(8104, "nodb")
	if savePlayerSnapshot(player) != nil {
		t.Fatal("save without db should be a no-op")
	}
	if loadPlayerSnapshot(player) {
		t.Fatal("load without db should fail")
	}
}
