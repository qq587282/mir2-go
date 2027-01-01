package gamemap

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseMapRoute(t *testing.T) {
	src, sx, sy, dst, dx, dy, ok := parseMapRoute("0    346,186  -> 0122    11,41")
	if !ok {
		t.Fatal("expected route to parse")
	}
	if src != "0" || sx != 346 || sy != 186 || dst != "0122" || dx != 11 || dy != 41 {
		t.Fatalf("unexpected route: %s %d %d %s %d %d", src, sx, sy, dst, dx, dy)
	}

	if _, _, _, _, _, _, ok := parseMapRoute("[0] Bichon"); ok {
		t.Fatal("map info line should not parse as route")
	}
}

func TestGameMapGate(t *testing.T) {
	m := NewGameMap("0", "")
	m.AddGate(346, 186, "0122", 11, 41)

	gate := m.GetGate(346, 186)
	if gate == nil {
		t.Fatal("expected gate")
	}
	if gate.TargetMap != "0122" || gate.TargetX != 11 || gate.TargetY != 41 {
		t.Fatalf("unexpected gate: %+v", gate)
	}
	if m.GetGate(1, 1) != nil {
		t.Fatal("unexpected gate at empty cell")
	}
}

func TestGameMapDoor(t *testing.T) {
	m := NewGameMap("0", "")
	m.Width, m.Height = 20, 20
	m.Cells = make([][]TMapCellInfo, 20)
	for i := range m.Cells {
		m.Cells[i] = make([]TMapCellInfo, 20)
	}
	m.Cells[10][10].Info.DoorIndex = 0x80 | 5
	m.Cells[11][10].Info.DoorIndex = 0x80 | 5

	if m.CanWalk(10, 10) {
		t.Fatal("closed door should block walking")
	}
	if !m.OpenDoor(10, 10) {
		t.Fatal("OpenDoor failed")
	}
	if !m.CanWalk(10, 10) || !m.CanWalk(11, 10) {
		t.Fatal("open door should allow walking")
	}
	if !m.IsDoorOpen(11, 10) {
		t.Fatal("door state should be shared by index")
	}
	changes := m.ProcessDoors(time.Now().Add(9 * time.Second))
	if len(changes) != 1 {
		t.Fatalf("expected one door change, got %d", len(changes))
	}
	if m.CanWalk(10, 10) {
		t.Fatal("door should close after timeout")
	}
}

func TestParseMapInfoLine(t *testing.T) {
	line := `[0] 比奇城|0 0 SAFE EXPRATE(200) SNOW(3) FOG(16777215) OPENSTORE DUEL NORECALLHERO`

	name, flags, ok := parseMapInfoLine(line)
	if !ok {
		t.Fatal("expected line to parse")
	}
	if name != "0" {
		t.Fatalf("unexpected map name: %q", name)
	}
	if !flags.SAFE || !flags.OPENSTORE || !flags.DUEL || !flags.NORECALLHERO {
		t.Fatalf("unexpected flags: %+v", flags)
	}
	if flags.EXPRATE != 200 {
		t.Fatalf("expected EXPRATE 200, got %d", flags.EXPRATE)
	}
	if !flags.SNOW || flags.SNOWLEVEL != 3 {
		t.Fatalf("unexpected snow flags: %+v", flags)
	}
	if !flags.M3FOG || flags.M3FOGCOLOUR != 16777215 {
		t.Fatalf("unexpected fog flags: %+v", flags)
	}
}

func TestParseMapInfoLineNoFlags(t *testing.T) {
	_, flags, ok := parseMapInfoLine("[3] 沙巴克|0 0")
	if !ok {
		t.Fatal("expected line to parse")
	}
	if flags.SAFE || flags.DUEL || flags.SNOW || flags.M3FOG {
		t.Fatalf("unexpected flags: %+v", flags)
	}
}

func TestParseMapInfoInvalidLine(t *testing.T) {
	if _, _, ok := parseMapInfoLine("not a map line"); ok {
		t.Fatal("expected parse failure")
	}
}

func TestLoadMapInfoFile(t *testing.T) {
	mm := NewMapManager()

	m := NewGameMap("0", "")
	mm.Maps["0"] = m

	path := filepath.Join(t.TempDir(), "MapInfo.txt")
	content := "; comment\n[0] 比奇城|0 0 SAFE FIGHTPK\n[1] 石林|0 0 DARK\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := mm.LoadMapInfoFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if !m.Flag.SAFE || !m.Flag.FIGHTPK {
		t.Fatalf("flags not applied: %+v", m.Flag)
	}
}

func TestLoadMapInfoMissingFile(t *testing.T) {
	mm := NewMapManager()
	if err := mm.LoadMapInfoFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
