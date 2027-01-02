package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
)

// MapQuest 定义一条地图任务触发规则（对应 Envir/MapQuest.txt）。
type MapQuest struct {
	MapName string
	Flag    int32
	Cond    int32
	Monster string
	Wearing string
	Trigger string
}

var mapQuestList = map[string][]*MapQuest{}

var miniMapIndexes = map[string]uint16{}

// loadGuards 读取 GuardList.txt，把守卫作为怪物放到指定地图。
func loadGuards() {
	logger.Info("Guards loaded", zap.Int("count", loadGuardsFrom("envir/GuardList.txt")))
}

func loadGuardsFrom(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Info("No GuardList.txt, guards disabled", zap.Error(err))
		return 0
	}

	count := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		name := fields[0]
		mapName := fields[1]
		x, errX := strconv.Atoi(strings.TrimSuffix(fields[2], ","))
		y, errY := strconv.Atoi(strings.TrimSuffix(fields[3], ","))
		if errX != nil || errY != nil {
			continue
		}

		m := MapMgr.GetMap(mapName)
		if m == nil {
			continue
		}

		mon := actor.NewMonsterFromTemplate(name)
		if mon == nil {
			continue
		}

		mon.MapName = mapName
		mon.X = x
		mon.Y = y
		mon.HomeX = x
		mon.HomeY = y
		mon.Direction = guardDirection(fields)
		mon.AIMode = actor.AI_MODE_GUARD
		mon.Alive = true

		actor.GetMonsterManager().AddMonster(mon)
		m.AddMonster(mon)
		count++
	}

	return count
}

// guardDirection 解析 `Guard 0 275, 212 : 7` 中的方向。
func guardDirection(fields []string) byte {
	for i := 4; i < len(fields); i++ {
		if v, err := strconv.Atoi(fields[i]); err == nil {
			return byte(v & 0x07)
		}
	}
	return 0
}

// loadMiniMaps 读取 MiniMap.txt（地图名 小地图编号），保存地图名到小地图编号的映射。
func loadMiniMaps() {
	if count := loadMiniMapsFrom("envir/MiniMap.txt"); count > 0 {
		logger.Info("MiniMap entries loaded", zap.Int("count", count))
	}
}

func loadMiniMapsFrom(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	indexes := make(map[string]uint16)
	count := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		idx, err := strconv.Atoi(fields[1])
		if err != nil || idx <= 0 || idx > 0xFFFF {
			continue
		}
		indexes[strings.ToLower(fields[0])] = uint16(idx)
		count++
	}

	miniMapIndexes = indexes
	return count
}

func getMiniMapIndex(mapName string) uint16 {
	if mapName == "" {
		return 0
	}
	return miniMapIndexes[strings.ToLower(mapName)]
}

// loadMapQuests 读取 MapQuest.txt（地图 [标记] 条件 怪物 装备 触发脚本）。
func loadMapQuests() {
	logger.Info("Map quests loaded", zap.Int("count", loadMapQuestsFrom("envir/MapQuest.txt")))
}

func loadMapQuestsFrom(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Info("No MapQuest.txt, map quests disabled", zap.Error(err))
		return 0
	}

	mapQuestList = map[string][]*MapQuest{}
	count := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		quest := &MapQuest{
			MapName: fields[0],
			Flag:    parseQuestIndex(fields[1]),
			Cond:    int32(atoiDefault(fields[2], 0)),
			Monster: fields[3],
		}
		if len(fields) > 4 {
			quest.Wearing = fields[4]
		}
		if len(fields) > 5 {
			quest.Trigger = strings.TrimSuffix(fields[5], ".txt")
		}
		if quest.Flag < 0 || quest.Trigger == "" {
			continue
		}

		mapQuestList[quest.MapName] = append(mapQuestList[quest.MapName], quest)
		count++
	}

	return count
}

func atoiDefault(value string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return def
	}
	return n
}

// parseQuestIndex 解析 `[401]` 形式的任务标记。
func parseQuestIndex(param string) int32 {
	value := strings.TrimSpace(param)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")
	idx, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || idx < 0 {
		return -1
	}
	return int32(idx)
}

// processMapQuest 在玩家击杀怪物后检查并执行地图任务脚本。
func processMapQuest(player *actor.Player, monsterName string) {
	if player == nil || player.MapName == "" {
		return
	}

	quests := mapQuestList[player.MapName]
	if len(quests) == 0 {
		return
	}

	for _, quest := range quests {
		if quest == nil {
			continue
		}
		if quest.Monster != "*" && !strings.EqualFold(quest.Monster, monsterName) {
			continue
		}
		if player.GetQuestFlag(quest.Flag) != quest.Cond {
			continue
		}

		path := filepath.Join("envir", "MapQuest_def", quest.Trigger+".txt")
		runScriptFile(player, path, "main")
	}
}
