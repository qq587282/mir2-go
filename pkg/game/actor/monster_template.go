package actor

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

type MonsterTemplate struct {
	Name        string
	Race        byte
	RaceImg     byte
	Appr        uint16
	Level       int32
	HP          int32
	MP          int32
	AC          int32
	MAC         int32
	DC          int32
	MaxDC       int32
	MC          int32
	SC          int32
	Exp         uint32
	Gold        int32
	Speed       int
	HitRate     int
	WalkSpeed   int
	RunSpeed    int
	WalkStep    int
	WalkWait    int
	AttackSpeed int
	ViewRange   int
	AttackRange int
	AirRange    int
	Undead      bool
	NoDropItem  bool
	NoGold      bool
	DropItems   []*DropItem
	Skills      []*MonsterSkill
}

type MonsterTemplateDB struct {
	Templates map[string]*MonsterTemplate
	Mutex     sync.RWMutex
}

var DefaultMonsterTemplateDB *MonsterTemplateDB

func init() {
	DefaultMonsterTemplateDB = NewMonsterTemplateDB()
	DefaultMonsterTemplateDB.LoadDefaults()
}

func NewMonsterTemplateDB() *MonsterTemplateDB {
	return &MonsterTemplateDB{
		Templates: make(map[string]*MonsterTemplate),
	}
}

func (db *MonsterTemplateDB) Add(t *MonsterTemplate) {
	db.Mutex.Lock()
	defer db.Mutex.Unlock()
	db.Templates[t.Name] = t
}

// LoadFromFile 从文本表加载怪物模板（对应源码 LocalDB.LoadMonsterDB）。
// 表头：Name,Race,Appr,Lvl,HP,MP,AC,MAC,DC,DCMAX,MC,SC,Exp,SPEED,HIT,WALK_SPD,...
func (db *MonsterTemplateDB) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.Comma = detectMonsterDelimiter(data)

	templates := make(map[string]*MonsterTemplate)
	var header []string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if len(record) == 0 {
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

		walkSpeed := atoiDefault(row["walk_spd"], 500)
		if walkSpeed < 200 {
			walkSpeed = 200
		}
		walkStep := atoiDefault(row["walkstep"], 1)
		if walkStep < 1 {
			walkStep = 1
		}

		templates[name] = &MonsterTemplate{
			Name:        name,
			Race:        byte(atoiDefault(row["race"], int(RACE_MONSTER))),
			RaceImg:     byte(atoiDefault(row["raceimg"], 0)),
			Appr:        uint16(atoiDefault(row["appr"], 0)),
			Level:       int32(atoiDefault(row["lvl"], 1)),
			HP:          int32(atoiDefault(row["hp"], 100)),
			MP:          int32(atoiDefault(row["mp"], 0)),
			AC:          int32(atoiDefault(row["ac"], 0)),
			MAC:         int32(atoiDefault(row["mac"], 0)),
			DC:          int32(atoiDefault(row["dc"], 0)),
			MaxDC:       int32(atoiDefault(row["dcmax"], 0)),
			MC:          int32(atoiDefault(row["mc"], 0)),
			SC:          int32(atoiDefault(row["sc"], 0)),
			Exp:         uint32(atoiDefault(row["exp"], 0)),
			Speed:       atoiDefault(row["speed"], 0),
			HitRate:     atoiDefault(row["hit"], 0),
			WalkSpeed:   walkSpeed,
			WalkStep:    walkStep,
			WalkWait:    atoiDefault(row["walkwait"], 600),
			AttackSpeed: atoiDefault(row["attack_spd"], 1000),
			ViewRange:   6,
			AttackRange: 1,
			Undead:      atoiDefault(row["undead"], 0) != 0,
		}
	}

	if len(templates) == 0 {
		return os.ErrInvalid
	}

	db.Mutex.Lock()
	db.Templates = templates
	db.Mutex.Unlock()
	return nil
}

