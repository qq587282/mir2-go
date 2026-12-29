package robot

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	npcscript "github.com/mir2go/mir2/pkg/script"
)

// ScheduleType 对应 ObjRobot.pas 的自动运行方式。
type ScheduleType int

const (
	ScheduleNone ScheduleType = iota
	ScheduleIntervalDay
	ScheduleIntervalHour
	ScheduleIntervalMin
	ScheduleIntervalSec
	ScheduleWeek
	ScheduleDay
	ScheduleHour
	ScheduleMin
	ScheduleSec
)

// AutoRun 描述一条定时任务：按时间或间隔跳转到脚本标签。
type AutoRun struct {
	Method   ScheduleType
	Interval time.Duration
	Week     int
	Hour     int
	Min      int
	Sec      int
	Label    string

	lastRun  time.Time
	lastSlot string
}

// Robot 对应 TRobotObject：拥有独立角色数据并可按时间表执行脚本。
type Robot struct {
	Name       string
	ScriptFile string
	Player     *actor.Player
	Script     *npcscript.Script
	AutoRuns   []*AutoRun

	engine *npcscript.ScriptEngine
	ctx    *npcscript.Context

	Mutex sync.Mutex
}

// Manager 管理全部机器人。
type Manager struct {
	Robots map[string]*Robot
	Dir    string

	Mutex sync.RWMutex
}

var DefaultManager = NewManager()

func NewManager() *Manager {
	return &Manager{Robots: make(map[string]*Robot)}
}

func (m *Manager) AddRobot(r *Robot) {
	if r == nil {
		return
	}
	m.Mutex.Lock()
	defer m.Mutex.Unlock()
	m.Robots[r.Name] = r
}

func (m *Manager) GetRobot(name string) *Robot {
	m.Mutex.RLock()
	defer m.Mutex.RUnlock()
	return m.Robots[name]
}

func (m *Manager) Count() int {
	m.Mutex.RLock()
	defer m.Mutex.RUnlock()
	return len(m.Robots)
}

// LoadDir 读取目录下全部机器人脚本（envir/Robot_def/*.txt）。
func (m *Manager) LoadDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("robot: read dir: %w", err)
	}

	m.Mutex.Lock()
	m.Dir = dir
	m.Robots = make(map[string]*Robot)
	m.Mutex.Unlock()

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".txt") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		r, err := LoadRobot(dir, name)
		if err != nil {
			continue
		}
		m.AddRobot(r)
	}

	return nil
}

// Run 推进全部机器人的定时任务。
func (m *Manager) Run(now time.Time) {
	m.Mutex.RLock()
	list := make([]*Robot, 0, len(m.Robots))
	for _, r := range m.Robots {
		list = append(list, r)
	}
	m.Mutex.RUnlock()

	for _, r := range list {
		r.Run(now)
	}
}

// Reload 重新加载全部机器人脚本。
func (m *Manager) Reload() error {
	m.Mutex.RLock()
	dir := m.Dir
	m.Mutex.RUnlock()

	if dir == "" {
		return nil
	}
	return m.LoadDir(dir)
}

// LoadRobot 读取单个机器人脚本与其定时任务。
func LoadRobot(dir, name string) (*Robot, error) {
	path := filepath.Join(dir, name+".txt")
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("robot: read %s: %w", path, err)
	}

	engine := npcscript.NewScriptEngine()
	script, err := engine.ParseScript(path, string(content))
	if err != nil {
		return nil, fmt.Errorf("robot: parse %s: %w", path, err)
	}

	player := actor.NewPlayer(0, name)
	player.Alive = true

	r := &Robot{
		Name:       name,
		ScriptFile: path,
		Player:     player,
		Script:     script,
		engine:     engine,
	}
	r.ctx = npcscript.NewContext(player)
	r.ctx.NPCName = name

	for _, line := range script.Lines {
		ar := parseAutoRunLine(line.Command, line.Params)
		if ar != nil {
			r.AutoRuns = append(r.AutoRuns, ar)
		}
	}

	return r, nil
}

