package actor

import (
	"github.com/mir2go/mir2/pkg/protocol"
)

const MaxStoreItems = 15

type TStoreItem struct {
	Item     *TItem
	Price    int32
	SellType byte
}

func (p *Player) IsStoreOpen() bool {
	return p != nil && p.Store
}

// StartStore 用给定的上架信息开启摊位。物品仍保留在背包中，购买时才会移除。
func (p *Player) StartStore(items []*TStoreItem, sellMsg string) bool {
	if p == nil || len(items) == 0 || len(items) > MaxStoreItems {
		return false
	}

	p.StoreItems = make([]*TStoreItem, 0, len(items))
	for _, it := range items {
		if it == nil || it.Item == nil || it.Price <= 0 {
			continue
		}
		if p.FindBagItem(it.Item.MakeIndex) == nil {
			continue
		}
		p.StoreItems = append(p.StoreItems, it)
	}

	if len(p.StoreItems) == 0 {
		p.StoreItems = nil
		return false
	}

	p.Store = true
	p.StoreMsg = sellMsg
	return true
}

// StopStore 关闭摊位，背包中的物品保持不变。
func (p *Player) StopStore() {
	if p == nil {
		return
	}
	p.Store = false
	p.StoreItems = nil
	p.StoreMsg = ""
}

func (p *Player) FindBagItem(makeIndex int32) *TItem {
	for _, it := range p.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			return it
		}
	}
	return nil
}

func (p *Player) FindStoreItem(makeIndex int32) *TStoreItem {
	for _, it := range p.StoreItems {
		if it != nil && it.Item != nil && it.Item.MakeIndex == makeIndex {
			return it
		}
	}
	return nil
}

// RemoveStoreItem 移除摊位上的记录，并把物品从背包删除。
func (p *Player) RemoveStoreItem(makeIndex int32) *TItem {
	for i, it := range p.StoreItems {
		if it == nil || it.Item == nil || it.Item.MakeIndex != makeIndex {
			continue
		}

		p.StoreItems = append(p.StoreItems[:i], p.StoreItems[i+1:]...)
		if len(p.StoreItems) == 0 {
			p.Store = false
			p.StoreMsg = ""
		}

		return p.DelItemReturn(makeIndex)
	}
	return nil
}

// DelItemReturn 从背包移除物品并返回它。
func (p *Player) DelItemReturn(makeIndex int32) *TItem {
	for i, it := range p.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			p.BagItems = append(p.BagItems[:i], p.BagItems[i+1:]...)
			return it
		}
	}
	return nil
}

func (p *Player) StoreItemCount() int {
	if p == nil {
		return 0
	}
	return len(p.StoreItems)
}

// BuildStoreItem builds the client store entry for one stall record.
func (p *Player) BuildStoreItem(it *TStoreItem, std protocol.TStdItem) protocol.TStoreItem {
	return protocol.TStoreItem{
		SellType: it.SellType,
		Item:     *protocol.NewClientItem(std, it.Item.MakeIndex, it.Item.Dura, it.Item.DuraMax),
	}
}
