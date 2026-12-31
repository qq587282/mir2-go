package actor

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

type TMonGenInfo struct {
	MapName         string
	X               int
	Y               int
	Range           int
	MonName         string
	Count           int
	ZenTime         time.Duration
	MissionGenRate  int
	ChangeColorType int

	Race      byte
	CertList  []*TMonster
	Envir     *gamemap.GameMap
	StartTick time.Time
}

func NewMonGenInfo() *TMonGenInfo {
	return &TMonGenInfo{
		CertList: make([]*TMonster, 0),
	}
}

func (mg *TMonGenInfo) AliveCount() int {
	count := 0
	alive := mg.CertList[:0]
	for _, mon := range mg.CertList {
		if mon != nil && mon.Alive {
			alive = append(alive, mon)
			count++
		}
	}
	mg.CertList = alive
	return count
}

type MonsterGenManager struct {
	GenList   []*TMonGenInfo
	Mutex     sync.RWMutex
	regenTick time.Time
	RegenTime time.Duration
}

var DefaultMonsterGenManager *MonsterGenManager

func init() {
	DefaultMonsterGenManager = NewMonsterGenManager()
}

func NewMonsterGenManager() *MonsterGenManager {
	return &MonsterGenManager{
		GenList:   make([]*TMonGenInfo, 0),
		RegenTime: time.Second,
	}
}

func GetMonsterGenManager() *MonsterGenManager {
	return DefaultMonsterGenManager
}

func (mg *MonsterGenManager) Add(gen *TMonGenInfo) {
	mg.Mutex.Lock()
	defer mg.Mutex.Unlock()
	mg.GenList = append(mg.GenList, gen)
}

func (mg *MonsterGenManager) GetGenList() []*TMonGenInfo {
	mg.Mutex.RLock()
	defer mg.Mutex.RUnlock()

	result := make([]*TMonGenInfo, len(mg.GenList))
	copy(result, mg.GenList)
	return result
}

func (mg *MonsterGenManager) LoadDefaults() {
	defaults := []*TMonGenInfo{
		{MapName: "0", X: 300, Y: 600, Range: 8, MonName: "鸡", Count: 10, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 320, Y: 600, Range: 8, MonName: "鹿", Count: 10, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 340, Y: 600, Range: 8, MonName: "多钩猫", Count: 8, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 360, Y: 600, Range: 8, MonName: "钉槌猫", Count: 8, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 300, Y: 620, Range: 8, MonName: "稻草人", Count: 6, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 320, Y: 620, Range: 8, MonName: "火罐儿", Count: 6, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 340, Y: 620, Range: 8, MonName: "落樱神斧", Count: 5, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 360, Y: 620, Range: 8, MonName: "虎卫将军", Count: 4, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 300, Y: 640, Range: 10, MonName: "骷髅", Count: 8, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 340, Y: 640, Range: 10, MonName: "白野猪", Count: 5, ZenTime: time.Minute, MissionGenRate: 100},
		{MapName: "0", X: 380, Y: 640, Range: 10, MonName: "邪恶钳虫", Count: 5, ZenTime: time.Minute, MissionGenRate: 100},
	}

	for _, gen := range defaults {
		gen.Envir = gamemap.GetMapManager().GetMap(gen.MapName)
		if gen.Envir == nil {
			continue
		}
		if tpl := GetMonsterTemplate(gen.MonName); tpl != nil {
			gen.Race = tpl.Race
		}
		mg.Add(gen)
	}
}

func (mg *MonsterGenManager) LoadFromFile(path string) error {
	return mg.loadFile(path, 0)
}

const maxMonGenIncludeDepth = 4

