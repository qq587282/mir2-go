package item

import (
	"math/rand"

	"github.com/mir2go/mir2/pkg/protocol"
)

const (
	// BoxSlotCount 对应 TSuperItemBox.BoxItemArray 的 9 个格子。
	BoxSlotCount = 9
	// BoxItemStdMode 是宝箱物品使用的 StdMode（源码中为 40）。
	BoxItemStdMode = 40
	// BoxShapeBase 是宝箱 Shape 的起始值（源码中 Shape-12 得到盒子类型）。
	BoxShapeBase = 12
)

// IsBoxItem 判断物品是否为可开启的宝箱。
func IsBoxItem(attr *ItemAttr) bool {
	if attr == nil {
		return false
	}
	return attr.StdMode == BoxItemStdMode && attr.Shape >= BoxShapeBase
}

// BoxTypeOf 返回宝箱类型（Shape - 12）。
func BoxTypeOf(attr *ItemAttr) byte {
	if !IsBoxItem(attr) {
		return 0
	}
	return byte(attr.Shape - BoxShapeBase)
}

// BoxPool 定义一个宝箱可开出的物品池。
type BoxPool struct {
	Name  string
	Items []string
}

// DefaultBoxPools 提供若干默认宝箱物品池（数据缺失时使用）。
func DefaultBoxPools() map[byte]BoxPool {
	return map[byte]BoxPool{
		0: {Name: "木宝箱", Items: []string{"金创药(小)", "金创药(中)", "魔法药(小)", "木剑", "古铜戒指", "大手镯", "回城卷", "随机传送石"}},
		1: {Name: "银宝箱", Items: []string{"金创药(大)", "强效金创药", "铁剑", "青铜剑", "魔法戒指", "小手镯", "回城卷", "随机传送石", "祝福油"}},
		2: {Name: "金宝箱", Items: []string{"强效魔法药", "炼狱", "骨玉", "力量戒指", "死神手套", "祝福油", "战神油", "疗伤药"}},
	}
}

// RollBoxItems 从物品池中随机生成 9 个格子（空格子用 nil 表示）。
func RollBoxItems(pool BoxPool) [BoxSlotCount]*TUserItem {
	var slots [BoxSlotCount]*TUserItem
	if len(pool.Items) == 0 {
		return slots
	}

	for i := 0; i < BoxSlotCount; i++ {
		name := pool.Items[rand.Intn(len(pool.Items))]
		attr := FindItem(name)
		if attr == nil {
			continue
		}

		userItem := NewUserItem(attr.Index)
		if userItem == nil {
			continue
		}
		userItem.MakeIndex = int32(rand.Intn(1 << 30))
		slots[i] = userItem
	}

	return slots
}

// BoxItemStdItem 构造宝箱格子展示的 TStdItem（价格置 0，客户端只做展示）。
func BoxItemStdItem(ui *TUserItem) protocol.TStdItem {
	if ui == nil {
		return protocol.TStdItem{}
	}
	attr := GetItemByIndex(int(ui.Index))
	if attr == nil {
		return protocol.TStdItem{}
	}
	return MakeStdItem(attr, ui)
}
