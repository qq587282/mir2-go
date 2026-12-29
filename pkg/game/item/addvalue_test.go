package item

import (
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func TestCalcAddValueWeapon(t *testing.T) {
	attr := GetItemByIndex(3) // 炼狱 DC 5
	if attr == nil {
		t.Fatal("item missing")
	}

	ui := &TUserItem{Index: uint16(attr.Index), Dura: 50, DuraMax: 50}
	ui.Value[0] = 3    // DC max
	ui.Value[5] = 2    // AC max
	ui.AddValue[7] = 1 // DC min

	bonus := CalcAddValue(ui, attr)
	if !bonus.Applied {
		t.Fatal("weapon bonus should apply")
	}

	wantDC := int32(6) | int32(3)<<16
	if bonus.DC != wantDC {
		t.Fatalf("DC mismatch: got %#x want %#x", bonus.DC, wantDC)
	}
	if bonus.AC != int32(2)<<16 {
		t.Fatalf("AC mismatch: got %#x", bonus.AC)
	}
}

func TestCalcAddValueArmor(t *testing.T) {
	attr := GetItemByIndex(10) // 布衣(男) AC 1
	if attr == nil {
		t.Fatal("item missing")
	}

	ui := &TUserItem{Index: uint16(attr.Index)}
	ui.Value[0] = 4 // AC max
	ui.Value[2] = 3 // DC max

	bonus := CalcAddValue(ui, attr)
	if bonus.AC != int32(1)|int32(4)<<16 {
		t.Fatalf("AC mismatch: %#x", bonus.AC)
	}
	if bonus.DC != int32(3)<<16 {
		t.Fatalf("DC mismatch: %#x", bonus.DC)
	}
}

func TestCalcAddValueAccessoryRequirement(t *testing.T) {
	attr := GetItemByIndex(26) // 古铜戒指
	if attr == nil {
		t.Fatal("item missing")
	}

	ui := &TUserItem{Index: uint16(attr.Index)}
	ui.Value[5] = 6
	ui.Value[6] = 30

	bonus := CalcAddValue(ui, attr)
	if bonus.Need != 6 || bonus.NeedLevel != 30 {
		t.Fatalf("unexpected requirement: need=%d level=%d", bonus.Need, bonus.NeedLevel)
	}
}

func TestCalcAddValueHolySource(t *testing.T) {
	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index)}
	ui.Value[7] = 2

	bonus := CalcAddValue(ui, attr)
	if bonus.Source != 1 {
		t.Fatalf("expected source 1, got %d", bonus.Source)
	}
}

func TestCalcAddValueUnaffectedItem(t *testing.T) {
	attr := GetItemByIndex(40) // 金创药
	if attr == nil {
		t.Fatal("item missing")
	}

	ui := &TUserItem{Index: uint16(attr.Index)}
	if bonus := CalcAddValue(ui, attr); bonus.Applied {
		t.Fatal("potion should not get add values")
	}
}

func TestMakeStdItem(t *testing.T) {
	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index), Dura: 40, DuraMax: 50}
	ui.Value[0] = 2
	ui.MaxDate = 45000.5

	std := MakeStdItem(attr, ui)

	if protocol.PascalString(std.Name[:]) != "炼狱" {
		t.Fatalf("unexpected name: %q", protocol.PascalString(std.Name[:]))
	}
	if std.Price != attr.Price {
		t.Fatalf("price mismatch")
	}
	if std.MaxDate != 45000.5 {
		t.Fatalf("MaxDate not copied: %v", std.MaxDate)
	}
	if std.DC != int32(5)|int32(2)<<16 {
		t.Fatalf("DC mismatch: %#x", std.DC)
	}
}

func TestMakeStdItemWithoutUserItem(t *testing.T) {
	attr := GetItemByIndex(3)
	std := MakeStdItem(attr, nil)
	if std.DC != attr.DC {
		t.Fatalf("expected base DC %d, got %d", attr.DC, std.DC)
	}
}

func TestRandomUpgradeWeaponProducesValues(t *testing.T) {
	cfg := DefaultRandomUpgradeConfig()
	cfg.WeaponDCAddValueMaxLimit = 1
	cfg.WeaponDCAddValueRate = 1
	cfg.WeaponDCAddRate = 1
	SetRandomUpgradeConfig(cfg)
	defer SetRandomUpgradeConfig(DefaultRandomUpgradeConfig())

	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index), Dura: 50, DuraMax: 50}

	RandomUpgrade(ui, attr)

	if ui.Value[0] == 0 {
		t.Fatal("expected DC add value to be generated")
	}

	for i := 0; i < 100 && ui.DuraMax <= 50; i++ {
		RandomUpgrade(ui, attr)
	}
	if ui.DuraMax <= 50 {
		t.Fatalf("durability should increase, got %d", ui.DuraMax)
	}
}

func TestRandomUpgradeIgnoresOtherItems(t *testing.T) {
	attr := GetItemByIndex(40) // 药水
	ui := &TUserItem{Index: uint16(attr.Index)}

	RandomUpgrade(ui, attr)

	for _, v := range ui.Value {
		if v != 0 {
			t.Fatalf("potion should not get random values: %v", ui.Value)
		}
	}
}

func TestGetRandomRangeBounds(t *testing.T) {
	if got := getRandomRange(0, 10); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := getRandomRange(10, 0); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := getRandomRange(1000, 1); got != 1000 {
		t.Fatalf("rate 1 should always hit, got %d", got)
	}
}
