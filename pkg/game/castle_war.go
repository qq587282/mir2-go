package game

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/game/guild"
)

// CastleBroadcast 用于向全服广播攻城相关消息（由 cmd/m2server 注入）。
var CastleBroadcast func(text string)

const (
	defaultWarHour     = 20
	defaultWarDuration = 3 * time.Hour
	defaultGetCastle   = 10 * time.Minute
	defaultShowEndMsg  = 10 * time.Minute
	defaultWarRange    = 100
	castleConfigFile   = "envir/CastleConfig.txt"
	castleSaveFileName = "Castle.json"
)

// CastleConfig 保存单个城堡的配置，字段对应 Castle.pas 中的地图与时间设置。
type CastleConfig struct {
	CastleID      int32
	Name          string
	MapName       string
	PalaceMap     string
	PalaceX       int
	PalaceY       int
	SecretMap     string
	MainDoorMap   string
	MainDoorX     int
	MainDoorY     int
	LeftWallMap   string
	LeftWallX     int
	LeftWallY     int
	RightWallMap  string
	RightWallX    int
	RightWallY    int
	HomeMap       string
	HomeX         int
	HomeY         int
	WarHour       int
	WarDuration   time.Duration
	GetCastleTime time.Duration
	ShowEndMsg    time.Duration
	WarRangeX     int
	WarRangeY     int
	OwnerGuild    string
}

func (cm *TCastleManager) LoadCastleConfigFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("castle config: open: %w", err)
	}
	defer f.Close()

	sections := map[string]map[string]string{}
	current := ""

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.TrimSpace(line[1 : len(line)-1])
			sections[current] = map[string]string{}
			continue
		}
		if current == "" {
			continue
		}
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.ToUpper(strings.TrimSpace(line[:idx]))
			sections[current][key] = strings.TrimSpace(line[idx+1:])
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("castle config: scan: %w", err)
	}

	for name, values := range sections {
		cfg := castleConfigFromValues(name, values)
		castle := &TCastle{
			CastleID:       cfg.CastleID,
			CastleName:     cfg.Name,
			MapName:        cfg.MapName,
			Palace:         &MapPoint{MapName: cfg.PalaceMap, X: cfg.PalaceX, Y: cfg.PalaceY},
			MainDoor:       &MapPoint{MapName: cfg.MainDoorMap, X: cfg.MainDoorX, Y: cfg.MainDoorY},
			LeftWall:       &MapPoint{MapName: cfg.LeftWallMap, X: cfg.LeftWallX, Y: cfg.LeftWallY},
			RightWall:      &MapPoint{MapName: cfg.RightWallMap, X: cfg.RightWallX, Y: cfg.RightWallY},
			HomeMap:        cfg.HomeMap,
			HomeX:          cfg.HomeX,
			HomeY:          cfg.HomeY,
			State:          CASTLE_STATE_OPEN,
			TodayDate:      time.Now(),
			WarHour:        cfg.WarHour,
			WarDuration:    cfg.WarDuration,
			GetCastleTime:  cfg.GetCastleTime,
			ShowEndMsg:     cfg.ShowEndMsg,
			WarRangeX:      cfg.WarRangeX,
			WarRangeY:      cfg.WarRangeY,
			PendingAttacks: map[int32]PendingAttack{},
			AttackGuilds:   map[int32]*guild.TGuild{},
			RegUsers:       map[int32]bool{},
		}
		if cfg.OwnerGuild != "" {
			castle.GuildName = cfg.OwnerGuild
		}
		cm.AddCastle(castle)
	}

	return nil
}

func castleConfigFromValues(name string, values map[string]string) CastleConfig {
	cfg := CastleConfig{
		Name:          name,
		MapName:       "0",
		WarHour:       defaultWarHour,
		WarDuration:   defaultWarDuration,
		GetCastleTime: defaultGetCastle,
		ShowEndMsg:    defaultShowEndMsg,
		WarRangeX:     defaultWarRange,
		WarRangeY:     defaultWarRange,
	}

	get := func(key string) string { return values[strings.ToUpper(key)] }
	getInt := func(key string, def int) int {
		return int(int32Default(get(key), int32(def)))
	}

	cfg.CastleID = int32(getInt("id", 0))
	if v := get("name"); v != "" {
		cfg.Name = v
	}
	if v := get("map"); v != "" {
		cfg.MapName = v
	}
	if v := get("palacemap"); v != "" {
		cfg.PalaceMap = v
	}
	cfg.PalaceX = getInt("palacex", 617)
	cfg.PalaceY = getInt("palacey", 274)
	if v := get("secretmap"); v != "" {
		cfg.SecretMap = v
	}
	cfg.MainDoorMap = get("maindoormap")
	cfg.MainDoorX = getInt("maindoorx", 0)
	cfg.MainDoorY = getInt("maindoory", 0)
	cfg.LeftWallMap = get("leftwallmap")
	cfg.LeftWallX = getInt("leftwallx", 0)
	cfg.LeftWallY = getInt("leftwally", 0)
	cfg.RightWallMap = get("rightwallmap")
	cfg.RightWallX = getInt("rightwallx", 0)
	cfg.RightWallY = getInt("rightwally", 0)
	cfg.HomeMap = get("homemap")
	cfg.HomeX = getInt("homex", 0)
	cfg.HomeY = getInt("homey", 0)
	cfg.WarHour = getInt("warhour", defaultWarHour)
	cfg.WarDuration = time.Duration(getInt("wartime", int(defaultWarDuration/time.Second))) * time.Second
	cfg.GetCastleTime = time.Duration(getInt("getcastletime", int(defaultGetCastle/time.Second))) * time.Second
	cfg.ShowEndMsg = time.Duration(getInt("showendmsg", int(defaultShowEndMsg/time.Second))) * time.Second
	cfg.WarRangeX = getInt("warrangex", defaultWarRange)
	cfg.WarRangeY = getInt("warrangey", defaultWarRange)
	cfg.OwnerGuild = get("ownerguild")

	return cfg
}

