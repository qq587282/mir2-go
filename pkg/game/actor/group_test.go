package actor

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

func equipItem(t *testing.T, p *Player, slot int, name string, makeIndex int32) {
	t.Helper()

	attr := item.FindItem(name)
	if attr == nil {
		t.Fatalf("item %s not found", name)
	}

	p.UseItems[slot] = TItem{
		MakeIndex: makeIndex,
		Index:     uint16(attr.Index),
		Dura:      attr.DuraMax,
		DuraMax:   attr.DuraMax,
	}
}

func TestGroupItemBonusApplied(t *testing.T) {
	groups := item.GetDefaultGroupItems()
	prev := groups.Items()
	t.Cleanup(func() { groups.ReplaceAll(prev) })

	group := &item.GroupItem{HintMsg: "测试套装"}
	group.UseItems[protocol.U_DRESS] = "布衣(男)"
	group.UseItems[protocol.U_WEAPON] = "木剑"
	group.Rate[item.GroupRateMaxHP] = 10
	group.Rate[item.GroupRateDC] = 50
	group.Flag[item.GroupFlagParalysis] = true
	groups.ReplaceAll([]*item.GroupItem{group})

	p := NewPlayer(6001, "grouped")
	p.Job = JobWarr
	p.Level = 10

	equipItem(t, p, protocol.U_DRESS, "布衣(男)", 1)
	equipItem(t, p, protocol.U_WEAPON, "木剑", 2)

	p.RecalculateAbility()

	if !p.HasGroupFlag(item.GroupFlagParalysis) {
		t.Fatal("group flag should be applied")
	}
	if len(p.GroupItems) != 1 {
		t.Fatalf("expected 1 active group, got %d", len(p.GroupItems))
	}
	if p.MaxHP != 660 {
		t.Fatalf("expected MaxHP 660 (600 + 10%%), got %d", p.MaxHP)
	}

	ability := p.GetAbility()
	if ability.DC != 0 {
		t.Fatalf("expected DC 0 without base attack, got %d", ability.DC)
	}
}

func TestGroupItemBonusRemoved(t *testing.T) {
	groups := item.GetDefaultGroupItems()
	prev := groups.Items()
	t.Cleanup(func() { groups.ReplaceAll(prev) })

	group := &item.GroupItem{}
	group.UseItems[protocol.U_WEAPON] = "木剑"
	group.Rate[item.GroupRateMaxMP] = 100
	groups.ReplaceAll([]*item.GroupItem{group})

	p := NewPlayer(6002, "ungrouped")
	p.Level = 5
	equipItem(t, p, protocol.U_WEAPON, "木剑", 1)
	p.RecalculateAbility()

	withBonus := p.MaxMP

	p.UseItems[protocol.U_WEAPON] = TItem{}
	p.RecalculateAbility()

	if p.MaxMP >= withBonus {
		t.Fatalf("bonus should be removed: %d -> %d", withBonus, p.MaxMP)
	}
	if p.HasGroupFlag(item.GroupFlagParalysis) {
		t.Fatal("flags should be reset when leaving the set")
	}
}
