package main

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

type itemSnapshot struct {
	MakeIndex int32    `json:"make_index"`
	Index     uint16   `json:"index"`
	Dura      uint16   `json:"dura"`
	DuraMax   uint16   `json:"dura_max"`
	Value     [14]byte `json:"value"`
	AddValue  [14]byte `json:"add_value"`
	AddPoint  [14]byte `json:"add_point"`
	AddValue2 [14]byte `json:"add_value2"`
	MaxDate   float64  `json:"max_date"`
}

type magicSnapshot struct {
	MagIdx uint16 `json:"mag_idx"`
	Level  uint8  `json:"level"`
	Key    uint8  `json:"key"`
}

type heroSnapshot struct {
	Name      string          `json:"name"`
	Job       int             `json:"job"`
	Gender    int             `json:"gender"`
	Hair      byte            `json:"hair"`
	Level     int32           `json:"level"`
	Exp       uint32          `json:"exp"`
	HP        int32           `json:"hp"`
	MP        int32           `json:"mp"`
	MapName   string          `json:"map_name"`
	X         int             `json:"x"`
	Y         int             `json:"y"`
	Direction byte            `json:"direction"`
	Bag       []itemSnapshot  `json:"bag"`
	UseItems  []itemSnapshot  `json:"use_items"`
	Magics    []magicSnapshot `json:"magics"`
}

type playerSnapshot struct {
	Level       int32                  `json:"level"`
	Exp         uint32                 `json:"exp"`
	Gold        int32                  `json:"gold"`
	HP          int32                  `json:"hp"`
	MP          int32                  `json:"mp"`
	MapName     string                 `json:"map_name"`
	X           int                    `json:"x"`
	Y           int                    `json:"y"`
	Direction   byte                   `json:"direction"`
	PKPoint     int32                  `json:"pk_point"`
	Hair        byte                   `json:"hair"`
	HorseType   byte                   `json:"horse_type"`
	BonusAbil   protocol.TNakedAbility `json:"bonus_abil"`
	BonusPoint  int32                  `json:"bonus_point"`
	Bag         []itemSnapshot         `json:"bag"`
	UseItems    []itemSnapshot         `json:"use_items"`
	Magics      []magicSnapshot        `json:"magics"`
	Storage     []itemSnapshot         `json:"storage"`
	StorageGold int32                  `json:"storage_gold"`
	QuestFlag   [16]byte               `json:"quest_flag"`
	QuestFlags  map[int32]int32        `json:"quest_flags"`
	HeroName    string                 `json:"hero_name"`
	Hero        *heroSnapshot          `json:"hero"`
	SpouseName  string                 `json:"spouse_name"`
	MarryCount  int                    `json:"marry_count"`
	Divorced    bool                   `json:"divorced"`
	GamePoint   int32                  `json:"game_point"`
	GameGold    int32                  `json:"game_gold"`
	CreditPoint int32                  `json:"credit_point"`
}

func toItemSnapshot(it *actor.TItem) itemSnapshot {
	if it == nil {
		return itemSnapshot{}
	}
	return itemSnapshot{
		MakeIndex: it.MakeIndex,
		Index:     it.Index,
		Dura:      it.Dura,
		DuraMax:   it.DuraMax,
		Value:     it.Value,
		AddValue:  it.AddValue,
		AddPoint:  it.AddPoint,
		AddValue2: it.AddValue2,
		MaxDate:   it.MaxDate,
	}
}

func fromItemSnapshot(s itemSnapshot) *actor.TItem {
	if s.Index == 0 && s.MakeIndex == 0 {
		return nil
	}
	it := &actor.TItem{
		MakeIndex: s.MakeIndex,
		Index:     s.Index,
		Dura:      s.Dura,
		DuraMax:   s.DuraMax,
		Value:     s.Value,
		AddValue:  s.AddValue,
		AddPoint:  s.AddPoint,
		AddValue2: s.AddValue2,
		MaxDate:   s.MaxDate,
	}
	return it
}

