package actor

import (
	"math/rand"

	"github.com/mir2go/mir2/pkg/game/item"
)

const (
	defaultBodyLeathery = 50
	defaultMeatQuality  = 500
	butchRange          = 2
)

// CanButch 判断目标是否可被屠宰（已死亡、未风干、距离足够）。
func (m *TMonster) CanButch(player *Player) bool {
	if m == nil || player == nil {
		return false
	}
	if m.Alive || m.Skeleton {
		return false
	}
	return Distance(m.X, m.Y, player.X, player.Y) <= butchRange
}

// Butch 屠宰一具动物尸体，返回本次获得的物品与是否已风干。
func (m *TMonster) Butch(player *Player) ([]*TItem, bool) {
	if !m.CanButch(player) {
		return nil, false
	}

	if m.BodyLeathery <= 0 {
		m.BodyLeathery = defaultBodyLeathery
	}
	if m.MeatQuality <= 0 {
		m.MeatQuality = defaultMeatQuality
	}

	leatherCut := int32(rand.Intn(16) + 5)
	meatCut := int32(rand.Intn(201) + 100)

	m.BodyLeathery -= leatherCut
	m.MeatQuality -= meatCut
	if m.MeatQuality < 0 {
		m.MeatQuality = 0
	}
	m.ButchCount++

	items := make([]*TItem, 0, 2)

	if userItem := newButcherItem(item.ButcherLeatherName); userItem != nil {
		items = append(items, userItem)
	}
	if m.MeatQuality > 0 {
		if userItem := newButcherItem(item.ButcherMeatName); userItem != nil {
			items = append(items, userItem)
		}
	}

	skeleton := false
	if m.BodyLeathery <= 0 {
		m.Skeleton = true
		skeleton = true
		m.BodyLeathery = defaultBodyLeathery
	}

	return items, skeleton
}

func newButcherItem(name string) *TItem {
	attr := item.FindItem(name)
	if attr == nil {
		item.EnsureButcherItems()
		attr = item.FindItem(name)
	}
	if attr == nil {
		return nil
	}

	ui := item.NewUserItem(attr.Index)
	if ui == nil {
		return nil
	}
	ui.MakeIndex = item.DefaultItemManager.GetNextIndex()
	return ToActorItem(ui)
}
