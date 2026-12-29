package robot

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	npcscript "github.com/mir2go/mir2/pkg/script"
)

// PlayRobot 对应 TPlayRobotObject：绑定到指定角色的定时脚本机器人。
type PlayRobot struct {
	CharName   string
	ScriptFile string
	Script     *npcscript.Script
	AutoRuns   []*AutoRun

	engine *npcscript.ScriptEngine

	Mutex   sync.Mutex
	lastRun map[int32]time.Time
}

// PlayRobotManager 对应 TPlayRobotManage，读取 envir/Robot.txt。
type PlayRobotManager struct {
	Robots map[string]*PlayRobot
	Path   string

	Mutex sync.RWMutex
}

var DefaultPlayRobotManager = NewPlayRobotManager()

func NewPlayRobotManager() *PlayRobotManager {
	return &PlayRobotManager{Robots: make(map[string]*PlayRobot)}
}

func (m *PlayRobotManager) Count() int {
	m.Mutex.RLock()
	defer m.Mutex.RUnlock()
	return len(m.Robots)
}

// LoadFile 读取 Robot.txt（格式：角色名 脚本名 1）。
func (m *PlayRobotManager) LoadFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("play robot: open: %w", err)
	}
	defer f.Close()

	robots := make(map[string]*PlayRobot)

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		fields := strings.FieldsFunc(line, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '/'
		})
		if len(fields) < 3 || fields[2] != "1" {
			continue
		}

		name, scriptName := fields[0], fields[1]
		script, err := loadPlayScript(filepath.Dir(path), scriptName)
		if err != nil {
			continue
		}

		robots[name] = &PlayRobot{
			CharName:   name,
			ScriptFile: scriptName,
			Script:     script,
			AutoRuns:   parseAutoRuns(script),
			engine:     npcscript.NewScriptEngine(),
			lastRun:    make(map[int32]time.Time),
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("play robot: scan: %w", err)
	}

	m.Mutex.Lock()
	m.Path = path
	m.Robots = robots
	m.Mutex.Unlock()
	return nil
}

func loadPlayScript(dir, name string) (*npcscript.Script, error) {
	candidates := []string{
		filepath.Join(dir, name),
		name,
		"envir/Robot_Play/" + name + ".txt",
		"envir/" + name + ".txt",
	}

	var lastErr error
	for _, path := range candidates {
		content, err := os.ReadFile(path)
		if err != nil {
			lastErr = err
			continue
		}
		engine := npcscript.NewScriptEngine()
		return engine.ParseScript(path, string(content))
	}
	return nil, fmt.Errorf("play robot: script not found: %s (%v)", name, lastErr)
}

func parseAutoRuns(script *npcscript.Script) []*AutoRun {
	if script == nil {
		return nil
	}

	result := make([]*AutoRun, 0)
	for _, line := range script.Lines {
		if ar := parseAutoRunLine(line.Command, line.Params); ar != nil {
			result = append(result, ar)
		}
	}
	return result
}

// Reload 重新加载配置文件。
func (m *PlayRobotManager) Reload() error {
	m.Mutex.RLock()
	path := m.Path
	m.Mutex.RUnlock()

	if path == "" {
		return nil
	}
	return m.LoadFile(path)
}

// GetRobot 返回角色对应的个人机器人。
func (m *PlayRobotManager) GetRobot(charName string) *PlayRobot {
	m.Mutex.RLock()
	defer m.Mutex.RUnlock()
	return m.Robots[charName]
}

// RunFor 为指定玩家推进其个人机器人脚本。
func (m *PlayRobotManager) RunFor(player *actor.Player, now time.Time) {
	if player == nil || !player.RobotEnabled {
		return
	}

	m.Mutex.RLock()
	r := m.Robots[player.Name]
	m.Mutex.RUnlock()

	if r == nil {
		return
	}

	r.Run(player, now)
}

// Run 执行到期的脚本标签。
func (r *PlayRobot) Run(player *actor.Player, now time.Time) {
	if r == nil || r.Script == nil || player == nil {
		return
	}

	r.Mutex.Lock()
	pending := make([]string, 0, len(r.AutoRuns))
	for _, ar := range r.AutoRuns {
		if ar == nil {
			continue
		}

		last, ok := r.lastRun[player.ID]
		if !ok {
			last = now
			r.lastRun[player.ID] = last
		}

		if !ar.dueFor(now, last, player.ID) {
			continue
		}
		pending = append(pending, ar.Label)
		r.lastRun[player.ID] = now
	}
	r.Mutex.Unlock()

	for _, label := range pending {
		ctx := npcscript.NewContext(player)
		_ = r.engine.RunScriptAt(r.Script, ctx, label)
	}
}

// dueFor 在 due 的基础上按玩家记录上次执行时间。
func (a *AutoRun) dueFor(now, last time.Time, playerID int32) bool {
	switch a.Method {
	case ScheduleIntervalDay, ScheduleIntervalHour, ScheduleIntervalMin, ScheduleIntervalSec:
		if a.Interval <= 0 {
			return false
		}
		return now.Sub(last) >= a.Interval
	}
	return a.due(now)
}
