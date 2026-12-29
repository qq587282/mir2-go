package item

import (
	"os"
	"path/filepath"
	"testing"
)

const stdItemSample = `Name,StdMode,Shape,Weight,Looks,DuraMax,AC,MAC,DC,MC,SC,CC,Need,NeedLevel,Price,ItemType,AniCount,Desc
测试剑,5,1,10,13000,40,0,0,7,0,0,0,0,20,9000,Weapon,0,测试用武器
测试药,2,1,1,23000,1,0,0,0,0,0,0,0,0,50,Potion,0,测试用药水
`

func TestLoadStdItemsFromTextTabSeparated(t *testing.T) {
	prev := append([]ItemAttr(nil), StdItemList...)
	t.Cleanup(func() { replaceStdItems(prev) })

	sample := "Name\tStdMode\tShape\tWeight\tLooks\tDuraMax\tAC\tMAC\tDC\tMC\tSC\tCC\tNeed\tNeedLevel\tPrice\tItemType\tAniCount\tDesc\n" +
		"制表剑\t5\t1\t10\t13000\t40\t0\t0\t7\t0\t0\t0\t0\t20\t9000\tWeapon\t0\t制表符分隔\n"

	path := filepath.Join(t.TempDir(), "StdItem.txt")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := LoadStdItemsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	weapon := FindItem("制表剑")
	if weapon == nil {
		t.Fatal("tab separated weapon not found")
	}
	if weapon.StdMode != 5 || weapon.DC != 7 || weapon.Price != 9000 {
		t.Fatalf("unexpected weapon: %+v", weapon)
	}
}

func TestLoadStdItemsFromTextKeepsIdxAndDerivesType(t *testing.T) {
	prev := append([]ItemAttr(nil), StdItemList...)
	t.Cleanup(func() { replaceStdItems(prev) })

	sample := "Idx,Name,StdMode,Shape,Weight,Looks,DuraMax,AC,MAC,DC,MC,SC,CC,Need,NeedLevel,Price,AniCount,Desc\n" +
		"123,索引武器,5,1,10,13000,40,0,0,7,0,0,0,0,20,9000,0,保留索引\n"

	path := filepath.Join(t.TempDir(), "StdItem.txt")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := LoadStdItemsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	item := GetItemByIndex(123)
	if item == nil {
		t.Fatal("item index 123 should be preserved")
	}
	if item.ItemType != ItemTypeWeapon {
		t.Fatalf("weapon type should be derived, got %d", item.ItemType)
	}
}

func TestLoadStdItemsFromText(t *testing.T) {
	prev := append([]ItemAttr(nil), StdItemList...)
	t.Cleanup(func() { replaceStdItems(prev) })

	path := filepath.Join(t.TempDir(), "StdItem.txt")
	if err := os.WriteFile(path, []byte(stdItemSample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := LoadStdItemsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if GetStdItemCount() != 2 {
		t.Fatalf("expected 2 items, got %d", GetStdItemCount())
	}

	weapon := FindItem("测试剑")
	if weapon == nil {
		t.Fatal("weapon not found")
	}
	if weapon.StdMode != 5 || weapon.DC != 7 || weapon.NeedLevel != 20 || weapon.Price != 9000 {
		t.Fatalf("unexpected weapon: %+v", weapon)
	}
	if weapon.ItemType != ItemTypeWeapon {
		t.Fatalf("unexpected item type: %d", weapon.ItemType)
	}
	if weapon.Desc != "测试用武器" {
		t.Fatalf("unexpected desc: %q", weapon.Desc)
	}
	if weapon.Index != 0 {
		t.Fatalf("expected index 0, got %d", weapon.Index)
	}

	potion := GetItemByIndex(1)
	if potion == nil || potion.Name != "测试药" {
		t.Fatalf("unexpected potion: %+v", potion)
	}
	if potion.ItemType != ItemTypePotion {
		t.Fatalf("unexpected potion type: %d", potion.ItemType)
	}
}

func TestLoadStdItemsMissingFile(t *testing.T) {
	if err := LoadStdItemsFromText(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadStdItemsEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "StdItem.txt")
	if err := os.WriteFile(path, []byte("Name,StdMode\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := LoadStdItemsFromText(path); err == nil {
		t.Fatal("expected error for empty table")
	}
}

func TestParseItemType(t *testing.T) {
	cases := map[string]ItemType{
		"weapon":     ItemTypeWeapon,
		"ARMOR":      ItemTypeArmor,
		"helmet":     ItemTypeHelmet,
		"necklace":   ItemTypeNecklace,
		"ring":       ItemTypeRing,
		"bracelet":   ItemTypeBracelet,
		"belt":       ItemTypeBelt,
		"potion":     ItemTypePotion,
		"scroll":     ItemTypeScorll,
		"consumable": ItemTypeConsumable,
		"unknown":    ItemTypeConsumable,
	}

	for input, want := range cases {
		if got := parseItemType(input); got != want {
			t.Fatalf("parseItemType(%q) = %d, want %d", input, got, want)
		}
	}
}
