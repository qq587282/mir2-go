package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/mir2go/mir2/pkg/game/guild"
)

const (
	defaultDoorHP   = 20000
	defaultWallHP   = 200000
	castleGuardMax  = 4
	castleArcherMax = 12
)

// DefenseUnit 表示城门、城墙、守卫或弓箭手等城堡防御对象。
type DefenseUnit struct {
	Name      string `json:"name"`
	MapName   string `json:"map_name"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	HP        int32  `json:"hp"`
	MaxHP     int32  `json:"max_hp"`
	StoneMode bool   `json:"stone_mode"`
	Destroyed bool   `json:"destroyed"`
}

func newDefenseUnit(name, mapName string, x, y int, hp int32) *DefenseUnit {
	if hp <= 0 {
		hp = 1
	}
	return &DefenseUnit{Name: name, MapName: mapName, X: x, Y: y, HP: hp, MaxHP: hp}
}

// TakeDamage 扣除耐久，返回是否被摧毁。StoneMode（非攻城期）免疫伤害。
func (u *DefenseUnit) TakeDamage(amount int32) bool {
	if u == nil || u.Destroyed || u.StoneMode || amount <= 0 {
		return false
	}

	u.HP -= amount
	if u.HP > 0 {
		return false
	}

	u.HP = 0
	u.Destroyed = true
	return true
}

func (u *DefenseUnit) Repair() {
	if u == nil {
		return
	}
	u.HP = u.MaxHP
	u.Destroyed = false
}

// CastleDefense 管理单个城堡的城门、城墙、守卫与弓箭手。
type CastleDefense struct {
	Castle  *TCastle
	Door    *DefenseUnit
	Walls   []*DefenseUnit
	Guards  []*DefenseUnit
	Archers []*DefenseUnit

	DoorOpen bool

	defenderIDs []int32

	OnDoorChanged func(castle *TCastle, open bool)
	OnUnitChanged func(castle *TCastle, unit *DefenseUnit)

	Mutex sync.RWMutex
}

var (
	castleDefenseMutex sync.RWMutex
	castleDefenses     = map[int32]*CastleDefense{}
)

// EnsureCastleDefense 返回城堡的防御对象集合，不存在时根据城堡配置创建。
func EnsureCastleDefense(castle *TCastle) *CastleDefense {
	if castle == nil {
		return nil
	}

	castleDefenseMutex.RLock()
	defense := castleDefenses[castle.CastleID]
	castleDefenseMutex.RUnlock()
	if defense != nil {
		return defense
	}

	castleDefenseMutex.Lock()
	defer castleDefenseMutex.Unlock()

	if defense = castleDefenses[castle.CastleID]; defense != nil {
		return defense
	}

	defense = NewCastleDefense(castle)
	castleDefenses[castle.CastleID] = defense
	return defense
}

func GetCastleDefense(castleID int32) *CastleDefense {
	castleDefenseMutex.RLock()
	defer castleDefenseMutex.RUnlock()
	return castleDefenses[castleID]
}

func NewCastleDefense(castle *TCastle) *CastleDefense {
	defense := &CastleDefense{Castle: castle}

	if castle.MainDoor != nil {
		defense.Door = newDefenseUnit("城门", castle.MainDoor.MapName, castle.MainDoor.X, castle.MainDoor.Y, defaultDoorHP)
	}

	if castle.BkWall != nil {
		defense.Walls = append(defense.Walls, newDefenseUnit("后城墙", castle.BkWall.MapName, castle.BkWall.X, castle.BkWall.Y, defaultWallHP))
	}
	if castle.LeftWall != nil {
		defense.Walls = append(defense.Walls, newDefenseUnit("左城墙", castle.LeftWall.MapName, castle.LeftWall.X, castle.LeftWall.Y, defaultWallHP))
	}
	if castle.RightWall != nil {
		defense.Walls = append(defense.Walls, newDefenseUnit("右城墙", castle.RightWall.MapName, castle.RightWall.X, castle.RightWall.Y, defaultWallHP))
	}
	for _, wall := range defense.Walls {
		wall.StoneMode = true
	}

	if castle.Palace != nil {
		for i := 0; i < castleGuardMax; i++ {
			defense.Guards = append(defense.Guards, newDefenseUnit(
				fmt.Sprintf("城堡守卫%d", i+1), castle.Palace.MapName, castle.Palace.X+i, castle.Palace.Y+2, 1000))
		}
		for i := 0; i < castleArcherMax; i++ {
			defense.Archers = append(defense.Archers, newDefenseUnit(
				fmt.Sprintf("城堡弓箭手%d", i+1), castle.Palace.MapName, castle.Palace.X-6+i, castle.Palace.Y-6, 600))
		}
	}

	return defense
}

// NearDoor 判断玩家是否靠近城门。
func (d *CastleDefense) NearDoor(mapName string, x, y, distance int) bool {
	if d == nil || d.Door == nil {
		return false
	}
	if d.Door.MapName != mapName {
		return false
	}
	return absInt(d.Door.X-x) <= distance && absInt(d.Door.Y-y) <= distance
}

// CanOpenDoor 判断玩家是否可以开门：攻城期内或城堡拥有者成员。
func (d *CastleDefense) CanOpenDoor(playerGuildID int32) bool {
	if d == nil || d.Castle == nil {
		return false
	}
	if d.Castle.State == CASTLE_STATE_WAR {
		return true
	}
	if d.DoorOpen {
		return true
	}
	return d.Castle.IsOwnedGuild(playerGuildID)
}

// OpenDoor 打开城门并通知客户端。
func (d *CastleDefense) OpenDoor() bool {
	if d == nil {
		return false
	}

	d.Mutex.Lock()
	if d.DoorOpen {
		d.Mutex.Unlock()
		return false
	}
	d.DoorOpen = true
	d.Mutex.Unlock()

	if d.OnDoorChanged != nil {
		d.OnDoorChanged(d.Castle, true)
	}
	return true
}

// CloseDoor 关闭城门并通知客户端。
func (d *CastleDefense) CloseDoor() bool {
	if d == nil {
		return false
	}

	d.Mutex.Lock()
	if !d.DoorOpen {
		d.Mutex.Unlock()
		return false
	}
	d.DoorOpen = false
	d.Mutex.Unlock()

	if d.OnDoorChanged != nil {
		d.OnDoorChanged(d.Castle, false)
	}
	return true
}

// DamageDoor 对城门造成伤害，返回城门是否被打破。
func (d *CastleDefense) DamageDoor(amount int32) bool {
	if d == nil || d.Door == nil {
		return false
	}

	d.Mutex.Lock()
	destroyed := d.Door.TakeDamage(amount)
	if destroyed {
		d.DoorOpen = true
	}
	d.Mutex.Unlock()

	if d.OnUnitChanged != nil {
		d.OnUnitChanged(d.Castle, d.Door)
	}
	if destroyed && d.OnDoorChanged != nil {
		d.OnDoorChanged(d.Castle, true)
	}
	return destroyed
}

// DamageWall 对指定城墙造成伤害（非攻城期城墙处于石像状态，免疫伤害）。
func (d *CastleDefense) DamageWall(index int, amount int32) bool {
	if d == nil || index < 0 || index >= len(d.Walls) {
		return false
	}

	d.Mutex.Lock()
	destroyed := d.Walls[index].TakeDamage(amount)
	d.Mutex.Unlock()

	if d.OnUnitChanged != nil {
		d.OnUnitChanged(d.Castle, d.Walls[index])
	}
	return destroyed
}

// SetWarMode 切换攻城状态：攻城期城墙可受伤，和平期城墙免疫。
func (d *CastleDefense) SetWarMode(war bool) {
	if d == nil {
		return
	}

	d.Mutex.Lock()
	for _, wall := range d.Walls {
		if wall == nil {
			continue
		}
		wall.StoneMode = !war
	}
	if war {
		d.DoorOpen = false
	}
	d.Mutex.Unlock()

	if war {
		d.SpawnCastleDefenders()
	}

	if d.OnDoorChanged != nil {
		d.OnDoorChanged(d.Castle, d.DoorOpen)
	}
}

func (d *CastleDefense) WallCount() int {
	if d == nil {
		return 0
	}
	return len(d.Walls)
}

func (d *CastleDefense) GuardCount() int {
	if d == nil {
		return 0
	}
	return len(d.Guards)
}

func (d *CastleDefense) ArcherCount() int {
	if d == nil {
		return 0
	}
	return len(d.Archers)
}

// IsDefenseGuild 判断公会是否拥有该城堡。
func (d *CastleDefense) IsDefenseGuild(g *guild.TGuild) bool {
	if d == nil || d.Castle == nil {
		return false
	}
	return d.Castle.IsDefenseGuild(g)
}

type defensePersist struct {
	DoorHP   int32         `json:"door_hp"`
	DoorOpen bool          `json:"door_open"`
	Walls    []DefenseUnit `json:"walls"`
}

func (d *CastleDefense) savePath(dir string) string {
	if dir == "" {
		dir = "envir"
	}
	id := int32(0)
	if d.Castle != nil {
		id = d.Castle.CastleID
	}
	return filepath.Join(dir, fmt.Sprintf("CastleDefense_%d.json", id))
}

// SaveTo 持久化城门与城墙耐久。
func (d *CastleDefense) SaveTo(dir string) error {
	if d == nil {
		return nil
	}

	d.Mutex.RLock()
	data := defensePersist{DoorOpen: d.DoorOpen}
	if d.Door != nil {
		data.DoorHP = d.Door.HP
	}
	for _, wall := range d.Walls {
		if wall != nil {
			data.Walls = append(data.Walls, *wall)
		}
	}
	path := d.savePath(dir)
	d.Mutex.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("castle defense: mkdir: %w", err)
	}

	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("castle defense: marshal: %w", err)
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("castle defense: write: %w", err)
	}
	return nil
}

// LoadFrom 读取城门与城墙耐久。
func (d *CastleDefense) LoadFrom(dir string) error {
	if d == nil {
		return nil
	}

	buf, err := os.ReadFile(d.savePath(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("castle defense: read: %w", err)
	}

	var data defensePersist
	if err := json.Unmarshal(buf, &data); err != nil {
		return fmt.Errorf("castle defense: unmarshal: %w", err)
	}

	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	if d.Door != nil && data.DoorHP > 0 {
		d.Door.HP = data.DoorHP
		d.Door.Destroyed = data.DoorHP <= 0
	}
	d.DoorOpen = data.DoorOpen
	for i := range d.Walls {
		if i >= len(data.Walls) {
			break
		}
		if data.Walls[i].HP > 0 {
			d.Walls[i].HP = data.Walls[i].HP
			d.Walls[i].Destroyed = data.Walls[i].HP <= 0
		}
	}
	return nil
}

// SaveCastleDefenses 保存全部城堡防御数据。
func SaveCastleDefenses(dir string) error {
	castleDefenseMutex.RLock()
	list := make([]*CastleDefense, 0, len(castleDefenses))
	for _, d := range castleDefenses {
		list = append(list, d)
	}
	castleDefenseMutex.RUnlock()

	for _, d := range list {
		if err := d.SaveTo(dir); err != nil {
			return err
		}
	}
	return nil
}

// LoadCastleDefenses 读取全部城堡防御数据。
func LoadCastleDefenses(dir string) error {
	castleDefenseMutex.RLock()
	list := make([]*CastleDefense, 0, len(castleDefenses))
	for _, d := range castleDefenses {
		list = append(list, d)
	}
	castleDefenseMutex.RUnlock()

	for _, d := range list {
		if err := d.LoadFrom(dir); err != nil {
			return err
		}
	}
	return nil
}
