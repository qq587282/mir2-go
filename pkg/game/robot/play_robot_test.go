package robot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
)

const playRobotScript = `ROBOT_AUTORUN RUNNPC_LABEL SEC 10 @auto
ROBOT_AUTORUN RUNNPC_LABEL MIN 5 @work

[@auto]
GIVE 金创药(小) 1
SAY 自动任务

[@work]
GIVE 金创药(小) 2
SAY 工作完成
`

func TestLoadPlayRobotFile(t *testing.T) {
	dir := t.TempDir()

	scriptPath := filepath.Join(dir, "auto.txt")
	if err := os.WriteFile(scriptPath, []byte(playRobotScript), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	listPath := filepath.Join(dir, "Robot.txt")
	content := "hero auto.txt 1\n disabled auto.txt 0\n"
	if err := os.WriteFile(listPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}

	m := NewPlayRobotManager()
	if err := m.LoadFile(listPath); err != nil {
		t.Fatalf("load: %v", err)
	}

	if m.Count() != 1 {
		t.Fatalf("expected 1 play robot, got %d", m.Count())
	}

	r := m.GetRobot("hero")
	if r == nil {
		t.Fatal("play robot not registered")
	}
	if len(r.AutoRuns) != 2 {
		t.Fatalf("expected 2 autoruns, got %d", len(r.AutoRuns))
	}
}

func TestLoadPlayRobotMissingFile(t *testing.T) {
	m := NewPlayRobotManager()
	if err := m.LoadFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestPlayRobotRunForEnabledPlayer(t *testing.T) {
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "auto.txt")
	if err := os.WriteFile(scriptPath, []byte(playRobotScript), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	listPath := filepath.Join(dir, "Robot.txt")
	if err := os.WriteFile(listPath, []byte("hero auto.txt 1\n"), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}

	m := NewPlayRobotManager()
	if err := m.LoadFile(listPath); err != nil {
		t.Fatalf("load: %v", err)
	}

	player := actor.NewPlayer(8501, "hero")
	player.RobotEnabled = true

	start := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	m.RunFor(player, start)
	if len(player.BagItems) != 0 {
		t.Fatal("interval task should wait one interval before first run")
	}

	m.RunFor(player, start.Add(11*time.Second))
	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 item from @auto, got %d", len(player.BagItems))
	}
}

func TestPlayRobotSkipsDisabledPlayer(t *testing.T) {
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "auto.txt")
	if err := os.WriteFile(scriptPath, []byte(playRobotScript), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	listPath := filepath.Join(dir, "Robot.txt")
	if err := os.WriteFile(listPath, []byte("hero auto.txt 1\n"), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}

	m := NewPlayRobotManager()
	if err := m.LoadFile(listPath); err != nil {
		t.Fatalf("load: %v", err)
	}

	player := actor.NewPlayer(8502, "hero")
	player.RobotEnabled = false

	m.RunFor(player, time.Now())
	if len(player.BagItems) != 0 {
		t.Fatal("disabled robot should not run")
	}
}

func TestPlayRobotIntervalRespectsLastRun(t *testing.T) {
	ar := &AutoRun{Method: ScheduleIntervalSec, Interval: 10 * time.Second, Label: "a"}

	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	if ar.dueFor(now, now.Add(-5*time.Second), 1) {
		t.Fatal("interval should not expire after 5s")
	}
	if !ar.dueFor(now, now.Add(-10*time.Second), 1) {
		t.Fatal("interval should expire after 10s")
	}
}

func TestPlayRobotReload(t *testing.T) {
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "auto.txt")
	if err := os.WriteFile(scriptPath, []byte(playRobotScript), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	listPath := filepath.Join(dir, "Robot.txt")
	if err := os.WriteFile(listPath, []byte("hero auto.txt 1\n"), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}

	m := NewPlayRobotManager()
	if err := m.LoadFile(listPath); err != nil {
		t.Fatalf("load: %v", err)
	}

	if err := os.WriteFile(listPath, []byte("hero auto.txt 1\nother auto.txt 1\n"), 0o644); err != nil {
		t.Fatalf("rewrite list: %v", err)
	}

	if err := m.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if m.Count() != 2 {
		t.Fatalf("expected 2 robots after reload, got %d", m.Count())
	}
}
