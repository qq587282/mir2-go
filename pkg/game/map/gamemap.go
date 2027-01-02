package gamemap

import (
	"encoding/binary"
	"os"
	"strings"
	"sync"
	"time"
)

type TMapHeader struct {
	Width      uint16
	Height     uint16
	Version    byte
	Title      [14]byte
	UpdateDate int64
	Reserved   [25]byte
}

type TMapUnitInfo struct {
	BkImg      uint16
	MidImg     uint16
	FrImg      uint16
	DoorIndex  byte
	DoorOffset byte
	AniFrame   byte
	AniTick    byte
	Area       byte
	Light      byte
}

type TMapCellInfo struct {
	Flag byte
	Info TMapUnitInfo
}

// MapGate 对应 MapInfo.txt 中的地图连接点。
type MapGate struct {
	SourceX, SourceY int
	TargetMap        string
	TargetX, TargetY int
}

type doorState struct {
	Expiry time.Time
	Cells  [][2]int
}

type DoorChange struct {
	Index byte
	Cells [][2]int
}

type MapObject interface {
	GetID() int32
	GetX() int
	GetY() int
	GetName() string
}

type GameMap struct {
	Header    TMapHeader
	MapName   string
	FileName  string
	Width     int
	Height    int
	Cells     [][]TMapCellInfo
	Objects   sync.RWMutex
	Players   map[int32]MapObject
	NPCs      map[int32]MapObject
	Monsters  map[int32]MapObject
	Heroes    map[int32]MapObject
	Events    map[int32]MapObject
	Gates     map[uint32]*MapGate
	openDoors map[byte]doorState
	doorMutex sync.RWMutex

	SAFE           bool
	DARK           bool
	FIGHT          bool
	FIGHT3         bool
	NORECONNECT    bool
	NEEDHOLE       bool
	NORECALL       bool
	NORANDOMMOVE   bool
	NODRUG         bool
	MINE           bool
	NOPOSITIONMOVE bool

	Flag TMapFlag

	Dueling  bool
	DuelTick time.Time
}

func NewGameMap(name, filename string) *GameMap {
	return &GameMap{
		MapName:   name,
		FileName:  filename,
		Players:   make(map[int32]MapObject),
		NPCs:      make(map[int32]MapObject),
		Monsters:  make(map[int32]MapObject),
		Heroes:    make(map[int32]MapObject),
		Events:    make(map[int32]MapObject),
		Gates:     make(map[uint32]*MapGate),
		openDoors: make(map[byte]doorState),
	}
}

func (m *GameMap) LoadFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return m.createDefaultMap()
	}

	if len(data) < 52 {
		return m.createDefaultMap()
	}

	header := TMapHeader{
		Width:      binary.LittleEndian.Uint16(data[0:2]),
		Height:     binary.LittleEndian.Uint16(data[2:4]),
		Version:    data[4],
		UpdateDate: int64(binary.LittleEndian.Uint64(data[19:27])),
	}
	copy(header.Title[:], data[5:19])
	copy(header.Reserved[:], data[27:52])

	m.Header = header
	m.Width = int(header.Width)
	m.Height = int(header.Height)

	if m.Width <= 0 || m.Height <= 0 {
		return m.createDefaultMap()
	}

	need := 52 + m.Width*m.Height*12
	if len(data) < need {
		return m.createDefaultMap()
	}

	m.Cells = make([][]TMapCellInfo, m.Width)
	offset := 52
	for i := 0; i < m.Width; i++ {
		row := make([]TMapCellInfo, m.Height)
		for j := 0; j < m.Height; j++ {
			info := TMapUnitInfo{
				BkImg:      binary.LittleEndian.Uint16(data[offset : offset+2]),
				MidImg:     binary.LittleEndian.Uint16(data[offset+2 : offset+4]),
				FrImg:      binary.LittleEndian.Uint16(data[offset+4 : offset+6]),
				DoorIndex:  data[offset+6],
				DoorOffset: data[offset+7],
				AniFrame:   data[offset+8],
				AniTick:    data[offset+9],
				Area:       data[offset+10],
				Light:      data[offset+11],
			}
			offset += 12

			flag := byte(0)
			if info.BkImg&0x8000 != 0 {
				flag = 1
			}
			if info.FrImg&0x8000 != 0 {
				flag = 2
			}

			row[j] = TMapCellInfo{Flag: flag, Info: info}
		}
		m.Cells[i] = row
	}

	return nil
}

func (m *GameMap) createDefaultMap() error {
	m.Width = 1000
	m.Height = 1000
	m.Header.Width = uint16(m.Width)
	m.Header.Height = uint16(m.Height)

	m.Cells = make([][]TMapCellInfo, m.Width)
	for i := 0; i < m.Width; i++ {
		m.Cells[i] = make([]TMapCellInfo, m.Height)
	}

	return nil
}

