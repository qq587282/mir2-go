package skill

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// LoadMagicsFromText 从文本表加载魔法定义，文件格式为带表头的 CSV：
//
//	MagicID,Name,EffectType,Spell,Power,MaxPower,Job,DelayTime,Description
//
// EffectType 可填数字或 NONE/FIRE/ICE/LIGHTNING/WIND。
func (mm *MagicManager) LoadMagicsFromText(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("magic: open: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	var (
		list   []*TMagic
		header []string
	)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("magic: read: %w", err)
		}
		if len(record) == 0 {
			continue
		}

		first := strings.TrimSpace(record[0])
		if first == "" || strings.HasPrefix(first, "#") {
			continue
		}

		if header == nil {
			header = make([]string, len(record))
			for i, col := range record {
				header[i] = strings.ToLower(strings.TrimSpace(col))
			}
			continue
		}

		row := make(map[string]string, len(header))
		for i, col := range header {
			if i < len(record) {
				row[col] = record[i]
			}
		}

		name := strings.TrimSpace(row["name"])
		if name == "" {
			continue
		}

		magic := &TMagic{
			MagicID:     uint16(atoi(row["magicid"], 0)),
			MagicName:   name,
			EffectType:  parseEffectType(row["effecttype"]),
			Spell:       uint16(atoi(row["spell"], 0)),
			Power:       uint16(atoi(row["power"], 0)),
			MaxPower:    uint16(atoi(row["maxpower"], 0)),
			Job:         uint8(atoi(row["job"], 0)),
			DelayTime:   uint32(atoi(row["delaytime"], 0)),
			Description: strings.TrimSpace(row["description"]),
		}

		list = append(list, magic)
	}

	if len(list) == 0 {
		return fmt.Errorf("magic: no records in %s", path)
	}

	mm.ReplaceAll(list)
	return nil
}

func parseEffectType(s string) SkillEffect {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "1", "FIRE":
		return EFFECT_FIRE
	case "2", "ICE":
		return EFFECT_ICE
	case "3", "LIGHTNING":
		return EFFECT_LIGHTNING
	case "4", "WIND":
		return EFFECT_WIND
	}
	return EFFECT_NONE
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
