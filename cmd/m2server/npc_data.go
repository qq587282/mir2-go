package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/npc"
)

// StartPoint 是 StartPoint.txt 中的一个出生点。
type StartPoint struct {
	X, Y int
}

var (
	startPointMutex sync.RWMutex
	startPoints           = map[string][]StartPoint{}
	nextNpcID       int32 = 100000
)

func allocNpcID() int32 {
	nextNpcID++
	return nextNpcID
}

// loadNpcs 读取 Npcs.txt 与 Merchant.txt，创建 NPC 并放入对应地图。
func loadNpcs() {
	count := loadNpcFile("envir/Npcs.txt", false)
	count += loadNpcFile("envir/Merchant.txt", true)
	logger.Info("NPCs loaded", zap.Int("count", count))
}

func loadNpcFile(path string, merchantFormat bool) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	count := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)

		var name, script, mapName, appr string
		var x, y int

		if merchantFormat {
			if len(fields) < 7 {
				continue
			}
			script = fields[0]
			mapName = fields[1]
			x, _ = strconv.Atoi(fields[2])
			y, _ = strconv.Atoi(fields[3])
			name = strings.Trim(fields[4], "\"")
			appr = fields[6]
		} else {
			if len(fields) < 6 {
				continue
			}
			name = strings.Trim(fields[0], "\"")
			mapName = fields[2]
			script = name
			x, _ = strconv.Atoi(fields[3])
			y, _ = strconv.Atoi(fields[4])
			appr = fields[6]
		}

		if name == "" || mapName == "" {
			continue
		}

		np := npc.NewNormNpc(allocNpcID(), name, mapName, x, y)
		scriptDir := "Npc_def"
		if merchantFormat {
			scriptDir = "Market_def"
		}
		np.ScriptFile = filepath.Join("envir", scriptDir, fmt.Sprintf("%s-%s.txt", script, mapName))
		np.GoodsList = loadNpcGoods(np.ScriptFile)
		if apprValue, err := strconv.Atoi(appr); err == nil {
			np.Appr = uint16(apprValue)
		}
		if merchantFormat {
			np.NPCType = npc.NPC_MERCHANT
		}

		NpcMgr.AddNPC(np)
		if m := MapMgr.GetMap(mapName); m != nil {
			m.AddNPC(np)
		}
		count++
	}

	return count
}

// loadNpcGoods 解析 NPC 脚本中的 [goods] 段（物品名 数量 时间）。
func loadNpcGoods(scriptPath string) []npc.TGoods {
	if scriptPath == "" {
		return nil
	}

	data, err := os.ReadFile(scriptPath)
	if err != nil {
		return nil
	}

	var goods []npc.TGoods
	inGoods := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inGoods = strings.EqualFold(strings.Trim(line, "[]"), "goods")
			continue
		}
		if !inGoods {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		amount, errAmount := strconv.Atoi(fields[1])
		if errAmount != nil || amount <= 0 {
			amount = 1
		}
		timeMin := 0
		if len(fields) > 2 {
			timeMin, _ = strconv.Atoi(fields[2])
		}

		goods = append(goods, npc.TGoods{
			ItemName:   fields[0],
			Count:      amount,
			RefillTime: uint32(timeMin),
		})
	}

	return goods
}

// loadStartPoints 读取 StartPoint.txt（地图 起点X 起点Y ...）。
func loadStartPoints() {
	data, err := os.ReadFile("envir/StartPoint.txt")
	if err != nil {
		return
	}

	points := map[string][]StartPoint{}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		x, errX := strconv.Atoi(fields[1])
		y, errY := strconv.Atoi(fields[2])
		if errX != nil || errY != nil {
			continue
		}

		points[fields[0]] = append(points[fields[0]], StartPoint{X: x, Y: y})
	}

	startPointMutex.Lock()
	startPoints = points
	startPointMutex.Unlock()

	logger.Info("Start points loaded", zap.Int("maps", len(points)))
}

// randomStartPoint 返回指定地图的随机出生点。
func randomStartPoint(mapName string) (int, int, bool) {
	startPointMutex.RLock()
	defer startPointMutex.RUnlock()

	list := startPoints[mapName]
	if len(list) == 0 {
		return 0, 0, false
	}

	point := list[randInt(len(list))]
	return point.X, point.Y, true
}