func buildPlayerSnapshot(player *actor.Player) *playerSnapshot {
	if player == nil {
		return nil
	}

	snap := &playerSnapshot{
		Level:       player.Level,
		Exp:         player.Ability.Exp,
		Gold:        player.Gold,
		HP:          player.HP,
		MP:          player.MP,
		MapName:     player.MapName,
		X:           player.X,
		Y:           player.Y,
		Direction:   player.Direction,
		PKPoint:     player.PKPoint,
		Hair:        player.Hair,
		HorseType:   player.HorseType,
		BonusAbil:   player.BonusAbil,
		BonusPoint:  player.BunusPoint,
		QuestFlag:   player.QuestFlag,
		QuestFlags:  player.QuestFlags,
		Bag:         make([]itemSnapshot, 0, len(player.BagItems)),
		UseItems:    make([]itemSnapshot, 0, len(player.UseItems)),
		Magics:      make([]magicSnapshot, 0, len(player.MagicList)),
		Storage:     make([]itemSnapshot, 0),
		StorageGold: 0,
		SpouseName:  player.SpouseName,
		MarryCount:  player.MarryCount,
		Divorced:    player.Divorced,
		GamePoint:   player.GamePoint,
		GameGold:    player.GameGold,
		CreditPoint: player.CreditPoint,
	}

	for _, it := range player.BagItems {
		if it == nil {
			continue
		}
		snap.Bag = append(snap.Bag, toItemSnapshot(it))
	}

	for i := range player.UseItems {
		if player.UseItems[i].MakeIndex == 0 {
			continue
		}
		snap.UseItems = append(snap.UseItems, toItemSnapshot(&player.UseItems[i]))
	}

	for _, m := range player.MagicList {
		if m == nil {
			continue
		}
		snap.Magics = append(snap.Magics, magicSnapshot{MagIdx: m.MagIdx, Level: m.Level, Key: m.Key})
	}

	if storage := actor.DefaultStorageManager.GetStorage(player.CharID); storage != nil {
		for _, it := range storage.GetAllItems() {
			snap.Storage = append(snap.Storage, toItemSnapshot(it))
		}
		snap.StorageGold = storage.GetGold()
	}

	hero := player.HeroRecord
	if hero == nil {
		hero = player.MyHero
	}
	if hero != nil {
		snap.HeroName = hero.Name
		snap.Hero = buildHeroSnapshot(hero)
	}

	return snap
}

func buildHeroSnapshot(hero *actor.Hero) *heroSnapshot {
	if hero == nil {
		return nil
	}
	snap := &heroSnapshot{
		Name:      hero.Name,
		Job:       int(hero.HeroJob),
		Gender:    int(hero.HeroGender),
		Hair:      hero.Hair,
		Level:     hero.Level,
		Exp:       hero.Exp,
		HP:        hero.HP,
		MP:        hero.MP,
		MapName:   hero.MapName,
		X:         hero.X,
		Y:         hero.Y,
		Direction: hero.Direction,
		Bag:       make([]itemSnapshot, 0, len(hero.Bag)),
		UseItems:  make([]itemSnapshot, 0),
		Magics:    make([]magicSnapshot, 0, len(hero.MagicList)),
	}
	for _, it := range hero.Bag {
		if it == nil {
			continue
		}
		snap.Bag = append(snap.Bag, toItemSnapshot(it))
	}
	for i := range hero.UseItems {
		if hero.UseItems[i].MakeIndex == 0 {
			continue
		}
		snap.UseItems = append(snap.UseItems, toItemSnapshot(&hero.UseItems[i]))
	}
	for _, m := range hero.MagicList {
		if m == nil {
			continue
		}
		snap.Magics = append(snap.Magics, magicSnapshot{MagIdx: m.MagIdx, Level: m.Level, Key: m.Key})
	}
	return snap
}