func int32Default(s string, def int32) int32 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return def
	}
	return int32(n)
}

// RegisterAttack 登记攻城申请（对应 AddAttackerInfo）。
func (c *TCastle) RegisterAttack(g *guild.TGuild, now time.Time) bool {
	if g == nil {
		return false
	}

	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	if c.State == CASTLE_STATE_WAR {
		return false
	}
	if c.Guild != nil && c.Guild.ID == g.ID {
		return false
	}
	if c.PendingAttacks == nil {
		c.PendingAttacks = map[int32]PendingAttack{}
	}
	if _, ok := c.PendingAttacks[g.ID]; ok {
		return false
	}

	c.PendingAttacks[g.ID] = PendingAttack{Guild: g, Date: now}
	return true
}

func (c *TCastle) PendingAttackCount() int {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	return len(c.PendingAttacks)
}

func (c *TCastle) AttackGuildCount() int {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	return len(c.AttackGuilds)
}

func (c *TCastle) IsAttacker(guildID int32) bool {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	_, ok := c.AttackGuilds[guildID]
	return ok
}

// InWarArea 判断坐标是否位于攻城战区。
func (c *TCastle) InWarArea(mapName string, x, y int) bool {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()

	if mapName == c.MapName && absInt(c.HomeX-x) < c.WarRangeX && absInt(c.HomeY-y) < c.WarRangeY {
		return true
	}
	if c.Palace != nil && mapName == c.Palace.MapName {
		return true
	}
	if c.SecretGate != nil && mapName == c.SecretGate.MapName {
		return true
	}
	return false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (c *TCastle) broadcast(text string) {
	if CastleBroadcast != nil {
		CastleBroadcast(text)
	}
}

// Process 推进攻城状态机：每日重置、开战、临近结束提醒、结束。
func (c *TCastle) Process(now time.Time) {
	c.Mutex.Lock()

	if now.Day() != c.TodayDate.Day() || now.Month() != c.TodayDate.Month() || now.Year() != c.TodayDate.Year() {
		c.TodayDate = now
		c.IncomeToday = 0
	}

	if c.State == CASTLE_STATE_WAR {
		over := !now.Before(c.WarEndTime)
		warn := !c.ShowOverMsg && c.WarEndTime.Sub(now) <= c.ShowEndMsg
		if warn {
			c.ShowOverMsg = true
		}
		c.Mutex.Unlock()

		if warn {
			c.broadcast(fmt.Sprintf("[%s 攻城战将在 %d 分钟后结束]", c.CastleName, int(c.ShowEndMsg/time.Minute)))
		}
		if over {
			c.StopWar(now)
		}
		return
	}

	start := now.Hour() == c.WarHour && len(c.PendingAttacks) > 0
	if !start {
		c.Mutex.Unlock()
		return
	}

	attackers := make([]*guild.TGuild, 0, len(c.PendingAttacks))
	for _, pending := range c.PendingAttacks {
		if pending.Guild != nil {
			attackers = append(attackers, pending.Guild)
		}
	}

	c.State = CASTLE_STATE_WAR
	c.WarStartTime = now
	c.WarEndTime = now.Add(c.WarDuration)
	c.ShowOverMsg = false
	c.AttackGuilds = make(map[int32]*guild.TGuild, len(attackers))
	for _, g := range attackers {
		c.AttackGuilds[g.ID] = g
	}
	c.PendingAttacks = map[int32]PendingAttack{}
	c.Mutex.Unlock()

	if defense := EnsureCastleDefense(c); defense != nil {
		defense.SetWarMode(true)
	}

	c.broadcast(fmt.Sprintf("[%s 攻城战已经开始]", c.CastleName))
}

// CanGetCastle 判断公会是否满足占宫条件：开战满 GetCastleTime 且王宫内没有其他公会成员。
func (c *TCastle) CanGetCastle(now time.Time, guildID int32, palaceGuildIDs []int32) bool {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()

	if c.State != CASTLE_STATE_WAR {
		return false
	}
	if now.Sub(c.WarStartTime) < c.GetCastleTime {
		return false
	}

	for _, id := range palaceGuildIDs {
		if id != guildID {
			return false
		}
	}
	return true
}

// CaptureCastle 完成占宫，转移城堡归属并结束攻城战。
func (c *TCastle) CaptureCastle(g *guild.TGuild, now time.Time) bool {
	if g == nil {
		return false
	}

	c.Mutex.Lock()
	c.Guild = g
	c.GuildName = g.Name
	c.OwnerChangedTick = now
	c.State = CASTLE_STATE_OPEN
	c.AttackGuilds = map[int32]*guild.TGuild{}
	c.WarDate = now
	c.Mutex.Unlock()

	if defense := EnsureCastleDefense(c); defense != nil {
		defense.SetWarMode(false)
	}

	c.broadcast(fmt.Sprintf("[%s 已被 %s 占领]", c.CastleName, g.Name))
	return true
}

// StopWar 结束攻城战。
func (c *TCastle) StopWar(now time.Time) {
	c.Mutex.Lock()
	c.State = CASTLE_STATE_WAR_END
	c.WarEndTime = now
	c.StateChangedTick = now
	c.AttackGuilds = map[int32]*guild.TGuild{}
	c.Mutex.Unlock()

	if defense := EnsureCastleDefense(c); defense != nil {
		defense.SetWarMode(false)
	}

	c.broadcast(fmt.Sprintf("[%s 攻城战已经结束]", c.CastleName))
}

// IsMasterGuild 判断公会是否为城堡拥有者。
func (c *TCastle) IsMasterGuild(g *guild.TGuild) bool {
	if g == nil {
		return false
	}
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	return c.Guild != nil && c.Guild.ID == g.ID
}

// IsDefenseGuild 判断公会是否为守城方（拥有者）。
func (c *TCastle) IsDefenseGuild(g *guild.TGuild) bool {
	return c.IsMasterGuild(g)
}

// IsAttackGuildOf 判断公会是否为当前攻城方。
func (c *TCastle) IsAttackGuildOf(g *guild.TGuild) bool {
	if g == nil {
		return false
	}
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	_, ok := c.AttackGuilds[g.ID]
	return ok
}

type castlePersist struct {
	OwnerGuild   string      `json:"owner_guild"`
	WarDate      time.Time   `json:"war_date"`
	WarStartTime time.Time   `json:"war_start_time"`
	WarEndTime   time.Time   `json:"war_end_time"`
	Tax          int32       `json:"tax"`
	IncomeToday  int32       `json:"income_today"`
	TodayDate    time.Time   `json:"today_date"`
	State        CastleState `json:"state"`
}

func (c *TCastle) savePath(dir string) string {
	if dir == "" {
		dir = "envir"
	}
	return filepath.Join(dir, fmt.Sprintf("Castle_%d.json", c.CastleID))
}

// SaveTo 持久化城堡归属、税收与攻城时间。
func (c *TCastle) SaveTo(dir string) error {
	c.Mutex.RLock()
	data := castlePersist{
		OwnerGuild:   c.GuildName,
		WarDate:      c.WarDate,
		WarStartTime: c.WarStartTime,
		WarEndTime:   c.WarEndTime,
		Tax:          c.Tax,
		IncomeToday:  c.IncomeToday,
		TodayDate:    c.TodayDate,
		State:        c.State,
	}
	path := c.savePath(dir)
	c.Mutex.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("castle: mkdir: %w", err)
	}

	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("castle: marshal: %w", err)
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("castle: write: %w", err)
	}
	return nil
}