func readStruct(file interface{}, v interface{}) error {
	return nil
}

func (m *GameMap) CanWalk(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	cell := &m.Cells[x][y]
	if cell.Info.DoorIndex&0x80 != 0 {
		m.doorMutex.RLock()
		_, open := m.openDoors[cell.Info.DoorIndex&0x7F]
		m.doorMutex.RUnlock()
		if !open {
			return false
		}
	}
	return cell.Flag == 0
}

func (m *GameMap) OpenDoor(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	index := m.Cells[x][y].Info.DoorIndex & 0x7F
	if m.Cells[x][y].Info.DoorIndex&0x80 == 0 {
		return false
	}

	cells := make([][2]int, 0, 8)
	for dx := -10; dx <= 10; dx++ {
		for dy := -10; dy <= 10; dy++ {
			cx, cy := x+dx, y+dy
			if cx < 0 || cx >= m.Width || cy < 0 || cy >= m.Height {
				continue
			}
			if m.Cells[cx][cy].Info.DoorIndex&0x7F == index && m.Cells[cx][cy].Info.DoorIndex&0x80 != 0 {
				cells = append(cells, [2]int{cx, cy})
			}
		}
	}
	m.doorMutex.Lock()
	m.openDoors[index] = doorState{Expiry: time.Now().Add(8 * time.Second), Cells: cells}
	m.doorMutex.Unlock()
	return true
}

func (m *GameMap) IsDoorOpen(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	index := m.Cells[x][y].Info.DoorIndex & 0x7F
	m.doorMutex.RLock()
	_, open := m.openDoors[index]
	m.doorMutex.RUnlock()
	return open
}

// ProcessDoors 关闭超时门并返回变化的格子。
func (m *GameMap) ProcessDoors(now time.Time) []DoorChange {
	m.doorMutex.Lock()
	defer m.doorMutex.Unlock()

	var changes []DoorChange
	for index, state := range m.openDoors {
		if now.Before(state.Expiry) {
			continue
		}
		changes = append(changes, DoorChange{Index: index, Cells: state.Cells})
		delete(m.openDoors, index)
	}
	return changes
}

// GetOpenDoorCells 返回当前处于打开状态的门格，用于新进入视野的玩家同步。
func (m *GameMap) GetOpenDoorCells() [][2]int {
	m.doorMutex.RLock()
	defer m.doorMutex.RUnlock()
	result := make([][2]int, 0, len(m.openDoors))
	for _, state := range m.openDoors {
		if len(state.Cells) > 0 {
			result = append(result, state.Cells[0])
		}
	}
	return result
}

func (m *GameMap) CanFly(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	return true
}

func (m *GameMap) CanMove(x, y int) bool {
	if !m.CanWalk(x, y) {
		return false
	}

	if m.NODRUG {
		return false
	}

	return true
}

func (m *GameMap) GetCell(x, y int) *TMapCellInfo {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return nil
	}
	return &m.Cells[x][y]
}

func gateKey(x, y int) uint32 {
	return uint32(uint16(x))<<16 | uint32(uint16(y))
}

func (m *GameMap) AddGate(sourceX, sourceY int, targetMap string, targetX, targetY int) {
	if m == nil || targetMap == "" {
		return
	}
	m.Objects.Lock()
	defer m.Objects.Unlock()
	m.Gates[gateKey(sourceX, sourceY)] = &MapGate{
		SourceX:   sourceX,
		SourceY:   sourceY,
		TargetMap: targetMap,
		TargetX:   targetX,
		TargetY:   targetY,
	}
}

func (m *GameMap) GetGate(x, y int) *MapGate {
	if m == nil {
		return nil
	}
	m.Objects.RLock()
	defer m.Objects.RUnlock()
	return m.Gates[gateKey(x, y)]
}

func (m *GameMap) AddPlayer(obj MapObject) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	m.Players[obj.GetID()] = obj
}

func (m *GameMap) DelPlayer(id int32) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	delete(m.Players, id)
}

func (m *GameMap) AddNPC(obj MapObject) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	m.NPCs[obj.GetID()] = obj
}

func (m *GameMap) GetNPCs() []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	result := make([]MapObject, 0, len(m.NPCs))
	for _, obj := range m.NPCs {
		result = append(result, obj)
	}
	return result
}

func (m *GameMap) DelNPC(id int32) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	delete(m.NPCs, id)
}

func (m *GameMap) AddMonster(obj MapObject) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	m.Monsters[obj.GetID()] = obj
}

func (m *GameMap) DelMonster(id int32) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	delete(m.Monsters, id)
}

