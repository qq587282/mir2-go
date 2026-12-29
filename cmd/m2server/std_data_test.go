package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/game/item"
)

func TestStdItemsFromRows(t *testing.T) {
	rows := []map[string]any{
		{
			"Idx": int64(0), "Name": "测试剑", "StdMode": int64(5), "Shape": int64(1),
			"Weight": int64(10), "Looks": int64(13000), "DuraMax": int64(40),
			"Dc": int64(3), "Dc2": int64(7), "Price": int64(900), "Descr": "数据库物品",
		},
		{"Idx": int64(1), "Name": "", "StdMode": int64(5)},
	}

	items := stdItemsFromRows(rows)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	it := items[0]
	if it.Name != "测试剑" || it.StdMode != 5 || it.Price != 900 || it.Desc != "数据库物品" {
		t.Fatalf("unexpected item: %+v", it)
	}
	// Dc=3, Dc2=7 → 低 16 位 3，高 16 位 7
	if it.DC != int32(3)|int32(7)<<16 {
		t.Fatalf("unexpected packed DC: %#x", it.DC)
	}
}

func TestMagicsFromRows(t *testing.T) {
	rows := []map[string]any{
		{
			"MagId": int64(1), "MagName": "数据库火球", "EffectType": int64(1),
			"Spell": int64(15), "Power": int64(20), "MaxPower": int64(40),
			"Job": int64(1), "Delay": int64(500), "Descr": "来自数据库",
		},
		{"MagId": int64(0), "MagName": "无效"},
	}

	list := magicsFromRows(rows)
	if len(list) != 1 {
		t.Fatalf("expected 1 magic, got %d", len(list))
	}

	magic := list[0]
	if magic.MagicID != 1 || magic.MagicName != "数据库火球" || magic.Spell != 15 || magic.DelayTime != 500 {
		t.Fatalf("unexpected magic: %+v", magic)
	}
}

func TestLoadStdItemsFromDBEmpty(t *testing.T) {
	if _, err := loadStdItemsFromDB(nil); err == nil {
		t.Fatal("nil database should fail")
	}
	if _, err := loadMagicsFromDB(nil); err == nil {
		t.Fatal("nil database should fail")
	}
}

func TestLoadDataFromDatabaseMemoryDB(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prev := database
	database = db.NewMemoryDB()
	t.Cleanup(func() { database = prev })

	if loadDataFromDatabase() {
		t.Fatal("memory db cannot provide rows, should report failure")
	}
}

func TestPackedStat(t *testing.T) {
	row := map[string]any{"Ac": int64(1), "Ac2": int64(2)}
	if got := packedStat(row, "Ac", "Ac2"); got != int32(1)|int32(2)<<16 {
		t.Fatalf("unexpected packed stat: %#x", got)
	}

	if got := packedStat(map[string]any{}, "Ac", "Ac2"); got != 0 {
		t.Fatalf("empty row should produce 0, got %#x", got)
	}
}

func TestRowHelpers(t *testing.T) {
	row := map[string]any{
		"name": "测试",
		"num":  int64(42),
		"i32":  int32(7),
		"raw":  []byte("7"),
		"text": "9",
		"none": nil,
		"f":    float64(3.9),
	}

	if got := rowString(row, "NAME"); got != "测试" {
		t.Fatalf("unexpected string: %q", got)
	}
	if got := rowInt(row, "num", 0); got != 42 {
		t.Fatalf("unexpected int: %d", got)
	}
	if got := rowInt(row, "i32", 0); got != 7 {
		t.Fatalf("unexpected int32: %d", got)
	}
	if got := rowInt(row, "raw", 0); got != 7 {
		t.Fatalf("unexpected bytes int: %d", got)
	}
	if got := rowInt(row, "text", 0); got != 9 {
		t.Fatalf("unexpected string int: %d", got)
	}
	if got := rowInt(row, "f", 0); got != 3 {
		t.Fatalf("unexpected float int: %d", got)
	}
	if got := rowInt(row, "none", 5); got != 5 {
		t.Fatalf("unexpected default: %d", got)
	}
	if got := rowInt(row, "missing", 8); got != 8 {
		t.Fatalf("unexpected missing default: %d", got)
	}
	if got := rowString(row, "missing"); got != "" {
		t.Fatalf("unexpected missing string: %q", got)
	}
}

func TestReplaceStdItemsFromDBRows(t *testing.T) {
	prev := item.GetStdItemList()
	t.Cleanup(func() { item.ReplaceStdItems(prev) })

	items := stdItemsFromRows([]map[string]any{
		{"Idx": int64(0), "Name": "替换剑", "StdMode": int64(5), "Price": int64(1)},
	})
	item.ReplaceStdItems(items)

	if got := item.FindItem("替换剑"); got == nil {
		t.Fatal("item should be replaced")
	}
}
