package robot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
)

const robotScript = `; 机器人脚本
ROBOT_AUTORUN RUNNPC_LABEL RUNONMIN 5 @work
ROBOT_AUTORUN RUNNPC_LABEL SEC 3 @tick

[@work]
GIVE 金创药(小) 1
SAY 工作完成

[@tick]
SAY 定时触发
`

func writeRobotScript(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name+".txt")
	if err := os.WriteFile(path, []byte(robotScript), 0o644); err != nil {
		t.Fatalf("write robot script: %v", err)
	}
	return path
}

func TestParseAutoRunLine(t *testing.T) {
	cases := []struct {
		command string
		params  []string
		method  ScheduleType
	}{
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONMIN", "5", "@a"}, ScheduleMin},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONSEC", "3", "@a"}, ScheduleSec},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONHOUR", "10", "@a"}, ScheduleHour},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONDAY", "12:30", "@a"}, ScheduleDay},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONWEEK", "1:08:00", "@a"}, ScheduleWeek},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "MIN", "10", "@a"}, ScheduleIntervalMin},
		{"ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "SEC", "30", "@a"}, ScheduleIntervalSec},
	}

	for _, c := range cases {
		ar := parseAutoRunLine(c.command, c.params)
		if ar == nil {
			t.Fatalf("expected parse for %v", c.params)
		}
		if ar.Method != c.method {
			t.Fatalf("method mismatch for %v: got %d want %d", c.params, ar.Method, c.method)
		}
		if ar.Label != "a" {
			t.Fatalf("label mismatch: %q", ar.Label)
		}
	}
}

func TestParseAutoRunLineRejectsUnknown(t *testing.T) {
	if parseAutoRunLine("SAY", []string{"hello"}) != nil {
		t.Fatal("non autorun line should be ignored")
	}
	if parseAutoRunLine("ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "RUNONMIN", "5"}) != nil {
		t.Fatal("missing label should be rejected")
	}
	if parseAutoRunLine("ROBOT_AUTORUN", []string{"RUNNPC_LABEL", "UNKNOWN", "5", "@a"}) != nil {
		t.Fatal("unknown method should be rejected")
	}
}

func TestLoadRobot(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	r, err := LoadRobot(dir, "worker")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if r.Name != "worker" || r.Player == nil {
		t.Fatalf("unexpected robot: %+v", r)
	}
	if len(r.AutoRuns) != 2 {
		t.Fatalf("expected 2 autoruns, got %d", len(r.AutoRuns))
	}
	if r.Script == nil || len(r.Script.Lines) == 0 {
		t.Fatal("script should be parsed")
	}
}

func TestRobotRunMinutelySchedule(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	r, err := LoadRobot(dir, "worker")
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	at := time.Date(2026, 12, 29, 10, 5, 0, 0, time.Local)
	r.Run(at)

	if len(r.Player.BagItems) != 1 {
		t.Fatalf("expected 1 item from @work, got %d", len(r.Player.BagItems))
	}

	// 同一分钟内不应重复执行
	r.Run(at.Add(30 * time.Second))
	if len(r.Player.BagItems) != 1 {
		t.Fatalf("should not run twice in the same minute, got %d items", len(r.Player.BagItems))
	}

	// 下一分钟同一秒不会命中 RUNONMIN 5
	r.Run(at.Add(time.Minute))
	if len(r.Player.BagItems) != 1 {
		t.Fatalf("unexpected rerun, got %d items", len(r.Player.BagItems))
	}
}

func TestRobotIntervalSchedule(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	r, err := LoadRobot(dir, "worker")
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	base := time.Date(2026, 12, 29, 10, 0, 3, 0, time.Local)
	r.Run(base)
	if len(r.Output()) == 0 {
		t.Fatal("sec schedule should execute at matching second")
	}

	// 间隔 3 秒
	if !r.AutoRuns[1].due(base.Add(3 * time.Second)) {
		t.Fatal("interval should expire after 3 seconds")
	}
	if r.AutoRuns[1].due(base.Add(1 * time.Second)) {
		t.Fatal("interval should not expire after 1 second")
	}
}

func TestManagerLoadAndRun(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	m := NewManager()
	if err := m.LoadDir(dir); err != nil {
		t.Fatalf("load dir: %v", err)
	}
	if m.Count() != 1 {
		t.Fatalf("expected 1 robot, got %d", m.Count())
	}

	r := m.GetRobot("worker")
	if r == nil {
		t.Fatal("robot not registered")
	}

	m.Run(time.Date(2026, 12, 29, 10, 5, 0, 0, time.Local))
	if len(r.Player.BagItems) != 1 {
		t.Fatalf("expected script to run, got %d items", len(r.Player.BagItems))
	}
}

func TestManagerLoadMissingDir(t *testing.T) {
	m := NewManager()
	if err := m.LoadDir(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error for missing dir")
	}
}

func TestManagerReload(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	m := NewManager()
	if err := m.LoadDir(dir); err != nil {
		t.Fatalf("load: %v", err)
	}

	writeRobotScript(t, dir, "worker2")
	if err := m.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}

	if m.Count() != 2 {
		t.Fatalf("expected 2 robots after reload, got %d", m.Count())
	}
}

func TestRobotWithoutScript(t *testing.T) {
	r := &Robot{Name: "empty"}
	r.Run(time.Now())

	if len(r.Output()) != 0 {
		t.Fatal("robot without script should do nothing")
	}
}

func TestRobotGivesKnownItem(t *testing.T) {
	dir := t.TempDir()
	writeRobotScript(t, dir, "worker")

	r, err := LoadRobot(dir, "worker")
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	r.Run(time.Date(2026, 12, 29, 10, 5, 0, 0, time.Local))

	if len(r.Player.BagItems) != 1 {
		t.Fatal("robot should own the given item")
	}
	attr := item.GetItemByIndex(int(r.Player.BagItems[0].Index))
	if attr == nil || attr.Name != "金创药(小)" {
		t.Fatalf("unexpected item: %+v", attr)
	}
}
