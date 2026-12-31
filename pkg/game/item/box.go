package item

import (
	"bufio"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"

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

// 宝箱奖励中可出现的货币名称（ItemBox.txt 使用中文货币名）。
const (
	BoxCurrencyGold     = "金币"
	BoxCurrencyGameGold = "元宝"
	BoxCurrencyCredit   = "声望"
	BoxCurrencyPoint    = "活跃"
	BoxCurrencyExp      = "经验"
)

// BoxEntry 是宝箱物品池中的一条奖励。
type BoxEntry struct {
	Name  string
	Count int
}

// BoxPool 定义一个宝箱可开出的物品池。
type BoxPool struct {
	Name    string
	Items   []string
	Entries []BoxEntry
}

// CurrencyKind 返回货币名称对应的类型：1 金币 2 元宝 3 声望 4 活跃 5 经验，0 表示非货币。
func CurrencyKind(name string) byte {
	switch name {
	case BoxCurrencyGold:
		return 1
	case BoxCurrencyGameGold:
		return 2
	case BoxCurrencyCredit:
		return 3
	case BoxCurrencyPoint:
		return 4
	case BoxCurrencyExp:
		return 5
	}
	return 0
}

// EnsureBoxCurrencyItems 为货币注册展示用物品，使宝箱格子能在客户端显示名称与图标。
func EnsureBoxCurrencyItems() {
	currencyItems := []struct {
		name  string
		looks uint16
		desc  string
	}{
		{BoxCurrencyGold, 112, "金币"},
		{BoxCurrencyGameGold, 113, "元宝"},
		{BoxCurrencyCredit, 114, "声望"},
		{BoxCurrencyPoint, 115, "活跃"},
		{BoxCurrencyExp, 116, "经验"},
	}

	for _, it := range currencyItems {
		if FindItem(it.name) != nil {
			continue
		}
		AddItem(ItemAttr{
			Name:     it.name,
			StdMode:  2,
			Shape:    0,
			Weight:   0,
			Looks:    it.looks,
			DuraMax:  1,
			ItemType: ItemTypeConsumable,
			Desc:     it.desc,
		})
	}
}

var (
	fileBoxPoolsMu sync.RWMutex
	fileBoxPools   = map[byte]BoxPool{}
)

// LoadBoxPoolsFromText 读取 ItemBox.txt（宝箱名 物品名 类型 数量），按宝箱物品的 Shape 归类。
func LoadBoxPoolsFromText(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	pools := map[byte]BoxPool{}
	count := 0

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimSuffix(scanner.Text(), "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		boxName := strings.TrimSpace(fields[0])
		itemName := strings.TrimSpace(fields[1])
		itemCount, errCount := strconv.Atoi(fields[3])
		if errCount != nil || itemCount <= 0 || boxName == "" || itemName == "" {
			continue
		}

		boxAttr := FindItem(boxName)
		if boxAttr == nil || !IsBoxItem(boxAttr) {
			continue
		}

		boxType := BoxTypeOf(boxAttr)
		pool := pools[boxType]
		pool.Name = boxName
		pool.Entries = append(pool.Entries, BoxEntry{Name: itemName, Count: itemCount})
		pools[boxType] = pool
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}

	fileBoxPoolsMu.Lock()
	fileBoxPools = pools
	fileBoxPoolsMu.Unlock()
	return count, nil
}

// ResetBoxPools 清空 ItemBox.txt 加载的宝箱池（测试用）。
func ResetBoxPools() {
	fileBoxPoolsMu.Lock()
	fileBoxPools = map[byte]BoxPool{}
	fileBoxPoolsMu.Unlock()
}

// GetBoxPool 返回指定宝箱类型的物品池（优先使用 ItemBox.txt 配置）。
func GetBoxPool(boxType byte) BoxPool {
	fileBoxPoolsMu.RLock()
	pool, ok := fileBoxPools[boxType]
	fileBoxPoolsMu.RUnlock()
	if ok && len(pool.Entries) > 0 {
		return pool
	}
	return DefaultBoxPools()[boxType]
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

	if len(pool.Entries) > 0 {
		for i := 0; i < BoxSlotCount; i++ {
			entry := pool.Entries[rand.Intn(len(pool.Entries))]
			attr := FindItem(entry.Name)
			if attr == nil {
				continue
			}

			userItem := NewUserItem(attr.Index)
			if userItem == nil {
				continue
			}
			if CurrencyKind(entry.Name) != 0 {
				userItem.MakeIndex = int32(entry.Count)
			} else {
				userItem.MakeIndex = int32(rand.Intn(1 << 30))
			}
			slots[i] = userItem
		}
		return slots
	}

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