// LoadFrom 读取城堡归属、税收与攻城时间。
func (c *TCastle) LoadFrom(dir string) error {
	path := c.savePath(dir)
	buf, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("castle: read: %w", err)
	}

	var data castlePersist
	if err := json.Unmarshal(buf, &data); err != nil {
		return fmt.Errorf("castle: unmarshal: %w", err)
	}

	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	if data.OwnerGuild != "" {
		c.GuildName = data.OwnerGuild
	}
	c.WarDate = data.WarDate
	c.WarStartTime = data.WarStartTime
	c.WarEndTime = data.WarEndTime
	c.Tax = data.Tax
	c.IncomeToday = data.IncomeToday
	c.TodayDate = data.TodayDate
	if data.State == CASTLE_STATE_WAR {
		c.State = CASTLE_STATE_OPEN
	}
	return nil
}

// SaveAll 保存全部城堡数据。
func (cm *TCastleManager) SaveAll(dir string) error {
	for _, c := range cm.GetAllCastles() {
		if err := c.SaveTo(dir); err != nil {
			return err
		}
	}
	return nil
}

// LoadAll 读取全部城堡数据。
func (cm *TCastleManager) LoadAll(dir string) error {
	for _, c := range cm.GetAllCastles() {
		if err := c.LoadFrom(dir); err != nil {
			return err
		}
	}
	return nil
}

// ProcessAll 推进全部城堡状态机。
func (cm *TCastleManager) ProcessAll(now time.Time) {
	for _, c := range cm.GetAllCastles() {
		c.Process(now)
	}
}