// parseAutoRunLine 解析 ROBOT_AUTORUN <RUNNPC_LABEL> <METHOD> <PARAM> <LABEL>。
func parseAutoRunLine(command string, params []string) *AutoRun {
	if !strings.EqualFold(command, "ROBOT_AUTORUN") && !strings.EqualFold(command, "AUTORUN") {
		return nil
	}

	args := params
	if len(args) > 0 && (strings.EqualFold(args[0], "RUNNPC_LABEL") || strings.EqualFold(args[0], "RUNNPCLABLEJMP")) {
		args = args[1:]
	}
	if len(args) < 2 {
		return nil
	}

	method := strings.ToUpper(args[0])
	param := args[1]
	label := ""
	if len(args) > 2 {
		label = strings.TrimPrefix(args[2], "@")
	}
	if label == "" {
		return nil
	}

	ar := &AutoRun{Label: label}

	switch method {
	case "RUNONWEEK":
		week, hour, min := parseThree(param)
		ar.Method = ScheduleWeek
		ar.Week, ar.Hour, ar.Min = week, hour, min
	case "RUNONDAY":
		hour, min := parseTwo(param)
		ar.Method = ScheduleDay
		ar.Hour, ar.Min = hour, min
	case "RUNONHOUR":
		min := parseIntDefault(param, -1)
		ar.Method = ScheduleHour
		ar.Min = min
	case "RUNONMIN":
		ar.Method = ScheduleMin
		ar.Min = parseIntDefault(param, 0)
	case "RUNONSEC":
		ar.Method = ScheduleSec
		ar.Sec = parseIntDefault(param, 0)
	case "DAY":
		ar.Method = ScheduleIntervalDay
		ar.Interval = time.Duration(parseIntDefault(param, 1)) * 24 * time.Hour
	case "HOUR":
		ar.Method = ScheduleIntervalHour
		ar.Interval = time.Duration(parseIntDefault(param, 1)) * time.Hour
	case "MIN":
		ar.Method = ScheduleIntervalMin
		ar.Interval = time.Duration(parseIntDefault(param, 1)) * time.Minute
	case "SEC":
		ar.Method = ScheduleIntervalSec
		ar.Interval = time.Duration(parseIntDefault(param, 1)) * time.Second
	default:
		return nil
	}

	return ar
}

func parseTwo(s string) (int, int) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 {
		return -1, -1
	}
	return parseIntDefault(parts[0], -1), parseIntDefault(parts[1], -1)
}

func parseThree(s string) (int, int, int) {
	parts := strings.Split(s, ":")
	if len(parts) < 3 {
		return -1, -1, -1
	}
	return parseIntDefault(parts[0], -1), parseIntDefault(parts[1], -1), parseIntDefault(parts[2], -1)
}

func parseIntDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

// Run 检查并执行到期的定时任务。
func (r *Robot) Run(now time.Time) {
	if r == nil || r.Script == nil {
		return
	}

	r.Mutex.Lock()
	pending := make([]string, 0, len(r.AutoRuns))
	for _, ar := range r.AutoRuns {
		if ar == nil || !ar.due(now) {
			continue
		}
		pending = append(pending, ar.Label)
	}
	r.Mutex.Unlock()

	for _, label := range pending {
		r.ctx.Closed = false
		r.ctx.SayText = nil
		r.ctx.Buttons = nil

		if err := r.engine.RunScriptAt(r.Script, r.ctx, label); err != nil {
			continue
		}
	}
}

// due 判断任务是否在指定时间到期，并记录执行时间避免同一分钟重复执行。
func (a *AutoRun) due(now time.Time) bool {
	switch a.Method {
	case ScheduleIntervalDay, ScheduleIntervalHour, ScheduleIntervalMin, ScheduleIntervalSec:
		if a.Interval <= 0 {
			return false
		}
		if !a.lastRun.IsZero() && now.Sub(a.lastRun) < a.Interval {
			return false
		}
		a.lastRun = now
		return true

	case ScheduleWeek:
		if now.Weekday() == time.Sunday {
			if a.Week != 7 {
				return false
			}
		} else if int(now.Weekday()) != a.Week {
			return false
		}
		return a.matchClock(now, a.Hour, a.Min, -1)

	case ScheduleDay:
		return a.matchClock(now, a.Hour, a.Min, -1)

	case ScheduleHour:
		return a.matchClock(now, -1, a.Min, -1)

	case ScheduleMin:
		return a.matchClock(now, -1, a.Min, -1)

	case ScheduleSec:
		return a.matchClock(now, -1, -1, a.Sec)
	}

	return false
}

func (a *AutoRun) matchClock(now time.Time, hour, min, sec int) bool {
	if hour >= 0 && now.Hour() != hour {
		return false
	}
	if min >= 0 && now.Minute() != min {
		return false
	}
	if sec >= 0 && now.Second() != sec {
		return false
	}

	slot := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second())
	if hour >= 0 && min < 0 && sec < 0 {
		slot = fmt.Sprintf("%04d-%02d-%02dT%02d", now.Year(), now.Month(), now.Day(), now.Hour())
	} else if hour < 0 && min >= 0 && sec < 0 {
		slot = fmt.Sprintf("%04d-%02d-%02dT%02d:%02d", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute())
	} else if hour < 0 && min < 0 {
		slot = fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d", now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second())
	}

	if a.lastSlot == slot {
		return false
	}
	a.lastSlot = slot
	return true
}

// Output 返回最近一次脚本执行产生的对话文本。
func (r *Robot) Output() []string {
	if r == nil || r.ctx == nil {
		return nil
	}
	return append([]string(nil), r.ctx.SayText...)
}