// LoadMonItemsFromDir 从 MonItems 目录加载每个怪物的掉落表（对应源码 LocalDB.LoadMonitems）。
func (db *MonsterTemplateDB) LoadMonItemsFromDir(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	db.Mutex.Lock()
	defer db.Mutex.Unlock()

	loaded := 0
	for _, entry := range entries {
		if entry.IsDir() || strings.ToLower(filepath.Ext(entry.Name())) != ".txt" {
			continue
		}

		monName := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		tpl := db.getLocked(monName)
		if tpl == nil {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}

		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" || strings.HasPrefix(line, ";") {
				continue
			}

			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}

			cr := strings.SplitN(fields[0], "/", 2)
			if len(cr) != 2 {
				continue
			}
			count, errCount := strconv.Atoi(cr[0])
			rate, errRate := strconv.Atoi(cr[1])
			if errCount != nil || errRate != nil || count <= 0 || rate <= 0 {
				continue
			}

			itemName := strings.Trim(fields[1], "\"")
			if itemName == "" || strings.EqualFold(itemName, "gold") {
				continue
			}

			dropRate := count * 10000 / rate
			if dropRate > 10000 {
				dropRate = 10000
			}

			qty := 1
			if len(fields) > 2 {
				if v, err := strconv.Atoi(fields[2]); err == nil && v > 0 {
					qty = v
				}
			}

			tpl.DropItems = append(tpl.DropItems, &DropItem{
				ItemName:  itemName,
				DropRate:  dropRate,
				DropCount: qty,
			})
			loaded++
		}
	}

	return loaded, nil
}

func (db *MonsterTemplateDB) getLocked(name string) *MonsterTemplate {
	if tpl, ok := db.Templates[name]; ok {
		return tpl
	}
	for key, tpl := range db.Templates {
		if strings.EqualFold(key, name) {
			return tpl
		}
	}
	return nil
}

func detectMonsterDelimiter(data []byte) rune {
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

func atoiDefault(s string, def int) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return v
}

func (db *MonsterTemplateDB) Get(name string) *MonsterTemplate {
	db.Mutex.RLock()
	defer db.Mutex.RUnlock()
	return db.Templates[name]
}

func (db *MonsterTemplateDB) GetAll() []*MonsterTemplate {
	db.Mutex.RLock()
	defer db.Mutex.RUnlock()

	result := make([]*MonsterTemplate, 0, len(db.Templates))
	for _, t := range db.Templates {
		result = append(result, t)
	}
	return result
}

func GetMonsterTemplate(name string) *MonsterTemplate {
	return DefaultMonsterTemplateDB.Get(name)
}

