package skill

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

// LoadMagicsFromText 从文本表加载魔法定义，文件格式为带表头的 CSV：
//
//	MagicID,Name,EffectType,Spell,Power,MaxPower,Job,DelayTime,Description
//
// EffectType 可填数字或 NONE/FIRE/ICE/LIGHTNING/WIND。
func (mm *MagicManager) LoadMagicsFromText(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("magic: open: %w", err)
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.Comma = detectDelimiter(data)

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
			Effect:      uint8(atoi(row["effect"], 0)),
			Spell:       uint16(atoi(row["spell"], 0)),
			Power:       uint16(atoi(row["power"], 0)),
			MaxPower:    uint16(atoi(row["maxpower"], 0)),
			DefSpell:    uint8(atoi(row["defspell"], 0)),
			DefPower:    uint8(atoi(row["defpower"], 0)),
			DefMaxPower: uint8(atoi(row["defmaxpower"], 0)),
			Job:         uint8(atoi(row["job"], 0)),
			DelayTime:   uint32(atoi(row["delaytime"], 0)),
			Description: strings.TrimSpace(row["description"]),
			TrainLevel: [4]uint8{
				uint8(atoi(row["needl1"], 0)),
				uint8(atoi(row["needl2"], 0)),
				uint8(atoi(row["needl3"], 0)),
				0,
			},
			MaxTrain: [4]int32{
				int32(atoi(row["l1train"], 0)),
				int32(atoi(row["l2train"], 0)),
				int32(atoi(row["l3train"], 0)),
				0,
			},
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
	s = strings.TrimSpace(s)
	if s == "" {
		return EFFECT_NONE
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 {
			return EFFECT_NONE
		}
		if n > 255 {
			n = 255
		}
		return SkillEffect(n)
	}
	switch strings.ToUpper(s) {
	case "FIRE":
		return EFFECT_FIRE
	case "ICE":
		return EFFECT_ICE
	case "LIGHTNING":
		return EFFECT_LIGHTNING
	case "WIND":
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