func (m *GameMap) AddHero(obj MapObject) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	m.Heroes[obj.GetID()] = obj
}

func (m *GameMap) DelHero(id int32) {
	m.Objects.Lock()
	defer m.Objects.Unlock()
	delete(m.Heroes, id)
}

func (m *GameMap) GetHeroes() []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	result := make([]MapObject, 0, len(m.Heroes))
	for _, h := range m.Heroes {
		result = append(result, h)
	}
	return result
}

func (m *GameMap) GetPlayersInView(x, y, range_ int) []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	var result []MapObject
	for _, p := range m.Players {
		dx := p.GetX() - x
		dy := p.GetY() - y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx <= range_ && dy <= range_ {
			result = append(result, p)
		}
	}
	return result
}

func (m *GameMap) GetObjectsInView(x, y, range_ int) []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	var result []MapObject
	for _, npc := range m.NPCs {
		dx := npc.GetX() - x
		dy := npc.GetY() - y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx <= range_ && dy <= range_ {
			result = append(result, npc)
		}
	}

	for _, mon := range m.Monsters {
		dx := mon.GetX() - x
		dy := mon.GetY() - y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx <= range_ && dy <= range_ {
			result = append(result, mon)
		}
	}

	return result
}

func (m *GameMap) GetX() int       { return m.Width }
func (m *GameMap) GetY() int       { return m.Height }
func (m *GameMap) GetName() string { return m.MapName }

func (m *GameMap) GetPlayers() []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	result := make([]MapObject, 0, len(m.Players))
	for _, p := range m.Players {
		result = append(result, p)
	}
	return result
}

func (m *GameMap) GetMonsters() []MapObject {
	m.Objects.RLock()
	defer m.Objects.RUnlock()

	result := make([]MapObject, 0, len(m.Monsters))
	for _, mon := range m.Monsters {
		result = append(result, mon)
	}
	return result
}

type MapManager struct {
	Maps       map[string]*GameMap
	lowerNames map[string]string
	Mutex      sync.RWMutex
	PathFinder *PathFinder
}

func NewMapManager() *MapManager {
	return &MapManager{
		Maps:       make(map[string]*GameMap),
		lowerNames: make(map[string]string),
		PathFinder: NewPathFinder(),
	}
}

func (mm *MapManager) LoadMap(mapName, filename string) (*GameMap, error) {
	mm.Mutex.Lock()
	defer mm.Mutex.Unlock()

	if m, ok := mm.Maps[mapName]; ok {
		return m, nil
	}

	m := NewGameMap(mapName, filename)
	if err := m.LoadFromFile(filename); err != nil {
		return m, nil
	}

	mm.Maps[mapName] = m
	mm.lowerNames[strings.ToLower(mapName)] = mapName
	return m, nil
}

func (mm *MapManager) GetMap(mapName string) *GameMap {
	mm.Mutex.RLock()
	defer mm.Mutex.RUnlock()

	if m, ok := mm.Maps[mapName]; ok {
		return m
	}

	if actual, ok := mm.lowerNames[strings.ToLower(mapName)]; ok {
		return mm.Maps[actual]
	}
	return nil
}

func (mm *MapManager) AddMapRoute(sourceMap string, sourceX, sourceY int, targetMap string, targetX, targetY int) bool {
	m := mm.GetMap(sourceMap)
	if m == nil || targetMap == "" {
		return false
	}
	m.AddGate(sourceX, sourceY, targetMap, targetX, targetY)
	return true
}

func (mm *MapManager) FindPath(mapName string, startX, startY, endX, endY int) []*PathNode {
	mm.Mutex.RLock()
	m := mm.Maps[mapName]
	mm.Mutex.RUnlock()

	if m == nil {
		return nil
	}

	return mm.PathFinder.FindPath(m, startX, startY, endX, endY)
}

func (mm *MapManager) GetAllMaps() []*GameMap {
	mm.Mutex.RLock()
	defer mm.Mutex.RUnlock()

	result := make([]*GameMap, 0, len(mm.Maps))
	for _, m := range mm.Maps {
		result = append(result, m)
	}
	return result
}

// GetDuelMap 返回当前空闲的决斗地图（MapInfo 带 DUEL 标记且未进行决斗）。
func (mm *MapManager) GetDuelMap() *GameMap {
	var best *GameMap
	for _, m := range mm.GetAllMaps() {
		if m == nil || !m.Flag.DUEL || m.Dueling {
			continue
		}
		if best == nil || m.MapName < best.MapName {
			best = m
		}
	}
	return best
}

var defaultMapManager *MapManager

func init() {
	defaultMapManager = NewMapManager()
}

func GetMapManager() *MapManager {
	return defaultMapManager
}
