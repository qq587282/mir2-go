package actor

import (
	"math/rand"

	"github.com/mir2go/mir2/pkg/game/item"
)

// IsBoxOpen 判断玩家当前是否打开了宝箱。
func (p *Player) IsBoxOpen() bool {
	return p != nil && p.BoxOpen
}

// OpenBox 打开宝箱，按类型随机生成 9 个格子。
func (p *Player) OpenBox(boxType byte) bool {
	if p == nil || p.BoxOpen {
		return false
	}

	pools := item.DefaultBoxPools()
	pool := item.GetBoxPool(boxType)
	if len(pool.Items) == 0 && len(pool.Entries) == 0 {
		pool = pools[0]
	}

	p.BoxOpen = true
	p.BoxType = boxType
	p.BoxSlots = item.RollBoxItems(pool)
	p.BoxTaken = [item.BoxSlotCount]bool{}
	return true
}

// CloseBox 关闭宝箱并返回未领取的物品。
func (p *Player) CloseBox() []*TItem {
	if p == nil || !p.BoxOpen {
		return nil
	}

	var remaining []*TItem
	for i := 0; i < item.BoxSlotCount; i++ {
		if p.BoxTaken[i] || p.BoxSlots[i] == nil {
			continue
		}
		if it := ToActorItem(p.BoxSlots[i]); it != nil {
			remaining = append(remaining, it)
		}
	}

	p.BoxOpen = false
	p.BoxSlots = [item.BoxSlotCount]*item.TUserItem{}
	p.BoxTaken = [item.BoxSlotCount]bool{}
	return remaining
}

// BoxAvailableIndex 返回一个随机可领取的格子下标，-1 表示没有剩余物品。
func (p *Player) BoxAvailableIndex() int {
	if p == nil || !p.BoxOpen {
		return -1
	}

	available := make([]int, 0, item.BoxSlotCount)
	for i := 0; i < item.BoxSlotCount; i++ {
		if !p.BoxTaken[i] && p.BoxSlots[i] != nil {
			available = append(available, i)
		}
	}
	if len(available) == 0 {
		return -1
	}

	return available[rand.Intn(len(available))]
}

// TakeBoxItem 领取指定格子的物品。
func (p *Player) TakeBoxItem(index int) *TItem {
	if p == nil || !p.BoxOpen || index < 0 || index >= item.BoxSlotCount {
		return nil
	}
	if p.BoxTaken[index] || p.BoxSlots[index] == nil {
		return nil
	}

	p.BoxTaken[index] = true
	return ToActorItem(p.BoxSlots[index])
}

// BoxRemaining 返回剩余未领取数量。
func (p *Player) BoxRemaining() int {
	if p == nil || !p.BoxOpen {
		return 0
	}

	remaining := 0
	for i := 0; i < item.BoxSlotCount; i++ {
		if !p.BoxTaken[i] && p.BoxSlots[i] != nil {
			remaining++
		}
	}
	return remaining
}