func applyPlayerSnapshot(player *actor.Player, snap *playerSnapshot) {
	if player == nil || snap == nil {
		return
	}

	player.Level = snap.Level
	player.Ability.Level = snap.Level
	player.Ability.Exp = snap.Exp
	player.Gold = snap.Gold
	player.HP = snap.HP
	player.MP = snap.MP
	player.PKPoint = snap.PKPoint
	player.HorseType = snap.HorseType
	player.BonusAbil = snap.BonusAbil
	player.BunusPoint = snap.BonusPoint
	player.QuestFlag = snap.QuestFlag
	player.QuestFlags = snap.QuestFlags
	player.SpouseName = snap.SpouseName
	player.MarryCount = snap.MarryCount
	player.Divorced = snap.Divorced
	player.GamePoint = snap.GamePoint
	player.GameGold = snap.GameGold
	player.CreditPoint = snap.CreditPoint
	if snap.Hair != 0 {
		player.Hair = snap.Hair
	}
	if snap.MapName != "" {
		player.MapName = snap.MapName
		player.X = snap.X
		player.Y = snap.Y
		player.Direction = snap.Direction
	}

	player.BagItems = make(actor.TBagItems, 0, len(snap.Bag))
	for _, s := range snap.Bag {
		if it := fromItemSnapshot(s); it != nil {
			player.BagItems = append(player.BagItems, it)
		}
	}

	for i := range player.UseItems {
		player.UseItems[i] = actor.TItem{}
	}
	for _, s := range snap.UseItems {
		it := fromItemSnapshot(s)
		if it == nil || s.Index == 0 {
			continue
		}
		attr := itemAttrByIndex(int(s.Index))
		if attr == nil {
			continue
		}
		slot := equipmentSlot(attr)
		if slot >= 0 && slot <= int(protocol.U_CHARM) {
			player.UseItems[slot] = *it
		}
	}

	player.MagicList = make([]*protocol.THumMagic, 0, len(snap.Magics))
	for _, s := range snap.Magics {
		player.MagicList = append(player.MagicList, &protocol.THumMagic{
			MagIdx: s.MagIdx,
			Level:  s.Level,
			Key:    s.Key,
		})
	}

	actor.DefaultStorageManager.DeleteStorage(player.CharID)
	if len(snap.Storage) > 0 || snap.StorageGold > 0 {
		storage := actor.DefaultStorageManager.CreateStorage(player.CharID)
		for _, s := range snap.Storage {
			if it := fromItemSnapshot(s); it != nil {
				storage.AddItem(it)
			}
		}
		if snap.StorageGold > 0 {
			storage.AddGold(snap.StorageGold)
		}
	}

	if snap.Hero != nil {
		hero := actor.NewHero(player, snap.Hero.Name, actor.Job(snap.Hero.Job), actor.Gender(snap.Hero.Gender))
		hero.Level = snap.Hero.Level
		hero.Exp = snap.Hero.Exp
		hero.HP = snap.Hero.HP
		hero.MP = snap.Hero.MP
		hero.Hair = snap.Hero.Hair
		if snap.Hero.MapName != "" {
			hero.MapName = snap.Hero.MapName
			hero.X = snap.Hero.X
			hero.Y = snap.Hero.Y
			hero.Direction = snap.Hero.Direction
		} else {
			hero.MapName = player.MapName
			hero.X = player.X
			hero.Y = player.Y
		}
		hero.HomeX = hero.X
		hero.HomeY = hero.Y
		for _, s := range snap.Hero.Bag {
			if it := fromItemSnapshot(s); it != nil {
				hero.Bag = append(hero.Bag, it)
			}
		}
		for _, s := range snap.Hero.UseItems {
			it := fromItemSnapshot(s)
			if it == nil {
				continue
			}
			attr := itemAttrByIndex(int(s.Index))
			if attr == nil {
				continue
			}
			slot := equipmentSlot(attr)
			if slot >= 0 && slot <= int(protocol.U_CHARM) {
				hero.UseItems[slot] = *it
			}
		}
		for _, s := range snap.Hero.Magics {
			hero.MagicList = append(hero.MagicList, &protocol.THumMagic{
				MagIdx: s.MagIdx,
				Level:  s.Level,
				Key:    s.Key,
			})
		}
		player.HeroRecord = hero
		player.HeroName = snap.Hero.Name
	} else if snap.HeroName != "" {
		player.HeroName = snap.HeroName
	}

	player.RecalculateAbility()
}

func itemAttrByIndex(index int) *item.ItemAttr {
	return item.GetItemByIndex(index)
}

func equipmentSlot(attr *item.ItemAttr) int {
	switch attr.ItemType {
	case item.ItemTypeWeapon:
		return protocol.U_WEAPON
	case item.ItemTypeArmor:
		return protocol.U_DRESS
	case item.ItemTypeHelmet:
		return protocol.U_HELMET
	case item.ItemTypeNecklace:
		return protocol.U_NECKLACE
	case item.ItemTypeBelt:
		return protocol.U_BELT
	case item.ItemTypeRing:
		return protocol.U_RINGL
	case item.ItemTypeBracelet:
		return protocol.U_ARMRINGL
	}
	return -1
}

// savePlayerSnapshot 把角色完整数据写入 PlayerData 二进制字段。
func savePlayerSnapshot(player *actor.Player) error {
	if database == nil || player == nil {
		return nil
	}

	char, err := database.GetCharacterByName(player.Name)
	if err != nil || char == nil {
		return fmt.Errorf("character not found: %s", player.Name)
	}

	data, err := json.Marshal(buildPlayerSnapshot(player))
	if err != nil {
		return fmt.Errorf("marshal player snapshot: %w", err)
	}

	if err := database.SavePlayerData(char.CharID, data); err != nil {
		return fmt.Errorf("save player data: %w", err)
	}
	return nil
}

// loadPlayerSnapshot 读取角色完整数据并应用到玩家对象。
func loadPlayerSnapshot(player *actor.Player) bool {
	if database == nil || player == nil {
		return false
	}

	char, err := database.GetCharacterByName(player.Name)
	if err != nil || char == nil {
		return false
	}

	data, err := database.LoadPlayerData(char.CharID)
	if err != nil || len(data) == 0 {
		return false
	}

	var snap playerSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		logger.Warn("Failed to decode player snapshot", zap.String("player", player.Name), zap.Error(err))
		return false
	}

	applyPlayerSnapshot(player, &snap)
	return true
}
