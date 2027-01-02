package main

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestLoadMiniMapsFrom(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MiniMap.txt")
	content := "; comment\n0 101\n3\t106\n0122 205\nBad 0\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	prev := miniMapIndexes
	t.Cleanup(func() { miniMapIndexes = prev })

	if got := loadMiniMapsFrom(path); got != 3 {
		t.Fatalf("expected 3 minimap entries, got %d", got)
	}
	if got := getMiniMapIndex("0"); got != 101 {
		t.Fatalf("map 0 minimap index = %d, want 101", got)
	}
	if got := getMiniMapIndex("3"); got != 106 {
		t.Fatalf("map 3 minimap index = %d, want 106", got)
	}
	if got := getMiniMapIndex("0122"); got != 205 {
		t.Fatalf("map 0122 minimap index = %d, want 205", got)
	}
	if got := getMiniMapIndex("missing"); got != 0 {
		t.Fatalf("missing map minimap index = %d, want 0", got)
	}
}

func TestLoadMapQuestsFrom(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MapQuest.txt")
	content := "; comment\n12 [401] 1 RootSpider * Q1RootSpider\n0 [402] 2 * * Q2Any\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	prev := mapQuestList
	t.Cleanup(func() { mapQuestList = prev })

	if got := loadMapQuestsFrom(path); got != 2 {
		t.Fatalf("expected 2 quests, got %d", got)
	}

	list := mapQuestList["12"]
	if len(list) != 1 {
		t.Fatalf("expected 1 quest on map 12, got %d", len(list))
	}
	if list[0].Flag != 401 || list[0].Cond != 1 || list[0].Monster != "RootSpider" || list[0].Trigger != "Q1RootSpider" {
		t.Fatalf("unexpected quest: %+v", list[0])
	}
	if mapQuestList["0"][0].Monster != "*" {
		t.Fatalf("wildcard monster should be kept: %+v", mapQuestList["0"][0])
	}
}

func TestLoadGuardsFrom(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	prevMap := MapMgr
	prevTpl := actor.DefaultMonsterTemplateDB.Templates
	MapMgr = gamemap.NewMapManager()
	actor.DefaultMonsterTemplateDB.Add(&actor.MonsterTemplate{
		Name:      "Guard",
		Race:      11,
		Appr:      12,
		Level:     99,
		HP:        9999,
		MaxDC:     200,
		WalkSpeed: 500,
	})
	t.Cleanup(func() {
		MapMgr = prevMap
		actor.DefaultMonsterTemplateDB.Mutex.Lock()
		actor.DefaultMonsterTemplateDB.Templates = prevTpl
		actor.DefaultMonsterTemplateDB.Mutex.Unlock()
	})

	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "GuardList.txt")
	content := ";Mob Map x y dir\nGuard 0 275, 212 : 7\nGuard 0 280, 207 : 1\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := loadGuardsFrom(path); got != 2 {
		t.Fatalf("expected 2 guards, got %d", got)
	}

	m := MapMgr.GetMap("0")
	if m == nil {
		t.Fatal("map missing")
	}
	if got := len(m.GetMonsters()); got != 2 {
		t.Fatalf("expected 2 guards on map, got %d", got)
	}
}