func (mg *MonsterGenManager) loadFile(path string, depth int) error {
	if depth > maxMonGenIncludeDepth {
		return fmt.Errorf("monster gen: include depth exceeded")
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		// loadgen <文件名>：加载 envir/MonGen/ 下的分文件
		if strings.HasPrefix(strings.ToLower(line), "loadgen") {
			fields := splitQuotedFields(line)
			if len(fields) < 2 {
				continue
			}
			includePath := filepath.Join(filepath.Dir(path), "MonGen", fields[1])
			if err := mg.loadFile(includePath, depth+1); err != nil {
				continue
			}
			continue
		}

		fields := splitQuotedFields(line)
		if len(fields) < 7 {
			continue
		}

		gen := NewMonGenInfo()
		gen.MapName = fields[0]
		gen.X, _ = strconv.Atoi(fields[1])
		gen.Y, _ = strconv.Atoi(fields[2])
		gen.MonName = strings.Trim(fields[3], "\"")
		gen.Range, _ = strconv.Atoi(fields[4])
		gen.Count, _ = strconv.Atoi(fields[5])

		zenMinutes, err := strconv.Atoi(fields[6])
		if err != nil || zenMinutes <= 0 {
			continue
		}
		gen.ZenTime = time.Duration(zenMinutes) * time.Minute

		if len(fields) > 7 {
			gen.MissionGenRate, _ = strconv.Atoi(fields[7])
		}
		if len(fields) > 8 {
			gen.ChangeColorType, _ = strconv.Atoi(fields[8])
		}

		gen.Envir = gamemap.GetMapManager().GetMap(gen.MapName)
		if gen.Envir == nil {
			continue
		}
		if tpl := GetMonsterTemplate(gen.MonName); tpl != nil {
			gen.Race = tpl.Race
		}
		mg.Add(gen)
	}

	return scanner.Err()
}

// splitQuotedFields 按空白切分，但保留双引号内的空格（怪物名可能包含空格）。
func splitQuotedFields(line string) []string {
	fields := make([]string, 0, 12)
	var current strings.Builder
	inQuote := false

	for _, r := range line {
		switch {
		case r == '"':
			inQuote = !inQuote
			current.WriteRune(r)
		case (r == ' ' || r == '\t') && !inQuote:
			if current.Len() > 0 {
				fields = append(fields, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		fields = append(fields, current.String())
	}

	return fields
}

func (mg *MonsterGenManager) Process() {
	mg.Mutex.Lock()
	if time.Since(mg.regenTick) < mg.RegenTime {
		mg.Mutex.Unlock()
		return
	}
	mg.regenTick = time.Now()

	gens := make([]*TMonGenInfo, len(mg.GenList))
	copy(gens, mg.GenList)
	mg.Mutex.Unlock()

	for _, gen := range gens {
		if gen == nil || gen.MonName == "" {
			continue
		}
		if !gen.StartTick.IsZero() && time.Since(gen.StartTick) < gen.ZenTime {
			continue
		}

		alive := gen.AliveCount()
		if alive >= gen.Count {
			continue
		}

		need := gen.Count - alive
		if need > 10 {
			need = 10
		}
		if mg.RegenMonsters(gen, need) {
			gen.StartTick = time.Now()
		}
	}
}

func (mg *MonsterGenManager) RegenMonsters(gen *TMonGenInfo, count int) bool {
	if gen == nil || gen.Envir == nil {
		return false
	}

	created := false
	for i := 0; i < count; i++ {
		nx := gen.X - gen.Range + rand.Intn(gen.Range*2+1)
		ny := gen.Y - gen.Range + rand.Intn(gen.Range*2+1)

		if !gen.Envir.CanWalk(nx, ny) {
			continue
		}

		mon := NewMonsterFromTemplate(gen.MonName)
		if mon == nil {
			continue
		}

		mon.MapName = gen.MapName
		mon.X = nx
		mon.Y = ny
		mon.HomeX = nx
		mon.HomeY = ny
		mon.RaceServer = gen.Race

		GetMonsterManager().AddMonster(mon)
		gen.Envir.AddMonster(mon)
		gen.CertList = append(gen.CertList, mon)
		mon.BroadcastAppear()
		mon.SayMsg(MonSayMonGen, nil)
		created = true
	}

	return created
}

func (mg *MonsterGenManager) RemoveMonster(mon *TMonster) {
	if mon == nil {
		return
	}

	mg.Mutex.Lock()
	defer mg.Mutex.Unlock()

	for _, gen := range mg.GenList {
		for i, m := range gen.CertList {
			if m == mon {
				gen.CertList = append(gen.CertList[:i], gen.CertList[i+1:]...)
				return
			}
		}
	}
}
