package item

import (
	"os"
	"path/filepath"
	"testing"
)

const groupItemsSample = `; GroupItems.txt
[0]
FLD_DRESSNAME=布衣(男)
FLD_WEAPONNAME=木剑
FLD_HINTMSG=测试套装
FLD_RATE1=10
FLD_RATE5=20
FLD_FLAG1=1
FLD_FLAG5=true

[1]
FLD_WEAPONNAME=铁剑
FLD_RATE2=50
`

func writeSample(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "GroupItems.txt")
	if err := os.WriteFile(path, []byte(groupItemsSample), 0o644); err != nil {
		t.Fatalf("write sample: %v", err)
	}
	return path
}

func TestGroupItemsLoadFromFile(t *testing.T) {
	groups := NewGroupItems()

	if err := groups.LoadFromFile(writeSample(t)); err != nil {
		t.Fatalf("load: %v", err)
	}

	if groups.Count() != 2 {
		t.Fatalf("expected 2 groups, got %d", groups.Count())
	}

	first := groups.Items()[0]
	if first.MemberCount() != 2 {
		t.Fatalf("expected 2 members, got %d", first.MemberCount())
	}
	if first.Rate[GroupRateMaxHP] != 10 || first.Rate[GroupRateDC] != 20 {
		t.Fatalf("unexpected rates: %+v", first.Rate)
	}
	if !first.Flag[GroupFlagParalysis] || !first.Flag[GroupFlagMuscleRing] {
		t.Fatalf("unexpected flags: %+v", first.Flag)
	}
	if first.HintMsg != "测试套装" {
		t.Fatalf("unexpected hint: %q", first.HintMsg)
	}

	if !first.IsMember("木剑") || first.IsMember("铁剑") {
		t.Fatal("IsMember mismatch")
	}
}

func TestGroupItemsLoadMissingFile(t *testing.T) {
	groups := NewGroupItems()
	if err := groups.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestGroupItemsMatch(t *testing.T) {
	groups := NewGroupItems()
	if err := groups.LoadFromFile(writeSample(t)); err != nil {
		t.Fatalf("load: %v", err)
	}

	weapon := GetItemByIndex(0)
	dress := GetItemByIndex(10)
	if weapon == nil || dress == nil {
		t.Fatal("sample items missing")
	}

	var full [UseItemCount]uint16
	var occupied [UseItemCount]bool
	full[0] = uint16(dress.Index)
	full[1] = uint16(weapon.Index)
	occupied[0] = true
	occupied[1] = true

	matched := groups.Match(full, occupied)
	if len(matched) != 1 {
		t.Fatalf("expected 1 matched group, got %d", len(matched))
	}

	var partial [UseItemCount]uint16
	var partialOccupied [UseItemCount]bool
	partial[1] = uint16(weapon.Index)
	partialOccupied[1] = true
	if got := groups.Match(partial, partialOccupied); len(got) != 0 {
		t.Fatalf("expected no match for partial set, got %d", len(got))
	}
}

func TestRateValue(t *testing.T) {
	if got := RateValue(10, 100); got != 110 {
		t.Fatalf("expected 110, got %d", got)
	}
	if got := RateValue(0, 100); got != 100 {
		t.Fatalf("expected 100, got %d", got)
	}
	if got := RateValue(-5, 100); got != 100 {
		t.Fatalf("expected 100 for negative rate, got %d", got)
	}
}

func TestGroupItemsAddRejectsEmpty(t *testing.T) {
	groups := NewGroupItems()
	if groups.Add(&GroupItem{}) {
		t.Fatal("empty group should be rejected")
	}
	if groups.Count() != 0 {
		t.Fatal("group count should stay 0")
	}
}
