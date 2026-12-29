package item

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// detectDelimiter 自动识别表头分隔符（逗号或制表符）。
func detectDelimiter(data []byte) rune {
	for _, line := range strings.SplitN(string(data), "\n", 2) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.Count(line, "\t") > strings.Count(line, ",") {
			return '\t'
		}
		return ','
	}
	return ','
}

// LoadStdItemsFromText 从文本表加载物品定义，文件格式为带表头的 CSV：
//
//	Name,StdMode,Shape,Weight,Looks,DuraMax,AC,MAC,DC,MC,SC,CC,Need,NeedLevel,Price,ItemType,AniCount,Desc
//
// 空行与 # 注释行会被忽略；ItemType 可填数字或 Weapon/Armor/Helmet/Necklace/Ring/
// Bracelet/Belt/Potion/Scroll/Consumable。
func LoadStdItemsFromText(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("std item: open: %w", err)
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.Comma = detectDelimiter(data)

	loaded, err := parseStdItems(reader)
	if err != nil {
		return err
	}
	if len(loaded) == 0 {
		return fmt.Errorf("std item: no records in %s", path)
	}

	replaceStdItems(loaded)
	return nil
}

func parseStdItems(reader *csv.Reader) ([]ItemAttr, error) {
	var (
		result  []ItemAttr
		header  []string
		nextIdx int
	)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("std item: read: %w", err)
		}
		if len(record) == 0 {
			continue
		}

		first := strings.TrimSpace(record[0])
		if first == "" || strings.HasPrefix(first, "#") {
			continue
		}

		if header == nil {
			header = normalizeHeader(record)
			continue
		}

		row := mapColumns(header, record)
		attr := ItemAttr{
			Name:      strings.TrimSpace(row["name"]),
			StdMode:   byte(atoi(row["stdmode"], 0)),
			Shape:     byte(atoi(row["shape"], 0)),
			Weight:    byte(atoi(row["weight"], 1)),
			Looks:     uint16(atoi(row["looks"], 0)),
			DuraMax:   uint16(atoi(row["duramax"], 1)),
			AC:        int32(atoi(row["ac"], 0)),
			MAC:       int32(atoi(row["mac"], 0)),
			DC:        int32(atoi(row["dc"], 0)),
			MC:        int32(atoi(row["mc"], 0)),
			SC:        int32(atoi(row["sc"], 0)),
			CC:        int32(atoi(row["cc"], 0)),
			Need:      int32(atoi(row["need"], 0)),
			NeedLevel: int32(atoi(row["needlevel"], 0)),
			Price:     int32(atoi(row["price"], 0)),
			AniCount:  atoi(row["anicount"], 0),
			Desc:      strings.TrimSpace(row["desc"]),
			ItemType:  parseItemType(row["itemtype"]),
		}
		if attr.Name == "" {
			continue
		}
		if attr.DuraMax == 0 {
			attr.DuraMax = 1
		}
		if row["itemtype"] == "" {
			attr.ItemType = itemTypeFromStdMode(attr.StdMode)
		}

		if idxText := strings.TrimSpace(row["idx"]); idxText != "" {
			attr.Index = atoi(idxText, attr.Index)
		} else {
			attr.Index = nextIdx
		}
		if attr.Index >= nextIdx {
			nextIdx = attr.Index + 1
		}
		result = append(result, attr)
	}

	return result, nil
}

// itemTypeFromStdMode 按源码 StdMode 推导装备类型（文本表未显式给出 ItemType 时使用）。
func itemTypeFromStdMode(stdMode byte) ItemType {
	switch stdMode {
	case 5, 6, 9:
		return ItemTypeWeapon
	case 10:
		return ItemTypeArmor
	case 15:
		return ItemTypeHelmet
	case 19:
		return ItemTypeNecklace
	case 22:
		return ItemTypeRing
	case 23:
		return ItemTypeBelt
	case 24, 26:
		return ItemTypeBracelet
	case 2, 3:
		return ItemTypePotion
	case 4:
		return ItemTypeConsumable
	case 1:
		return ItemTypeScorll
	}
	return ItemTypeConsumable
}

// ReplaceStdItems 用给定物品表替换内存中的物品定义（数据库加载使用）。
func ReplaceStdItems(items []ItemAttr) {
	if len(items) == 0 {
		return
	}
	replaceStdItems(items)
}

func replaceStdItems(items []ItemAttr) {
	itemMutex.Lock()
	defer itemMutex.Unlock()

	StdItemList = items
	itemIndexMap = make(map[string]int, len(items))
	itemIDMap = make(map[int]int, len(items))
	looksIndexMap = make(map[uint16]int, len(items))

	for i := range StdItemList {
		itemIndexMap[StdItemList[i].Name] = i
		itemIDMap[StdItemList[i].Index] = i
		looksIndexMap[StdItemList[i].Looks] = i
	}
}

func normalizeHeader(record []string) []string {
	header := make([]string, len(record))
	for i, col := range record {
		header[i] = strings.ToLower(strings.TrimSpace(col))
	}
	return header
}

func mapColumns(header, record []string) map[string]string {
	row := make(map[string]string, len(header))
	for i, col := range header {
		if i < len(record) {
			row[col] = record[i]
		}
	}
	return row
}

func atoi(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func parseItemType(s string) ItemType {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "weapon", "5":
		return ItemTypeWeapon
	case "armor", "10":
		return ItemTypeArmor
	case "helmet", "15":
		return ItemTypeHelmet
	case "necklace", "19":
		return ItemTypeNecklace
	case "belt", "23":
		return ItemTypeBelt
	case "ring", "22":
		return ItemTypeRing
	case "bracelet", "24":
		return ItemTypeBracelet
	case "potion":
		return ItemTypePotion
	case "scroll":
		return ItemTypeScorll
	case "consumable":
		return ItemTypeConsumable
	}
	return ItemTypeConsumable
}
