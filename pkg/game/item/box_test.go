package item

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadBoxPoolsFromText(t *testing.T) {
	EnsureBoxCurrencyItems()
	AddItem(ItemAttr{Name: "测试宝箱", StdMode: BoxItemStdMode, Shape: 12, Weight: 1, DuraMax: 1})
	t.Cleanup(ResetBoxPools)

	dir := t.TempDir()
	path := filepath.Join(dir, "ItemBox.txt")
	content := "测试宝箱\t金币\t0\t5000\n测试宝箱\t元宝\t0\t10\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	count, err := LoadBoxPoolsFromText(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 entries, got %d", count)
	}

	pool := GetBoxPool(0)
	if len(pool.Entries) != 2 {
		t.Fatalf("expected 2 entries in pool, got %d", len(pool.Entries))
	}
	if pool.Entries[0].Name != BoxCurrencyGold || pool.Entries[0].Count != 5000 {
		t.Fatalf("unexpected entry: %+v", pool.Entries[0])
	}

	slots := RollBoxItems(pool)
	for i, slot := range slots {
		if slot == nil {
			t.Fatalf("slot %d is nil", i)
		}
		attr := GetItemByIndex(int(slot.Index))
		if attr == nil {
			t.Fatalf("slot %d item missing", i)
		}
		if CurrencyKind(attr.Name) == 0 {
			t.Fatalf("slot %d should be currency, got %s", i, attr.Name)
		}
		if slot.MakeIndex != 5000 && slot.MakeIndex != 10 {
			t.Fatalf("slot %d unexpected amount: %d", i, slot.MakeIndex)
		}
	}
}

func TestCurrencyKind(t *testing.T) {
	cases := map[string]byte{
		BoxCurrencyGold:     1,
		BoxCurrencyGameGold: 2,
		BoxCurrencyCredit:   3,
		BoxCurrencyPoint:    4,
		BoxCurrencyExp:      5,
		"木剑":                0,
	}
	for name, want := range cases {
		if got := CurrencyKind(name); got != want {
			t.Fatalf("CurrencyKind(%q) = %d, want %d", name, got, want)
		}
	}
}
