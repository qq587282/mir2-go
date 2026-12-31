package actor

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

// MonSayEntry 对应 MonSayMsg.txt 中的一条怪物喊话。
type MonSayEntry struct {
	State int
	Rate  int
	Color int
	Text  string
}

const (
	MonSayKillHuman = 0
	MonSayUnderFire = 1
	MonSayDie       = 2
	MonSayMonGen    = 3
)

var (
	monSayMutex sync.RWMutex
	monSayList  = map[string][]*MonSayEntry{}
)

// OnMonsterSay 由服务端注入，用于发送怪物喊话。
var OnMonsterSay func(mon *TMonster, text string, color int, state int, target *Player)

// LoadMonSayMsg 读取 MonSayMsg.txt（状态 机率 颜色 怪物名 文本）。
func LoadMonSayMsg(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	list := make(map[string][]*MonSayEntry)
	count := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		state, errState := strconv.Atoi(fields[0])
		rate, errRate := strconv.Atoi(fields[1])
		color, errColor := strconv.Atoi(fields[2])
		if errState != nil || errRate != nil || errColor != nil {
			continue
		}
		if state < 0 || state > 3 || rate <= 0 || color < 0 || color > 3 {
			continue
		}

		name := strings.ToLower(fields[3])
		text := strings.Join(fields[4:], " ")
		list[name] = append(list[name], &MonSayEntry{State: state, Rate: rate, Color: color, Text: text})
		count++
	}

	monSayMutex.Lock()
	monSayList = list
	monSayMutex.Unlock()

	return count, nil
}

// SayMsg 按状态随机触发怪物喊话。
func (m *TMonster) SayMsg(state int, attacker Actor) {
	if m == nil {
		return
	}

	monSayMutex.RLock()
	entries := monSayList[strings.ToLower(m.MonsterName)]
	monSayMutex.RUnlock()
	if len(entries) == 0 {
		return
	}

	target, _ := attacker.(*Player)
	attackName := ""
	if attacker != nil {
		if target != nil {
			attackName = target.Name
		} else if mon, ok := attacker.(*TMonster); ok && mon.Master != nil {
			target = mon.Master
			attackName = mon.Master.Name
		}
	}

	for _, entry := range entries {
		if entry.State != state || rand.Intn(entry.Rate) != 0 {
			continue
		}

		text := strings.ReplaceAll(entry.Text, "%s", m.MonsterName)
		text = strings.ReplaceAll(text, "%d", attackName)
		if OnMonsterSay != nil {
			OnMonsterSay(m, text, entry.Color, state, target)
		}
		break
	}
}
