package item

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	GroupRateCount = 20
	GroupFlagCount = 20
	UseItemCount   = 13
)

const (
	GroupFlagParalysis = iota
	GroupFlagMagicShield
	GroupFlagTeleport
	GroupFlagRevival
	GroupFlagMuscleRing
	GroupFlagFastTrain
	GroupFlagProbeNecklace
	GroupFlagUnused7
	GroupFlagHideMode
	GroupFlagUnParalysis
	GroupFlagUnused10
	GroupFlagUnRevival
	GroupFlagUnMagicShield
	GroupFlagUnused13
	GroupFlagNoDropItem
	GroupFlagNoDropUseItem
)

const (
	GroupRateMaxHP = iota
	GroupRateMaxMP
	GroupRateAC
	GroupRateMAC
	GroupRateDC
	GroupRateMC
	GroupRateSC
	GroupRateCC
	GroupRateHit
	GroupRateSpeed
	GroupRateAntiMagic
	GroupRateAntiPoison
	GroupRatePoisonRecover
	GroupRateHealthRecover
	GroupRateSpellRecover
)

// GroupItem 对应 GroupItems.pas 的 TGroupItem：按装备部位匹配物品名，
// 命中后按 FLD_RATE 百分比加成，并按 FLD_FLAG 附加特殊状态。
type GroupItem struct {
	UseItems [UseItemCount]string
	Rate     [GroupRateCount]int32
	Flag     [GroupFlagCount]bool
	HintMsg  string
}

func (g *GroupItem) MemberCount() int {
	n := 0
	for _, name := range g.UseItems {
		if name != "" {
			n++
		}
	}
	return n
}

func (g *GroupItem) IsMember(name string) bool {
	for _, n := range g.UseItems {
		if n != "" && strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// GroupItems 管理所有物品组配置（envir/GroupItems.txt）。
type GroupItems struct {
	items []*GroupItem
}

var DefaultGroupItems = NewGroupItems()

func NewGroupItems() *GroupItems {
	return &GroupItems{items: make([]*GroupItem, 0)}
}

func GetDefaultGroupItems() *GroupItems {
	return DefaultGroupItems
}

func (g *GroupItems) Count() int {
	return len(g.items)
}

func (g *GroupItems) Items() []*GroupItem {
	return g.items
}

func (g *GroupItems) Add(item *GroupItem) bool {
	if item == nil || item.MemberCount() == 0 {
		return false
	}
	g.items = append(g.items, item)
	return true
}

func (g *GroupItems) Clear() {
	g.items = g.items[:0]
}

// ReplaceAll 用给定列表替换全部配置（测试与热加载使用）。
func (g *GroupItems) ReplaceAll(items []*GroupItem) {
	g.items = make([]*GroupItem, 0, len(items))
	for _, it := range items {
		if it != nil {
			g.items = append(g.items, it)
		}
	}
}

// Match 返回所有部位名称都匹配的物品组。
// occupied 标记对应部位是否真的穿戴了物品（物品索引 0 也可能是有效物品）。
func (g *GroupItems) Match(useItems [UseItemCount]uint16, occupied [UseItemCount]bool) []*GroupItem {
	var result []*GroupItem

	for _, group := range g.items {
		if g.matchOne(group, useItems, occupied) {
			result = append(result, group)
		}
	}
	return result
}

func (g *GroupItems) matchOne(group *GroupItem, useItems [UseItemCount]uint16, occupied [UseItemCount]bool) bool {
	if group == nil {
		return false
	}

	for slot, name := range group.UseItems {
		if name == "" {
			continue
		}
		if slot >= len(useItems) || !occupied[slot] {
			return false
		}
		attr := GetItemByIndex(int(useItems[slot]))
		if attr == nil || !strings.EqualFold(attr.Name, name) {
			return false
		}
	}
	return true
}

// RateValue 按百分比加成，rate <= 0 时返回原值。
func RateValue(rate, value int32) int32 {
	if rate > 0 {
		return value + value*rate/100
	}
	return value
}

// LoadFromFile 读取 GroupItems.txt（INI 格式，节名为序号）。
func (g *GroupItems) LoadFromFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("group items: open: %w", err)
	}
	defer f.Close()

	g.Clear()

	sections := parseIni(f)

	for _, section := range sections {
		group := &GroupItem{
			UseItems: [UseItemCount]string{
				section.get("FLD_DRESSNAME"),
				section.get("FLD_WEAPONNAME"),
				section.get("FLD_RIGHTHANDNAME"),
				section.get("FLD_NECKLACENAME"),
				section.get("FLD_HELMETNAME"),
				section.get("FLD_ARMRINGLNAME"),
				section.get("FLD_ARMRINGRNAME"),
				section.get("FLD_RINGLNAME"),
				section.get("FLD_RINGRNAME"),
				section.get("FLD_BUJUKNAME"),
				section.get("FLD_BELTNAME"),
				section.get("FLD_BOOTSNAME"),
				section.get("FLD_CHARMNAME"),
			},
			HintMsg: section.get("FLD_HINTMSG"),
		}

		for i := 1; i <= GroupRateCount; i++ {
			group.Rate[i-1] = int32(section.getInt("FLD_RATE"+strconv.Itoa(i), 0))
		}
		for i := 1; i <= GroupFlagCount; i++ {
			group.Flag[i-1] = section.getBool("FLD_FLAG" + strconv.Itoa(i))
		}

		if group.MemberCount() > 0 {
			g.items = append(g.items, group)
		}
	}

	return nil
}

type iniSection struct {
	values map[string]string
}

func (s iniSection) get(key string) string {
	return s.values[strings.ToUpper(key)]
}

func (s iniSection) getInt(key string, def int) int {
	v := s.get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

func (s iniSection) getBool(key string) bool {
	v := strings.ToLower(strings.TrimSpace(s.get(key)))
	return v == "1" || v == "true" || v == "yes"
}

func parseIni(f *os.File) []iniSection {
	var sections []iniSection
	current := map[string]string{}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if len(current) > 0 {
				sections = append(sections, iniSection{values: current})
			}
			current = map[string]string{}
			continue
		}
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.ToUpper(strings.TrimSpace(line[:idx]))
			value := strings.TrimSpace(line[idx+1:])
			current[key] = value
		}
	}

	if len(current) > 0 {
		sections = append(sections, iniSection{values: current})
	}

	return sections
}

// UseItemIndexes 将装备物品索引转换为物品组匹配所需的数组。
func UseItemIndexes(indexes [UseItemCount]uint16) [UseItemCount]uint16 {
	return indexes
}
