package actor

import (
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

// HeroBagItemCount 返回英雄背包中的物品数量。
func (h *Hero) HeroBagItemCount() int {
	if h == nil {
		return 0
	}
	return len(h.Bag)
}

// HeroAddItem 把物品放入英雄背包。
func (h *Hero) HeroAddItem(it *TItem) bool {
	if h == nil || it == nil {
		return false
	}
	if len(h.Bag) >= protocol.MAXHEROBAGITEM {
		return false
	}
	h.Bag = append(h.Bag, it)
	return true
}

// HeroDelItem 按 MakeIndex 从英雄背包移除物品并返回。
func (h *Hero) HeroDelItem(makeIndex int32) *TItem {
	if h == nil {
		return nil
	}
	for i, it := range h.Bag {
		if it != nil && it.MakeIndex == makeIndex {
			h.Bag = append(h.Bag[:i], h.Bag[i+1:]...)
			return it
		}
	}
	return nil
}

// HeroFindItem 按 MakeIndex 查找英雄背包物品。
func (h *Hero) HeroFindItem(makeIndex int32) *TItem {
	if h == nil {
		return nil
	}
	for _, it := range h.Bag {
		if it != nil && it.MakeIndex == makeIndex {
			return it
		}
	}
	return nil
}

func (h *Hero) equipSlot(attr *item.ItemAttr) int {
	if attr == nil {
		return -1
	}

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
		if h.UseItems[protocol.U_RINGL].MakeIndex == 0 {
			return protocol.U_RINGL
		}
		return protocol.U_RINGR
	case item.ItemTypeBracelet:
		if h.UseItems[protocol.U_ARMRINGL].MakeIndex == 0 {
			return protocol.U_ARMRINGL
		}
		return protocol.U_ARMRINGR
	}
	return -1
}

// HeroTakeOn 让英雄穿戴背包中的物品。
func (h *Hero) HeroTakeOn(bagIdx int) bool {
	if h == nil || bagIdx < 0 || bagIdx >= len(h.Bag) {
		return false
	}

	bagItem := h.Bag[bagIdx]
	if bagItem == nil {
		return false
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil {
		return false
	}

	slot := h.equipSlot(attr)
	if slot < 0 {
		return false
	}

	old := h.UseItems[slot]
	if old.MakeIndex != 0 {
		if !h.HeroAddItem(&old) {
			return false
		}
	}

	h.Bag = append(h.Bag[:bagIdx], h.Bag[bagIdx+1:]...)
	h.UseItems[slot] = *bagItem
	h.RecalculateAbility()
	return true
}

// HeroTakeOff 让英雄脱下指定部位的装备并放入背包。
func (h *Hero) HeroTakeOff(slot int) bool {
	if h == nil || slot < 0 || slot > int(protocol.U_CHARM) {
		return false
	}
	if h.UseItems[slot].MakeIndex == 0 {
		return false
	}

	it := h.UseItems[slot]
	if !h.HeroAddItem(&it) {
		return false
	}

	h.UseItems[slot] = TItem{}
	h.RecalculateAbility()
	return true
}

// HeroEat 让英雄使用背包中的物品。
func (h *Hero) HeroEat(bagIdx int) bool {
	if h == nil || bagIdx < 0 || bagIdx >= len(h.Bag) {
		return false
	}

	bagItem := h.Bag[bagIdx]
	if bagItem == nil {
		return false
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil || (attr.HP <= 0 && attr.MP <= 0) {
		return false
	}

	h.Bag = append(h.Bag[:bagIdx], h.Bag[bagIdx+1:]...)
	h.AddHP(int32(attr.HP))
	h.AddMP(int32(attr.MP))
	return true
}

// HeroDropItem 从英雄背包移除物品并返回（用于掉落）。
func (h *Hero) HeroDropItem(bagIdx int) *TItem {
	if h == nil || bagIdx < 0 || bagIdx >= len(h.Bag) {
		return nil
	}

	it := h.Bag[bagIdx]
	if it == nil {
		return nil
	}

	h.Bag = append(h.Bag[:bagIdx], h.Bag[bagIdx+1:]...)
	return it
}
