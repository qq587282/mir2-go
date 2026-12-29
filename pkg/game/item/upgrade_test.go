package item

import (
	"testing"

	"github.com/mir2go/mir2/pkg/protocol"
)

func packed(lo, hi int32) int32 {
	return (lo & 0xFFFF) | ((hi & 0xFFFF) << 16)
}

func TestGetNewValue(t *testing.T) {
	if got := GetNewValue(10, 5, UpgradeAdd); got != 15 {
		t.Fatalf("add: expected 15, got %d", got)
	}
	if got := GetNewValue(10, 5, UpgradeSub); got != 5 {
		t.Fatalf("sub: expected 5, got %d", got)
	}
	if got := GetNewValue(10, 5, UpgradeSet); got != 5 {
		t.Fatalf("set: expected 5, got %d", got)
	}
	if got := GetNewValue(3, 5, UpgradeSub); got != 0 {
		t.Fatalf("sub floor: expected 0, got %d", got)
	}
	if got := GetNewValue(250, 10, UpgradeAdd); got != 255 {
		t.Fatalf("add cap: expected 255, got %d", got)
	}
	if got := GetNewValue(0, 300, UpgradeSet); got != 255 {
		t.Fatalf("set cap: expected 255, got %d", got)
	}
}

func TestUpgradeItemValueWeapon(t *testing.T) {
	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index)}

	std := &protocol.TStdItem{DC: packed(2, 4), MC: packed(1, 3), SC: packed(0, 2)}

	UpgradeItemValue(ui, std, UpgradeAdd)

	if ui.Value[0] != 4 || ui.Value[1] != 3 || ui.Value[2] != 2 {
		t.Fatalf("unexpected max values: %v", ui.Value[:3])
	}
	if ui.AddValue[7] != 2 || ui.AddValue[8] != 1 || ui.AddValue[9] != 0 {
		t.Fatalf("unexpected min values: %v", ui.AddValue[7:10])
	}

	UpgradeItemValue(ui, std, UpgradeSub)
	if ui.Value[0] != 0 || ui.AddValue[7] != 0 {
		t.Fatalf("subtract failed: %v / %v", ui.Value[:3], ui.AddValue[7:10])
	}
}

func TestUpgradeItemValueArmor(t *testing.T) {
	attr := GetItemByIndex(10)
	ui := &TUserItem{Index: uint16(attr.Index)}

	std := &protocol.TStdItem{AC: packed(1, 3), MAC: packed(2, 4)}
	UpgradeItemValue(ui, std, UpgradeSet)

	if ui.Value[0] != 3 || ui.Value[1] != 4 {
		t.Fatalf("unexpected max values: %v", ui.Value[:2])
	}
	if ui.AddValue[7] != 1 || ui.AddValue[8] != 2 {
		t.Fatalf("unexpected min values: %v", ui.AddValue[7:9])
	}
}

func TestUpgradeItemValueAccessory(t *testing.T) {
	attr := GetItemByIndex(26) // 古铜戒指 StdMode 22
	ui := &TUserItem{Index: uint16(attr.Index)}

	std := &protocol.TStdItem{DC: packed(1, 5), MC: packed(1, 5), SC: packed(1, 5)}
	UpgradeItemValue(ui, std, UpgradeAdd)

	if ui.Value[2] != 5 || ui.Value[3] != 5 || ui.Value[4] != 5 {
		t.Fatalf("unexpected accessory values: %v", ui.Value[2:5])
	}
}

func TestUpgradeItemValueIgnoresUnknownItem(t *testing.T) {
	ui := &TUserItem{Index: 9999}
	std := &protocol.TStdItem{DC: packed(1, 1)}

	UpgradeItemValue(ui, std, UpgradeAdd)

	if ui.Value[0] != 0 {
		t.Fatal("unknown item should be ignored")
	}
}

func TestUpgradeItemValueXWeapon(t *testing.T) {
	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index)}

	UpgradeItemValueX(ui, 7, 5, UpgradeAdd)
	if ui.Value[0] != 5 {
		t.Fatalf("stat 7 should target btValue[0], got %d", ui.Value[0])
	}

	UpgradeItemValueX(ui, 3, 2, UpgradeAdd)
	if ui.AddValue[8] != 2 {
		t.Fatalf("stat 3 should target AddValue[8], got %d", ui.AddValue[8])
	}

	UpgradeItemValueX(ui, 9, 4, UpgradeAdd)
	if ui.Value[2] != 4 {
		t.Fatalf("stat 9 should target btValue[2], got %d", ui.Value[2])
	}
}

func TestUpgradeItemValueXOutOfRange(t *testing.T) {
	attr := GetItemByIndex(3)
	ui := &TUserItem{Index: uint16(attr.Index)}

	UpgradeItemValueX(ui, 200, 5, UpgradeAdd)

	for _, v := range ui.Value {
		if v != 0 {
			t.Fatal("out of range stat should not modify values")
		}
	}
}
