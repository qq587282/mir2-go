package gamemap

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func writeTestMap(t *testing.T, path string, width, height int, blocked func(x, y int) bool) {
	t.Helper()

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create map file: %v", err)
	}
	defer file.Close()

	header := TMapHeader{
		Width:   uint16(width),
		Height:  uint16(height),
		Version: 0,
	}
	if err := binary.Write(file, binary.LittleEndian, &header); err != nil {
		t.Fatalf("write header: %v", err)
	}

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			info := TMapUnitInfo{}
			if blocked != nil && blocked(x, y) {
				info.BkImg = 0x8000
			}
			if err := binary.Write(file, binary.LittleEndian, &info); err != nil {
				t.Fatalf("write cell: %v", err)
			}
		}
	}
}

func TestLoadMapFileWalkFlags(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.map")

	writeTestMap(t, path, 4, 4, func(x, y int) bool {
		return x == 1 && y == 1
	})

	m := NewGameMap("test", path)
	if err := m.LoadFromFile(path); err != nil {
		t.Fatalf("load map failed: %v", err)
	}

	if m.Width != 4 || m.Height != 4 {
		t.Fatalf("expected 4x4 map, got %dx%d", m.Width, m.Height)
	}

	if !m.CanWalk(0, 0) {
		t.Error("expected (0,0) to be walkable")
	}
	if m.CanWalk(1, 1) {
		t.Error("expected (1,1) to be blocked")
	}
	if m.CanWalk(-1, 0) || m.CanWalk(0, -1) || m.CanWalk(4, 0) || m.CanWalk(0, 4) {
		t.Error("out of bounds positions should not be walkable")
	}
}

func TestLoadMissingMapFallsBackToDefault(t *testing.T) {
	m := NewGameMap("missing", "does-not-exist.map")
	if err := m.LoadFromFile("does-not-exist.map"); err != nil {
		t.Fatalf("expected default map fallback, got error: %v", err)
	}

	if m.Width != 1000 || m.Height != 1000 {
		t.Errorf("expected default 1000x1000 map, got %dx%d", m.Width, m.Height)
	}
	if !m.CanWalk(500, 500) {
		t.Error("expected default map center to be walkable")
	}
}

func TestGetPlayersAndMonsters(t *testing.T) {
	m := NewGameMap("test", "")
	if err := m.LoadFromFile("does-not-exist.map"); err != nil {
		t.Fatalf("load default map: %v", err)
	}

	p := &testMapObject{id: 1, x: 10, y: 20, name: "p"}
	mon := &testMapObject{id: 2, x: 11, y: 21, name: "m"}

	m.AddPlayer(p)
	m.AddMonster(mon)

	if len(m.GetPlayers()) != 1 {
		t.Errorf("expected 1 player, got %d", len(m.GetPlayers()))
	}
	if len(m.GetMonsters()) != 1 {
		t.Errorf("expected 1 monster, got %d", len(m.GetMonsters()))
	}

	m.DelPlayer(1)
	m.DelMonster(2)

	if len(m.GetPlayers()) != 0 || len(m.GetMonsters()) != 0 {
		t.Error("expected empty maps after deletion")
	}
}

type testMapObject struct {
	id   int32
	x, y int
	name string
}

func (o *testMapObject) GetID() int32    { return o.id }
func (o *testMapObject) GetX() int       { return o.x }
func (o *testMapObject) GetY() int       { return o.y }
func (o *testMapObject) GetName() string { return o.name }
