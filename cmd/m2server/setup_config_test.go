package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/item"
)

func TestLoadSetupConfig(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevCfg := setupCfg
	prevLifetime := item.DefaultFloorItemLifetime
	t.Cleanup(func() {
		setupCfg = prevCfg
		item.DefaultFloorItemLifetime = prevLifetime
	})

	dir := t.TempDir()
	path := filepath.Join(dir, "Setup.txt")
	content := "[Setup]\nClearDropOnFloorItemTime=60000\nCanShoutMsgLevel=20\nMonsterPowerRate=15\nCastleTaxRate=7\nHumanMaxGold=1000\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	loadSetupConfig(path)

	if setupCfg.ClearDropOnFloorItemTime != 60000 {
		t.Fatalf("unexpected drop time: %d", setupCfg.ClearDropOnFloorItemTime)
	}
	if setupCfg.CanShoutMsgLevel != 20 || setupCfg.MonsterPowerRate != 15 || setupCfg.CastleTaxRate != 7 {
		t.Fatalf("unexpected setup: %+v", setupCfg)
	}
	if setupCfg.HumanMaxGold != 1000 {
		t.Fatalf("unexpected max gold: %d", setupCfg.HumanMaxGold)
	}
	if item.DefaultFloorItemLifetime != time.Minute {
		t.Fatalf("unexpected floor lifetime: %v", item.DefaultFloorItemLifetime)
	}
}
