package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/item"
)

// setupConfig 对应 Mir200/!Setup.txt 中 Go 端实际使用的全局参数。
type setupConfig struct {
	ClearDropOnFloorItemTime int
	CanShoutMsgLevel         int
	MonsterPowerRate         int
	CastleTaxRate            int
	HumanMaxGold             int32
	ItemMaxStarCount         int
	BuildGuildPrice          int32
}

var setupCfg = setupConfig{
	ClearDropOnFloorItemTime: 60 * 60 * 1000,
	CanShoutMsgLevel:         0,
	MonsterPowerRate:         10,
	CastleTaxRate:            5,
	HumanMaxGold:             50000000,
	ItemMaxStarCount:         20,
	BuildGuildPrice:          1000000,
}

// loadSetupConfig 读取 !Setup.txt（INI，键值对）。
func loadSetupConfig(path string) {
	values, err := parseINIFile(path)
	if err != nil {
		logger.Info("No !Setup.txt, using default setup", zap.Error(err))
		return
	}

	getInt := func(key string, def int) int {
		if v, ok := values[strings.ToUpper(key)]; ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
		return def
	}

	setupCfg.ClearDropOnFloorItemTime = getInt("CLEARDROPONFLOORITEMTIME", setupCfg.ClearDropOnFloorItemTime)
	setupCfg.CanShoutMsgLevel = getInt("CANSHOUTMSGLEVEL", setupCfg.CanShoutMsgLevel)
	setupCfg.MonsterPowerRate = getInt("MONSTERPOWERRATE", setupCfg.MonsterPowerRate)
	setupCfg.CastleTaxRate = getInt("CASTLETAXRATE", setupCfg.CastleTaxRate)
	setupCfg.HumanMaxGold = int32(getInt("HUMANMAXGOLD", int(setupCfg.HumanMaxGold)))
	setupCfg.ItemMaxStarCount = getInt("ITEMMAXSTARCOUNT", setupCfg.ItemMaxStarCount)
	setupCfg.BuildGuildPrice = int32(getInt("BUILDGUILD", int(setupCfg.BuildGuildPrice)))

	if setupCfg.ClearDropOnFloorItemTime > 0 {
		item.DefaultFloorItemLifetime = time.Duration(setupCfg.ClearDropOnFloorItemTime) * time.Millisecond
	}
	if setupCfg.MonsterPowerRate <= 0 {
		setupCfg.MonsterPowerRate = 10
	}

	logger.Info("Setup config loaded",
		zap.Int("clearDropMs", setupCfg.ClearDropOnFloorItemTime),
		zap.Int("shoutLevel", setupCfg.CanShoutMsgLevel),
		zap.Int("monsterPowerRate", setupCfg.MonsterPowerRate),
		zap.Int("castleTaxRate", setupCfg.CastleTaxRate),
	)
}

// parseINIFile 读取 INI 文件为 大写键 -> 值 的映射（忽略分段）。
func parseINIFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	values := map[string]string{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimSuffix(scanner.Text(), "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(line[:idx]))
		values[key] = strings.TrimSpace(line[idx+1:])
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}