func (db *MonsterTemplateDB) LoadDefaults() {
	defaults := []MonsterTemplate{
		{Name: "鸡", Race: protocol.RC_ANIMAL, Appr: 5, Level: 1, HP: 30, DC: 1, MaxDC: 1, Exp: 2, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 5},
		{Name: "鹿", Race: protocol.RC_ANIMAL, Appr: 6, Level: 1, HP: 40, DC: 1, MaxDC: 2, Exp: 2, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 5},
		{Name: "多钩猫", Race: protocol.RC_ANIMAL, Appr: 7, Level: 2, HP: 50, DC: 2, MaxDC: 3, Exp: 3, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "钉槌猫", Race: protocol.RC_ANIMAL, Appr: 8, Level: 3, HP: 60, DC: 2, MaxDC: 4, Exp: 4, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "稻草人", Race: protocol.RC_ANIMAL, Appr: 9, Level: 3, HP: 70, DC: 2, MaxDC: 4, Exp: 4, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "火罐儿", Race: protocol.RC_ANIMAL, Appr: 10, Level: 4, HP: 80, DC: 3, MaxDC: 5, Exp: 5, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "落樱神斧", Race: protocol.RC_ANIMAL, Appr: 11, Level: 5, HP: 90, DC: 3, MaxDC: 6, Exp: 6, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "小瑕", Race: protocol.RC_ANIMAL, Appr: 12, Level: 5, HP: 100, DC: 3, MaxDC: 6, Exp: 6, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "虎卫将军", Race: protocol.RC_ANIMAL, Appr: 13, Level: 6, HP: 120, DC: 4, MaxDC: 7, Exp: 8, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "薄雾巨兽", Race: protocol.RC_ANIMAL, Appr: 14, Level: 6, HP: 130, DC: 4, MaxDC: 7, Exp: 8, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "爬行水母", Race: protocol.RC_ANIMAL, Appr: 15, Level: 7, HP: 140, DC: 4, MaxDC: 8, Exp: 9, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "岩石巨人", Race: protocol.RC_ANIMAL, Appr: 16, Level: 8, HP: 160, DC: 5, MaxDC: 9, Exp: 10, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "洞穴巨兽", Race: protocol.RC_ANIMAL, Appr: 17, Level: 8, HP: 170, DC: 5, MaxDC: 9, Exp: 10, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "沙蜥", Race: protocol.RC_ANIMAL, Appr: 18, Level: 9, HP: 180, DC: 5, MaxDC: 10, Exp: 11, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "毒虫", Race: protocol.RC_ANIMAL, Appr: 19, Level: 10, HP: 200, DC: 6, MaxDC: 11, Exp: 12, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 6},
		{Name: "骷髅", Race: protocol.RC_MONSTER, Appr: 20, Level: 10, HP: 220, DC: 6, MaxDC: 12, Exp: 15, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "珊瑚", Race: protocol.RC_MONSTER, Appr: 21, Level: 11, HP: 240, DC: 6, MaxDC: 12, Exp: 16, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "塑性怪物", Race: protocol.RC_MONSTER, Appr: 22, Level: 12, HP: 260, DC: 7, MaxDC: 13, Exp: 18, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "章鱼", Race: protocol.RC_MONSTER, Appr: 23, Level: 12, HP: 280, DC: 7, MaxDC: 13, Exp: 18, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "巨大水母", Race: protocol.RC_MONSTER, Appr: 24, Level: 13, HP: 300, DC: 7, MaxDC: 14, Exp: 20, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "蜃楼生物", Race: protocol.RC_MONSTER, Appr: 25, Level: 14, HP: 320, DC: 8, MaxDC: 15, Exp: 22, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "沙漠巨龙", Race: protocol.RC_MONSTER, Appr: 26, Level: 15, HP: 350, DC: 8, MaxDC: 16, Exp: 25, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "金属男孩", Race: protocol.RC_MONSTER, Appr: 27, Level: 16, HP: 380, DC: 9, MaxDC: 17, Exp: 28, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "触龙巨兽", Race: protocol.RC_MONSTER, Appr: 28, Level: 17, HP: 400, DC: 9, MaxDC: 18, Exp: 30, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "蓝狐", Race: protocol.RC_MONSTER, Appr: 29, Level: 18, HP: 420, DC: 10, MaxDC: 19, Exp: 32, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "火焰蜥蜴", Race: protocol.RC_MONSTER, Appr: 30, Level: 19, HP: 450, DC: 10, MaxDC: 20, Exp: 35, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "岩浆巨兽", Race: protocol.RC_MONSTER, Appr: 31, Level: 20, HP: 500, DC: 11, MaxDC: 21, Exp: 40, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "鬼虎", Race: protocol.RC_MONSTER, Appr: 32, Level: 22, HP: 550, DC: 12, MaxDC: 23, Exp: 45, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "巨鳕鱼", Race: protocol.RC_MONSTER, Appr: 33, Level: 24, HP: 600, DC: 12, MaxDC: 24, Exp: 50, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "鲨鱼", Race: protocol.RC_MONSTER, Appr: 34, Level: 26, HP: 650, DC: 13, MaxDC: 25, Exp: 55, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "蛇蜥蜴", Race: protocol.RC_MONSTER, Appr: 35, Level: 28, HP: 700, DC: 14, MaxDC: 26, Exp: 60, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "黑豹", Race: protocol.RC_MONSTER, Appr: 36, Level: 30, HP: 750, DC: 14, MaxDC: 27, Exp: 65, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "虎蜥", Race: protocol.RC_MONSTER, Appr: 37, Level: 32, HP: 800, DC: 15, MaxDC: 28, Exp: 70, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "魔龙", Race: protocol.RC_MONSTER, Appr: 38, Level: 35, HP: 900, DC: 16, MaxDC: 30, Exp: 90, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "白野猪", Race: protocol.RC_MONSTER, Appr: 39, Level: 30, HP: 850, DC: 15, MaxDC: 29, Exp: 80, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "邪恶钳虫", Race: protocol.RC_MONSTER, Appr: 40, Level: 33, HP: 880, DC: 15, MaxDC: 30, Exp: 85, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "黑野猪", Race: protocol.RC_MONSTER, Appr: 41, Level: 25, HP: 700, DC: 13, MaxDC: 26, Exp: 60, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "红野猪", Race: protocol.RC_MONSTER, Appr: 42, Level: 27, HP: 720, DC: 14, MaxDC: 27, Exp: 62, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "可可蛋", Race: protocol.RC_MONSTER, Appr: 43, Level: 20, HP: 500, DC: 11, MaxDC: 21, Exp: 40, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "钳虫", Race: protocol.RC_MONSTER, Appr: 44, Level: 22, HP: 520, DC: 12, MaxDC: 22, Exp: 42, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "黑乌鸦", Race: protocol.RC_MONSTER, Appr: 45, Level: 15, HP: 350, DC: 9, MaxDC: 18, Exp: 25, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "白乌鸦", Race: protocol.RC_MONSTER, Appr: 46, Level: 17, HP: 380, DC: 10, MaxDC: 19, Exp: 28, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "猩猩", Race: protocol.RC_MONSTER, Appr: 47, Level: 18, HP: 400, DC: 10, MaxDC: 20, Exp: 30, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "黑熊", Race: protocol.RC_MONSTER, Appr: 48, Level: 19, HP: 420, DC: 11, MaxDC: 21, Exp: 32, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "花蛇", Race: protocol.RC_MONSTER, Appr: 49, Level: 12, HP: 280, DC: 8, MaxDC: 16, Exp: 18, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "银蛇", Race: protocol.RC_MONSTER, Appr: 50, Level: 14, HP: 320, DC: 9, MaxDC: 17, Exp: 22, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "毒蛇王", Race: protocol.RC_MONSTER, Appr: 51, Level: 16, HP: 380, DC: 10, MaxDC: 19, Exp: 28, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "珊瑚礁", Race: protocol.RC_MONSTER, Appr: 52, Level: 20, HP: 500, DC: 11, MaxDC: 21, Exp: 40, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "水族", Race: protocol.RC_MONSTER, Appr: 53, Level: 22, HP: 520, DC: 12, MaxDC: 22, Exp: 42, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "树精", Race: protocol.RC_MONSTER, Appr: 54, Level: 24, HP: 600, DC: 12, MaxDC: 24, Exp: 50, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "守护神", Race: protocol.RC_MONSTER, Appr: 55, Level: 40, HP: 1200, DC: 20, MaxDC: 35, Exp: 120, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "巨蛛", Race: protocol.RC_MONSTER, Appr: 56, Level: 26, HP: 650, DC: 13, MaxDC: 25, Exp: 55, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "黑蜥蜴", Race: protocol.RC_MONSTER, Appr: 57, Level: 28, HP: 700, DC: 14, MaxDC: 26, Exp: 60, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "巨蜥", Race: protocol.RC_MONSTER, Appr: 58, Level: 30, HP: 750, DC: 14, MaxDC: 27, Exp: 65, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 7},
		{Name: "岩石巨人", Race: protocol.RC_MONSTER, Appr: 59, Level: 35, HP: 900, DC: 16, MaxDC: 30, Exp: 90, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "火焰巨人", Race: protocol.RC_MONSTER, Appr: 60, Level: 38, HP: 950, DC: 17, MaxDC: 31, Exp: 95, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰巨兽", Race: protocol.RC_MONSTER, Appr: 61, Level: 36, HP: 920, DC: 16, MaxDC: 30, Exp: 92, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰霜巨兽", Race: protocol.RC_MONSTER, Appr: 62, Level: 40, HP: 1000, DC: 18, MaxDC: 33, Exp: 100, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "雪人", Race: protocol.RC_MONSTER, Appr: 63, Level: 42, HP: 1050, DC: 19, MaxDC: 34, Exp: 105, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰霜巨人", Race: protocol.RC_MONSTER, Appr: 64, Level: 45, HP: 1100, DC: 20, MaxDC: 35, Exp: 110, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰霜巨龙", Race: protocol.RC_MONSTER, Appr: 65, Level: 50, HP: 1500, DC: 25, MaxDC: 40, Exp: 150, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 9},
		{Name: "冰霜龙", Race: protocol.RC_MONSTER, Appr: 66, Level: 48, HP: 1400, DC: 23, MaxDC: 38, Exp: 145, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 9},
		{Name: "冰霜蠕虫", Race: protocol.RC_MONSTER, Appr: 67, Level: 44, HP: 1150, DC: 21, MaxDC: 36, Exp: 112, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰霜魔", Race: protocol.RC_MONSTER, Appr: 68, Level: 46, HP: 1250, DC: 22, MaxDC: 37, Exp: 125, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
		{Name: "冰霜幽灵", Race: protocol.RC_MONSTER, Appr: 69, Level: 43, HP: 1100, DC: 20, MaxDC: 35, Exp: 110, WalkSpeed: 400, RunSpeed: 500, AttackRange: 1, ViewRange: 8},
	}

	for i := range defaults {
		t := defaults[i]
		if t.WalkSpeed == 0 {
			t.WalkSpeed = 400
		}
		if t.RunSpeed == 0 {
			t.RunSpeed = 500
		}
		if t.AttackRange == 0 {
			t.AttackRange = 1
		}
		if t.ViewRange == 0 {
			t.ViewRange = 7
		}
		if t.MaxDC < t.DC {
			t.MaxDC = t.DC
		}
		t.DropItems = make([]*DropItem, 0)
		db.Add(&t)
	}

	db.applyDefaultSkills()
}

func (db *MonsterTemplateDB) applyDefaultSkills() {
	skills := map[string][]*MonsterSkill{
		"火焰蜥蜴": {{SkillID: protocol.SKILL_FIREBALL, SkillName: "火球术", Power: 30, Range: 5, Delay: 3 * time.Second}},
		"岩浆巨兽": {{SkillID: protocol.SKILL_GREATFIREBALL, SkillName: "大火球", Power: 45, Range: 6, Delay: 4 * time.Second}},
		"冰霜巨兽": {{SkillID: protocol.SKILL_BANWOL, SkillName: "冰咆哮", Power: 55, Range: 6, Delay: 5 * time.Second}},
		"冰霜巨龙": {{SkillID: protocol.SKILL_BLIZZARD, SkillName: "冰旋风", Power: 70, Range: 7, Delay: 5 * time.Second}},
		"魔龙":   {{SkillID: protocol.SKILL_LIGHTNING, SkillName: "雷电术", Power: 60, Range: 7, Delay: 4 * time.Second}},
		"守护神":  {{SkillID: protocol.SKILL_EARTHFIRE, SkillName: "地狱雷光", Power: 50, Range: 4, Delay: 6 * time.Second}},
	}

	for name, list := range skills {
		if t := db.Get(name); t != nil {
			t.Skills = list
		}
	}
}

func (t *MonsterTemplate) GetDropItems() []*DropItem {
	if len(t.DropItems) > 0 {
		return t.DropItems
	}

	defaults := GetDefaultDropTable().GetDropItems()
	result := make([]*DropItem, 0, len(defaults))
	for i := range defaults {
		result = append(result, &defaults[i])
	}
	return result
}

func (t *MonsterTemplate) AddDrop(drop *DropItem) {
	t.DropItems = append(t.DropItems, drop)
}

func FindMonsterTemplate(name string) *MonsterTemplate {
	return DefaultMonsterTemplateDB.Get(name)
}

func NewMonsterFromTemplate(name string) *TMonster {
	tpl := DefaultMonsterTemplateDB.Get(name)
	if tpl == nil {
		return nil
	}

	mon := NewMonster(0, tpl.Name, tpl.Appr)
	mon.Level = tpl.Level
	mon.HP = tpl.HP
	mon.MaxHP = tpl.HP
	mon.MP = tpl.MP
	mon.MaxMP = tpl.MP
	mon.AC = tpl.AC
	mon.MAC = tpl.MAC
	mon.DC = tpl.DC
	mon.MaxDC = tpl.MaxDC
	mon.MC = tpl.MC
	mon.SC = tpl.SC
	mon.Exp = tpl.Exp
	mon.Gold = tpl.Gold
	mon.WalkSpeed = tpl.WalkSpeed
	mon.RunSpeed = tpl.RunSpeed
	mon.AttackRange = tpl.AttackRange
	mon.ViewRange = tpl.ViewRange
	mon.HitRate = tpl.HitRate
	mon.WalkStep = tpl.WalkStep
	mon.WalkWait = tpl.WalkWait
	mon.HitSpeed = tpl.AttackSpeed
	mon.Undead = tpl.Undead
	mon.NoDropItem = tpl.NoDropItem
	mon.NoGold = tpl.NoGold
	mon.DropItemList = append(mon.DropItemList, tpl.DropItems...)
	mon.ApplyMir3Ability()
	for _, sk := range tpl.Skills {
		if sk != nil {
			skillCopy := *sk
			mon.SkillList = append(mon.SkillList, &skillCopy)
		}
	}
	mon.RaceServer = tpl.Race
	mon.RaceImg = tpl.RaceImg
	mon.MonsterType = RACE_MONSTER
	if tpl.Race == protocol.RC_GUARD || tpl.Race == protocol.RC_ARCHERGUARD {
		mon.AIMode = AI_MODE_GUARD
	}

	return mon
}

func (m *TMonster) GetFeature() int32 {
	return int32(uint32(m.Appr)<<16) | int32(m.RaceImg)
}

func (m *TMonster) GetCharDesc() *protocol.TCharDesc {
	return &protocol.TCharDesc{
		Feature:   m.GetFeature(),
		Status:    0,
		Level:     m.Level,
		HP:        m.HP,
		MaxHP:     m.MaxHP,
		AddStatus: 0,
	}
}

func (m *TMonster) GetDropItemList() []*DropItem {
	if len(m.DropItemList) > 0 {
		return m.DropItemList
	}
	if tpl := DefaultMonsterTemplateDB.Get(m.MonsterName); tpl != nil {
		return tpl.GetDropItems()
	}

	defaults := GetDefaultDropTable().GetDropItems()
	result := make([]*DropItem, 0, len(defaults))
	for i := range defaults {
		result = append(result, &defaults[i])
	}
	return result
}

func (m *TMonster) MakeDropUserItem(drop *DropItem) *item.TUserItem {
	attr := item.FindItem(drop.ItemName)
	index := 0
	if attr != nil {
		index = attr.Index
	}

	userItem := item.NewUserItem(index)
	if userItem == nil {
		return nil
	}

	userItem.Dura = drop.MaxDura
	userItem.DuraMax = drop.MaxDura

	if attr != nil {
		userItem.Dura = attr.DuraMax
		userItem.DuraMax = attr.DuraMax
		item.RandomUpgrade(userItem, attr)
	}

	return userItem
}
