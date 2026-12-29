package actor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestSplitQuotedFields(t *testing.T) {
	fields := splitQuotedFields(`0 100 200 "爆炸杖 盗贼" 5 3 10 100 0`)
	if len(fields) != 9 {
		t.Fatalf("expected 9 fields, got %d: %v", len(fields), fields)
	}
	if fields[3] != `"爆炸杖 盗贼"` {
		t.Fatalf("quoted name should keep spaces, got %q", fields[3])
	}
	if fields[4] != "5" || fields[5] != "3" || fields[6] != "10" {
		t.Fatalf("unexpected fields: %v", fields)
	}
}

func TestSplitQuotedFieldsSimple(t *testing.T) {
	fields := splitQuotedFields("0\t100\t200\t鸡\t5\t3\t10")
	if len(fields) != 7 {
		t.Fatalf("expected 7 fields, got %v", fields)
	}
}

func TestLoadMonGenFromFile(t *testing.T) {
	m, err := gamemap.GetMapManager().LoadMap("943", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	_ = m

	dir := t.TempDir()
	path := filepath.Join(dir, "MonGen.txt")
	content := `; 注释行
943 100 200 "测试怪物" 5 3 10 100 0
943 110 210 测试怪物2 2 1 5
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mg := NewMonsterGenManager()
	if err := mg.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	gens := mg.GetGenList()
	if len(gens) != 2 {
		t.Fatalf("expected 2 spawn points, got %d", len(gens))
	}

	first := gens[0]
	if first.MapName != "943" || first.X != 100 || first.Y != 200 {
		t.Fatalf("unexpected position: %+v", first)
	}
	if first.MonName != "测试怪物" {
		t.Fatalf("unexpected monster name: %q", first.MonName)
	}
	if first.Range != 5 || first.Count != 3 {
		t.Fatalf("unexpected range/count: %+v", first)
	}
	if first.ZenTime != 10*time.Minute {
		t.Fatalf("unexpected zen time: %v", first.ZenTime)
	}
	if first.MissionGenRate != 100 {
		t.Fatalf("unexpected mission rate: %d", first.MissionGenRate)
	}
}

func TestLoadMonGenIncludeFile(t *testing.T) {
	if _, err := gamemap.GetMapManager().LoadMap("944", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	dir := t.TempDir()
	subDir := filepath.Join(dir, "MonGen")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	if err := os.WriteFile(filepath.Join(subDir, "map.txt"), []byte("944 10 20 测试怪物 1 2 3\n"), 0o644); err != nil {
		t.Fatalf("write sub: %v", err)
	}

	path := filepath.Join(dir, "MonGen.txt")
	if err := os.WriteFile(path, []byte("loadgen map.txt\n"), 0o644); err != nil {
		t.Fatalf("write main: %v", err)
	}

	mg := NewMonsterGenManager()
	if err := mg.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := len(mg.GetGenList()); got != 1 {
		t.Fatalf("expected 1 spawn from include, got %d", got)
	}
}

func TestLoadMonGenMissingFile(t *testing.T) {
	mg := NewMonsterGenManager()
	if err := mg.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadMonGenSkipsInvalid(t *testing.T) {
	if _, err := gamemap.GetMapManager().LoadMap("945", ""); err != nil {
		t.Fatalf("load map: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "MonGen.txt")
	content := `945 10 20 测试怪物 1 2 0
945 10
945 10 20 测试怪物 1 2 5
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mg := NewMonsterGenManager()
	if err := mg.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := len(mg.GetGenList()); got != 1 {
		t.Fatalf("only valid line should load, got %d", got)
	}
}
