package main

import (
	"fmt"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/skill"
)

// stdItemColumns 对应源码 LocalDB.pas 的 "select * from StdItems order by idx"。
type stdItemColumns struct {
	Idx, Name, StdMode, Shape, Weight, AniCount, Source, Reserved, Looks, DuraMax string
}

// loadStdItemsFromDB 从数据库的 StdItems 表加载物品定义。
//
// 表结构与原服务端一致：Idx/Name/StdMode/Shape/Weight/AniCount/Source/Reserved/
// Looks/DuraMax/Ac/Ac2/Mac/Mac2/Dc/Dc2/Mc/Mc2/Sc/Sc2/Cc/Cc2/Need/NeedLevel/Price/Descr。
func loadStdItemsFromDB(database db.Database) (int, error) {
	if database == nil {
		return 0, fmt.Errorf("database not available")
	}

	rows, err := database.QueryMap("SELECT * FROM StdItems ORDER BY Idx")
	if err != nil {
		return 0, err
	}

	items := stdItemsFromRows(rows)
	if len(items) == 0 {
		return 0, fmt.Errorf("no valid items in StdItems")
	}

	item.ReplaceStdItems(items)
	return len(items), nil
}

// stdItemsFromRows 把查询结果转换为物品定义（便于单独测试）。
func stdItemsFromRows(rows []map[string]any) []item.ItemAttr {
	items := make([]item.ItemAttr, 0, len(rows))
	for idx, row := range rows {
		name := rowString(row, "Name")
		if name == "" {
			continue
		}

		itemIdx := rowInt(row, "Idx", idx)
		items = append(items, item.ItemAttr{
			Index:     itemIdx,
			Name:      name,
			StdMode:   byte(rowInt(row, "StdMode", 0)),
			Shape:     byte(rowInt(row, "Shape", 0)),
			Weight:    byte(rowInt(row, "Weight", 1)),
			AniCount:  rowInt(row, "AniCount", 0),
			Looks:     uint16(rowInt(row, "Looks", 0)),
			DuraMax:   uint16(rowInt(row, "DuraMax", 1)),
			AC:        packedStat(row, "Ac", "Ac2"),
			MAC:       packedStat(row, "Mac", "Mac2"),
			DC:        packedStat(row, "Dc", "Dc2"),
			MC:        packedStat(row, "Mc", "Mc2"),
			SC:        packedStat(row, "Sc", "Sc2"),
			CC:        packedStat(row, "Cc", "Cc2"),
			Need:      int32(rowInt(row, "Need", 0)),
			NeedLevel: int32(rowInt(row, "NeedLevel", 0)),
			Price:     int32(rowInt(row, "Price", 0)),
			Desc:      rowString(row, "Descr"),
		})
	}
	return items
}

// loadMagicsFromDB 从数据库的 Magic 表加载魔法定义。
//
// 表结构与原服务端一致：MagId/MagName/EffectType/Effect/Spell/Power/MaxPower/Job/
// NeedL1..3/L1Train..L3Train/Delay/DefSpell/DefPower/DefMaxPower/Descr。
func loadMagicsFromDB(database db.Database) (int, error) {
	if database == nil {
		return 0, fmt.Errorf("database not available")
	}

	rows, err := database.QueryMap("SELECT * FROM Magic")
	if err != nil {
		return 0, err
	}

	list := magicsFromRows(rows)
	if len(list) == 0 {
		return 0, fmt.Errorf("no valid magics in Magic table")
	}

	skill.DefaultMagicManager.ReplaceAll(list)
	return len(list), nil
}

// magicsFromRows 把查询结果转换为魔法定义（便于单独测试）。
func magicsFromRows(rows []map[string]any) []*skill.TMagic {
	list := make([]*skill.TMagic, 0, len(rows))
	for _, row := range rows {
		id := rowInt(row, "MagId", 0)
		name := rowString(row, "MagName")
		if id <= 0 || name == "" {
			continue
		}

		list = append(list, &skill.TMagic{
			MagicID:     uint16(id),
			MagicName:   name,
			EffectType:  skill.SkillEffect(rowInt(row, "EffectType", 0)),
			Effect:      uint8(rowInt(row, "Effect", 0)),
			Spell:       uint16(rowInt(row, "Spell", 0)),
			Power:       uint16(rowInt(row, "Power", 0)),
			MaxPower:    uint16(rowInt(row, "MaxPower", 0)),
			Job:         uint8(rowInt(row, "Job", 0)),
			TrainLevel:  [4]uint8{uint8(rowInt(row, "NeedL1", 0)), uint8(rowInt(row, "NeedL2", 0)), uint8(rowInt(row, "NeedL3", 0)), 0},
			MaxTrain:    [4]int32{int32(rowInt(row, "L1Train", 0)), int32(rowInt(row, "L2Train", 0)), int32(rowInt(row, "L3Train", 0)), 0},
			TrainLv:     3,
			DelayTime:   uint32(rowInt(row, "Delay", 0)),
			DefSpell:    uint8(rowInt(row, "DefSpell", 0)),
			DefPower:    uint8(rowInt(row, "DefPower", 0)),
			DefMaxPower: uint8(rowInt(row, "DefMaxPower", 0)),
			Description: rowString(row, "Descr"),
		})
	}
	return list
}

// packedStat 把源表的 min/max 两列打包成低/高 16 位。
func packedStat(row map[string]any, minCol, maxCol string) int32 {
	min := int32(rowInt(row, minCol, 0))
	max := int32(rowInt(row, maxCol, 0))
	return (min & 0xFFFF) | ((max & 0xFFFF) << 16)
}

func rowValue(row map[string]any, key string) any {
	if v, ok := row[key]; ok {
		return v
	}
	for k, v := range row {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return nil
}

func rowString(row map[string]any, key string) string {
	v := rowValue(row, key)
	switch value := v.(type) {
	case string:
		return strings.TrimSpace(value)
	case []byte:
		return strings.TrimSpace(string(value))
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(value))
	}
}

func rowInt(row map[string]any, key string, def int) int {
	v := rowValue(row, key)
	switch value := v.(type) {
	case int64:
		return int(value)
	case int32:
		return int(value)
	case int:
		return value
	case float64:
		return int(value)
	case []byte:
		n, err := strconv.Atoi(strings.TrimSpace(string(value)))
		if err != nil {
			return def
		}
		return n
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return def
		}
		return n
	case nil:
		return def
	default:
		return def
	}
}

// loadDataFromDatabase 尝试从数据库加载物品与魔法表。
func loadDataFromDatabase() bool {
	if database == nil {
		return false
	}

	ok := false

	if count, err := loadStdItemsFromDB(database); err != nil {
		logger.Info("StdItems table not available, using fallback", zap.Error(err))
	} else {
		logger.Info("StdItems loaded from database", zap.Int("count", count))
		ok = true
	}

	if count, err := loadMagicsFromDB(database); err != nil {
		logger.Info("Magic table not available, using fallback", zap.Error(err))
	} else {
		skill.DefaultMagicManager.LoadExtendedMagics()
		logger.Info("Magic loaded from database", zap.Int("count", count))
		ok = true
	}

	return ok
}
