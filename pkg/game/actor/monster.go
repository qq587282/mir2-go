package actor

import (
	"math/rand"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/event"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

type MonsterRace int

const (
	RACE_NONE        MonsterRace = 0
	RACE_PLAYER      MonsterRace = 1
	RACE_NPC         MonsterRace = 2
	RACE_MONSTER     MonsterRace = 3
	RACE_ANIMAL      MonsterRace = 4
	RACEGuard        MonsterRace = 5
	RACE_HUMAN       MonsterRace = 6
	RACE_MERC        MonsterRace = 7
	RACE_ESSENCE     MonsterRace = 8
	RACE_NOMAL_NPC   MonsterRace = 10
	RACE_ANGEL       MonsterRace = 11
	RACE_ARCHERGUARD MonsterRace = 12
	RACE_HERO        MonsterRace = 66
)

type AIState int

const (
	AI_STATE_IDLE AIState = iota
	AI_STATE_MOVE
	AI_STATE_TRACE
	AI_STATE_ATTACK
	AI_STATE_RETURN
	AI_STATE_FLEE
	AI_STATE_DEAD
)

type AIMode int

const (
	AI_MODE_NORMAL AIMode = iota
	AI_MODE_ATTACK
	AI_MODE_GUARD
	AI_MODE_FOLLOW
	AI_MODE_PATROL
)

type TMonster struct {
	*BaseObject
	Master *Player

	MonsterType MonsterRace
	Appr        uint16
	RaceImg     byte
	MonsterName string

	ViewRange   int
	AttackRange int
	WalkSpeed   int
	RunSpeed    int

	HP      int32
	MaxHP   int32
	MP      int32
	MaxMP   int32
	AC      int32
	MAC     int32
	DC      int32
	MaxDC   int32
	MC      int32
	SC      int32
	Speed   int
	HitRate int

	Exp  uint32
	Gold int32

	AIState AIState
	AIMode  AIMode

	WalkCount     int
	WalkTick      time.Time
	WalkWaitUntil time.Time
	AttackTick    time.Time
	AIThinkTick   time.Time
	SearchTick    time.Time

	TargetID         int32
	TargetX, TargetY int
	HomeX, HomeY     int

	DropItemList []*DropItem
	DropGold     int32

	Undead        bool
	HolySeize     bool
	HolySeizeTick time.Time

	Poisoned     bool
	PoisonDamage int32

	Event *event.BaseEvent

	SkillList []*MonsterSkill

	NoDropItem bool
	NoGold     bool
	Castle     bool

	OnMouseMove   bool
	OnMouseReturn bool
	OnMouseStruck bool

	RangedAttack bool
	AttackMax    int
	AttackCount  int

	Ability     *SpecialAbilityConfig
	AbilityTick time.Time

	IsSummon      bool
	SummonOwnerID int32
	SummonExpire  time.Time

	BodyLeathery int32
	MeatQuality  int32
	Skeleton     bool
	ButchCount   int32

	WalkWait int
	WalkStep int

	DeathTime time.Time
}

type DropItem struct {
	ItemName  string
	DropRate  int
	DropCount int
	ItemType  string
	NeedLevel int
	JobLimit  Job
	MaxDura   uint16
	AC        int32
	MAC       int32
	DC        int32
	MC        int32
	SC        int32
	HP        int32
	MP        int32
	Speed     int32
	HIT       int32
}

type ItemDrops struct {
	Items []DropItem
	Mutex sync.RWMutex
}

type MonsterSkill struct {
	SkillID   uint16
	SkillName string
	Power     int
	Range     int
	Delay     time.Duration
	LastUse   time.Time
}

func NewMonster(id int32, name string, appr uint16) *TMonster {
	return &TMonster{
		BaseObject: &BaseObject{
			ID:         id,
			Name:       name,
			RaceServer: protocol.RC_MONSTER,
			Alive:      true,
			WalkSpeed:  500,
			ViewRange:  6,
		},
		MonsterName:  name,
		Appr:         appr,
		RaceImg:      protocol.RC_MONSTER,
		RunSpeed:     350,
		AttackRange:  1,
		AIState:      AI_STATE_IDLE,
		AIMode:       AI_MODE_NORMAL,
		WalkTick:     time.Now(),
		AIThinkTick:  time.Now(),
		SearchTick:   time.Now(),
		WalkStep:     1,
		WalkWait:     600,
		SkillList:    make([]*MonsterSkill, 0),
		DropItemList: make([]*DropItem, 0),
	}
}

func (m *TMonster) Initialize() {
	m.RecalculateAbility()
}

func (m *TMonster) RecalculateAbility() {
	m.MaxHP = int32(100 + m.Level*10)
	m.MaxMP = int32(50 + m.Level*5)

	if m.HP == 0 {
		m.HP = m.MaxHP
	}
	if m.MP == 0 {
		m.MP = m.MaxMP
	}
}

func (m *TMonster) Think() {
	if !m.Alive {
		return
	}

	if time.Since(m.AIThinkTick) < time.Millisecond*500 {
		return
	}
	m.AIThinkTick = time.Now()

	if m.HolySeize && time.Since(m.HolySeizeTick) > time.Second*10 {
		m.HolySeize = false
	}

	if m.HolySeize {
		m.HolySeizeTick = time.Now()
		return
	}

	switch m.AIState {
	case AI_STATE_IDLE:
		m.AI_Idle()
	case AI_STATE_MOVE:
		m.AI_Move()
	case AI_STATE_TRACE:
		m.AI_Trace()
	case AI_STATE_ATTACK:
		m.AI_Attack()
	case AI_STATE_RETURN:
		m.AI_Return()
	}
}

func (m *TMonster) AI_Idle() {
	if time.Since(m.SearchTick) < time.Second*2 {
		return
	}
	m.SearchTick = time.Now()

	if m.Master != nil && m.followMaster() {
		return
	}

	if m.Ability != nil && m.Ability.Ability == AbilityHealer {
		m.HealNearbyMonsters()
	}

	target := m.SearchTarget()
	if target != nil {
		m.TargetID = target.GetID()
		m.AIState = AI_STATE_TRACE
		return
	}

	if m.AIMode != AI_MODE_GUARD && rand.Intn(100) < 30 {
		m.AIState = AI_STATE_MOVE
	}
}

// followMaster 让召唤物跟随主人；距离过远时直接传送到主人附近。
func (m *TMonster) followMaster() bool {
	if m == nil || m.Master == nil || !m.Master.Alive {
		return false
	}

	dist := Distance(m.X, m.Y, m.Master.X, m.Master.Y)
	if dist > 12 {
		if gm := mapOfMonster(m); gm != nil {
			if gm.CanWalk(m.Master.X, m.Master.Y) {
				m.X = m.Master.X
				m.Y = m.Master.Y
				m.BroadcastAppear()
			}
		}
		return true
	}

	if dist > 2 {
		m.TraceTarget(m.Master)
		return true
	}

	return false
}

func (m *TMonster) walkInterval() time.Duration {
	if m.WalkSpeed <= 0 {
		return 500 * time.Millisecond
	}
	return time.Duration(m.WalkSpeed) * time.Millisecond
}

func (m *TMonster) canWalkStep(now time.Time) bool {
	if !m.WalkWaitUntil.IsZero() && now.Before(m.WalkWaitUntil) {
		return false
	}
	return now.Sub(m.WalkTick) >= m.walkInterval()
}

func (m *TMonster) afterWalkStep(now time.Time) {
	m.WalkTick = now
	m.WalkCount++
	step := m.WalkStep
	if step < 1 {
		step = 1
	}
	if m.WalkCount >= step {
		m.WalkCount = 0
		if m.WalkWait > 0 {
			m.WalkWaitUntil = now.Add(time.Duration(m.WalkWait) * time.Millisecond)
		}
	}
}

func (m *TMonster) AI_Move() {
	now := time.Now()
	if !m.canWalkStep(now) {
		return
	}

	dir := rand.Intn(8)
	nx, ny := m.GetNextPos(dir, 1)

	gm := gamemap.GetMapManager()
	gameMap := gm.GetMap(m.MapName)
	if gameMap == nil {
		return
	}

	if !gameMap.CanWalk(nx, ny) {
		m.AIState = AI_STATE_IDLE
		return
	}

	m.X = nx
	m.Y = ny
	m.Direction = byte(dir)
	m.BroadcastWalk(nx, ny, byte(dir))
	m.afterWalkStep(now)
	if m.WalkCount == 0 {
		m.AIState = AI_STATE_IDLE
	}
}

func (m *TMonster) AI_Trace() {
	if m.TargetID == 0 {
		m.AIState = AI_STATE_IDLE
		return
	}

	target := GetActorByID(m.TargetID)
	if target == nil || !target.IsAlive() {
		m.TargetID = 0
		m.AIState = AI_STATE_IDLE
		return
	}

	dist := Distance(m.X, m.Y, target.GetX(), target.GetY())

	if dist <= m.AttackRange {
		m.AIState = AI_STATE_ATTACK
		return
	}

	if dist > m.ViewRange*2 {
		m.TargetID = 0
		m.AIState = AI_STATE_IDLE
		return
	}

	m.TraceTarget(target)
}

func (m *TMonster) AI_Attack() {
	if time.Since(m.AttackTick) < time.Duration(m.WalkSpeed)*time.Millisecond {
		return
	}

	if m.TargetID == 0 {
		m.AIState = AI_STATE_IDLE
		return
	}

	target := GetActorByID(m.TargetID)
	if target == nil || !target.IsAlive() {
		m.TargetID = 0
		m.AIState = AI_STATE_IDLE
		return
	}

	dist := Distance(m.X, m.Y, target.GetX(), target.GetY())
	if m.RangedAttack && dist <= m.rangedRange() {
		m.flyAxeAttack(target)
		m.AttackTick = time.Now()
		return
	}

	if m.ApplySpecialAbility(target) {
		m.AttackTick = time.Now()
		return
	}

	if dist > m.AttackRange {
		m.AIState = AI_STATE_TRACE
		return
	}

	if m.tryCastSkill(target) {
		m.AttackTick = time.Now()
		if rand.Intn(100) < 50 {
			m.AIState = AI_STATE_IDLE
		}
		return
	}

	m.Attack(target)
	m.AttackTick = time.Now()

	if rand.Intn(100) < 50 {
		m.AIState = AI_STATE_IDLE
	}
}

const (
	defaultRangedRange = 7
	maxAxeAttackCount  = 2
)

func (m *TMonster) rangedRange() int {
	if m.AttackRange > defaultRangedRange {
		return m.AttackRange
	}
	return defaultRangedRange
}

// flyAxeAttack 实现 ObjAxeMon.pas 的飞斧远程攻击（连续攻击 maxAxeAttackCount 次）。
func (m *TMonster) flyAxeAttack(target Actor) {
	if target == nil || !target.IsAlive() {
		return
	}

	maxCount := m.AttackMax
	if maxCount <= 0 {
		maxCount = maxAxeAttackCount
	}

	if m.AttackCount >= maxCount {
		if rand.Intn(5) == 0 {
			m.AttackCount = 0
		}
		return
	}
	m.AttackCount++

	dir := directionTo(m.X, m.Y, target.GetX(), target.GetY())
	m.Direction = byte(dir)

	damage := m.CalcAttackPower(m.DC, m.MaxDC)
	if damage <= 0 {
		return
	}

	target.AddHP(-damage)

	m.broadcast(protocol.RM_FLYAXE, uint16(dir), uint16(m.X), uint16(m.Y), nil)

	switch t := target.(type) {
	case *Player:
		t.BroadcastStruck(damage)
	case *TMonster:
		t.BroadcastStruck(damage)
	}
}

func (m *TMonster) tryCastSkill(target Actor) bool {
	if len(m.SkillList) == 0 || target == nil {
		return false
	}

	for _, sk := range m.SkillList {
		if sk == nil {
			continue
		}
		if time.Since(sk.LastUse) < sk.Delay {
			continue
		}

		dist := Distance(m.X, m.Y, target.GetX(), target.GetY())
		if dist > sk.Range {
			continue
		}

		sk.LastUse = time.Now()
		m.BroadcastSpell(sk.SkillID, target.GetX(), target.GetY())

		damage := int32(sk.Power)
		if damage < 1 {
			damage = 1
		}

		switch t := target.(type) {
		case *Player:
			t.AddHP(-damage)
			t.BroadcastStruck(damage)
			if t.GetHP() <= 0 {
				t.Die(m)
			}
		case *TMonster:
			t.StruckBy(m, damage)
		}
		return true
	}

	return false
}

func (m *TMonster) AI_Return() {
	if m.X == m.HomeX && m.Y == m.HomeY {
		m.AIState = AI_STATE_IDLE
		return
	}

	m.TraceToHome()

	if m.X == m.HomeX && m.Y == m.HomeY {
		m.AIState = AI_STATE_IDLE
	}
}

func (m *TMonster) SearchTarget() Actor {
	gm := gamemap.GetMapManager()
	gameMap := gm.GetMap(m.MapName)
	if gameMap == nil {
		return nil
	}

	players := gameMap.GetPlayers()
	var nearest Actor
	minDist := m.ViewRange + 1

	for _, p := range players {
		if player, ok := p.(*Player); ok {
			if !player.IsAlive() {
				continue
			}

			if m.Master != nil && player.GetID() == m.Master.GetID() {
				continue
			}

			if player.IsTransparent() {
				continue
			}

			if m.AIMode == AI_MODE_GUARD && player.PKPoint <= 0 {
				continue
			}

			dist := Distance(m.X, m.Y, player.GetX(), player.GetY())
			if dist <= m.ViewRange && dist < minDist {
				minDist = dist
				nearest = player
			}
		}
	}

	return nearest
}

func directionIndex(dx, dy int) int {
	if dx == 0 && dy < 0 {
		return 0
	}
	if dx > 0 && dy < 0 {
		return 1
	}
	if dx > 0 && dy == 0 {
		return 2
	}
	if dx > 0 && dy > 0 {
		return 3
	}
	if dx == 0 && dy > 0 {
		return 4
	}
	if dx < 0 && dy > 0 {
		return 5
	}
	if dx < 0 && dy == 0 {
		return 6
	}
	return 7
}

func (m *TMonster) stepToward(tx, ty int) bool {
	now := time.Now()
	if !m.canWalkStep(now) {
		return false
	}

	gameMap := gamemap.GetMapManager().GetMap(m.MapName)
	if gameMap == nil {
		return false
	}

	baseDir := directionIndex(tx-m.X, ty-m.Y)
	moved := false
	for _, offset := range []int{0, 1, -1, 2, -2} {
		dir := (baseDir + offset + 8) & 7
		nx, ny := m.GetNextPos(dir, 1)
		if !gameMap.CanWalk(nx, ny) {
			continue
		}
		m.X = nx
		m.Y = ny
		m.Direction = byte(dir)
		m.BroadcastWalk(nx, ny, byte(dir))
		moved = true
		break
	}

	m.afterWalkStep(now)
	return moved
}

func (m *TMonster) TraceTarget(target Actor) {
	m.stepToward(target.GetX(), target.GetY())
}

func (m *TMonster) TraceToHome() {
	m.stepToward(m.HomeX, m.HomeY)
}

func (m *TMonster) Attack(target Actor) {
	damage := m.CalcAttackPower(m.DC, m.MaxDC)

	crit := false
	if rand.Intn(100) < 10 {
		damage *= 2
		crit = true
	}

	if damage < 1 {
		damage = 1
	}

	m.BroadcastHit(m.X, m.Y, m.Direction)

	switch t := target.(type) {
	case *Player:
		t.AddHP(-damage)
		t.BroadcastStruck(damage)
		if t.GetHP() <= 0 {
			t.Die(m)
		}
	case *TMonster:
		t.StruckBy(m, damage)
	}

	m.SendAttackMsg(target.GetID(), damage, crit)
}

func (m *TMonster) StruckBy(attacker Actor, damage int32) {
	if !m.Alive {
		return
	}

	if damage < 1 {
		damage = 1
	}

	m.AddHP(-damage)
	m.BroadcastStruck(damage)
	m.SayMsg(MonSayUnderFire, attacker)

	if reflect := m.ReflectDamage(attacker); reflect > 0 && attacker != nil && attacker.IsAlive() {
		damageActor(m, attacker, reflect)
	}

	if m.HP <= 0 {
		m.OnKilledBy(attacker)
	}
}

func (m *TMonster) CalcAttackPower(dc, maxDC int32) int32 {
	base := dc
	if maxDC > dc {
		base += int32(rand.Intn(int(maxDC - dc + 1)))
	}
	return base
}

func (m *TMonster) SendAttackMsg(targetID int32, damage int32, crit bool) {
}

// OnMonsterKilled 由服务端注入，用于触发击杀脚本（QFunction @KillMon）。
var OnMonsterKilled func(player *Player, monster *TMonster)

func (m *TMonster) OnKilledBy(killer Actor) {
	m.SayMsg(MonSayDie, killer)
	m.giveExp(killer)

	if p, ok := killer.(*Player); ok && p != nil && OnMonsterKilled != nil {
		OnMonsterKilled(p, m)
	}

	if !m.NoDropItem {
		m.DropItems(killer)
	}

	if !m.NoGold && m.Gold > 0 {
		m.DropGoldItems(killer)
	}

	m.Die()
}

func (m *TMonster) giveExp(killer Actor) {
	awarded := false
	if p, ok := killer.(*Player); ok && p != nil {
		p.AddExp(int64(m.Exp))
		p.SendWinExp(m.Exp)
		awarded = true
	}

	if m.Master != nil && (!awarded || m.Master != killer) {
		m.Master.AddExp(int64(m.Exp))
		m.Master.SendWinExp(m.Exp)
	}
}

func (m *TMonster) DropItems(killer Actor) {
	drops := m.GetDropItemList()
	if len(drops) == 0 {
		return
	}

	for i := range drops {
		if rand.Intn(10000) < drops[i].DropRate {
			m.dropItemOnGround(drops[i])
			break
		}
	}
}

func (m *TMonster) dropItemOnGround(drop *DropItem) {
	userItem := m.MakeDropUserItem(drop)
	if userItem == nil {
		return
	}

	x := m.X + rand.Intn(3) - 1
	y := m.Y + rand.Intn(3) - 1
	userItem.MakeIndex = int32(time.Now().UnixNano())

	dropInfo := &item.ItemDrop{
		Item:    userItem,
		MapName: m.MapName,
		X:       x,
		Y:       y,
		CanPick: true,
	}
	item.DefaultItemManager.AddItem(dropInfo)
	BroadcastItemShow(dropInfo)
}

func (m *TMonster) DropGoldItems(killer Actor) {
	if m.Gold <= 0 {
		return
	}

	if p, ok := killer.(*Player); ok && p != nil {
		p.Gold += m.Gold
		p.SendGoldChanged()
	}
}

func (m *TMonster) Die() {
	m.Alive = false
	m.AIState = AI_STATE_DEAD
	m.DeathTime = time.Now()

	m.BroadcastDeath()

	if gameMap := gamemap.GetMapManager().GetMap(m.MapName); gameMap != nil {
		gameMap.DelMonster(m.ID)
	}
	GetMonsterManager().DelMonster(m.ID)
}

func (m *TMonster) AddHP(value int32) {
	m.HP += value
	if m.HP > m.MaxHP {
		m.HP = m.MaxHP
	}
	if m.HP < 0 {
		m.HP = 0
	}
}

func (m *TMonster) AddMP(value int32) {
	m.MP += value
	if m.MP > m.MaxMP {
		m.MP = m.MaxMP
	}
	if m.MP < 0 {
		m.MP = 0
	}
}

func (m *TMonster) Struck(damage int32) {
	m.StruckBy(nil, damage)
}

func (m *TMonster) GetNextPos(dir, step int) (int, int) {
	nx := m.X
	ny := m.Y

	switch dir {
	case 0:
		ny -= step
	case 1:
		nx += step
		ny -= step
	case 2:
		nx += step
	case 3:
		nx += step
		ny += step
	case 4:
		ny += step
	case 5:
		nx -= step
		ny += step
	case 6:
		nx -= step
	case 7:
		nx -= step
		ny -= step
	}

	return nx, ny
}

type MonsterManager struct {
	Monsters       map[int32]*TMonster
	MonstersByName map[string][]*TMonster
	Mutex          sync.RWMutex
	NextID         int32
}

var DefaultMonsterManager *MonsterManager

func init() {
	DefaultMonsterManager = NewMonsterManager()
}

func NewMonsterManager() *MonsterManager {
	return &MonsterManager{
		Monsters:       make(map[int32]*TMonster),
		MonstersByName: make(map[string][]*TMonster),
		NextID:         10000,
	}
}

func (mm *MonsterManager) GetNextID() int32 {
	id := mm.NextID
	mm.NextID++
	return id
}

func (mm *MonsterManager) AddMonster(mon *TMonster) {
	mm.Mutex.Lock()
	defer mm.Mutex.Unlock()

	mon.ID = mm.GetNextID()
	mm.Monsters[mon.ID] = mon

	if _, ok := mm.MonstersByName[mon.MonsterName]; !ok {
		mm.MonstersByName[mon.MonsterName] = make([]*TMonster, 0)
	}
	mm.MonstersByName[mon.MonsterName] = append(mm.MonstersByName[mon.MonsterName], mon)
}

func (mm *MonsterManager) DelMonster(id int32) {
	mm.Mutex.Lock()
	defer mm.Mutex.Unlock()

	if mon, ok := mm.Monsters[id]; ok {
		name := mon.MonsterName
		if list, ok := mm.MonstersByName[name]; ok {
			for i, m := range list {
				if m.ID == id {
					mm.MonstersByName[name] = append(list[:i], list[i+1:]...)
					break
				}
			}
		}
	}
	delete(mm.Monsters, id)
}

func (mm *MonsterManager) GetMonster(id int32) *TMonster {
	mm.Mutex.RLock()
	defer mm.Mutex.RUnlock()
	return mm.Monsters[id]
}

func (mm *MonsterManager) GetMonstersByName(name string) []*TMonster {
	mm.Mutex.RLock()
	defer mm.Mutex.RUnlock()
	return mm.MonstersByName[name]
}

func (mm *MonsterManager) GetAllMonsters() []*TMonster {
	mm.Mutex.RLock()
	defer mm.Mutex.RUnlock()

	result := make([]*TMonster, 0, len(mm.Monsters))
	for _, m := range mm.Monsters {
		result = append(result, m)
	}
	return result
}

func (mm *MonsterManager) ProcessAll() {
	mm.Mutex.RLock()
	monsters := make([]*TMonster, 0, len(mm.Monsters))
	for _, m := range mm.Monsters {
		monsters = append(monsters, m)
	}
	mm.Mutex.RUnlock()

	for _, m := range monsters {
		m.Think()
	}

	now := time.Now()
	for _, m := range monsters {
		if m.SummonExpired(now) {
			if gm := mapOfMonster(m); gm != nil {
				gm.DelMonster(m.ID)
			}
			mm.DelMonster(m.ID)
		}
	}
}

func GetMonsterManager() *MonsterManager {
	return DefaultMonsterManager
}

func GetActorByID(id int32) Actor {
	if player := GetPlayerManager().GetPlayer(id); player != nil {
		return player
	}
	if monster := GetMonsterManager().GetMonster(id); monster != nil {
		return monster
	}
	return nil
}

func Distance(x1, y1, x2, y2 int) int {
	dx := x1 - x2
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y2
	if dy < 0 {
		dy = -dy
	}
	if dy > dx {
		return dy
	}
	return dx
}

type DropTable struct {
	Items []DropItem
	Mutex sync.RWMutex
}

var DefaultDropTable *DropTable

func init() {
	DefaultDropTable = NewDropTable()
}

func NewDropTable() *DropTable {
	dt := &DropTable{
		Items: make([]DropItem, 0),
	}
	dt.initDefaultItems()
	return dt
}

func (dt *DropTable) initDefaultItems() {
	dt.Items = []DropItem{
		{ItemName: "金创药(小)", DropRate: 800, DropCount: 1, MaxDura: 10},
		{ItemName: "金创药(中)", DropRate: 500, DropCount: 1, MaxDura: 20},
		{ItemName: "金创药(大)", DropRate: 300, DropCount: 1, MaxDura: 50},
		{ItemName: "魔法药(小)", DropRate: 800, DropCount: 1, MaxDura: 10},
		{ItemName: "魔法药(中)", DropRate: 500, DropCount: 1, MaxDura: 20},
		{ItemName: "魔法药(大)", DropRate: 300, DropCount: 1, MaxDura: 50},
		{ItemName: "强效金创药", DropRate: 200, DropCount: 1, MaxDura: 100},
		{ItemName: "强效魔法药", DropRate: 200, DropCount: 1, MaxDura: 100},
		{ItemName: "回城卷", DropRate: 500, DropCount: 1, MaxDura: 1},
		{ItemName: "随机卷", DropRate: 400, DropCount: 1, MaxDura: 1},
		{ItemName: "地牢逃脱卷", DropRate: 300, DropCount: 1, MaxDura: 1},
		{ItemName: "祝福油", DropRate: 100, DropCount: 1, MaxDura: 1},
		{ItemName: "战神油", DropRate: 50, DropCount: 1, MaxDura: 1},
		{ItemName: "修复油", DropRate: 80, DropCount: 1, MaxDura: 1},
		{ItemName: "任务卷轴", DropRate: 150, DropCount: 1, MaxDura: 1},
		{ItemName: "回城石", DropRate: 100, DropCount: 1, MaxDura: 1},
		{ItemName: "行会回城卷", DropRate: 50, DropCount: 1, MaxDura: 1},
		{ItemName: "随机传送石", DropRate: 80, DropCount: 1, MaxDura: 1},
		{ItemName: "回城卷(包)", DropRate: 100, DropCount: 1, MaxDura: 1},
		{ItemName: "疗伤药", DropRate: 250, DropCount: 1, MaxDura: 30},
	}
}

func (dt *DropTable) AddItem(item DropItem) {
	dt.Mutex.Lock()
	defer dt.Mutex.Unlock()
	dt.Items = append(dt.Items, item)
}

func (dt *DropTable) GetDropItems() []DropItem {
	dt.Mutex.RLock()
	defer dt.Mutex.RUnlock()
	result := make([]DropItem, len(dt.Items))
	copy(result, dt.Items)
	return result
}

func GetDefaultDropTable() *DropTable {
	return DefaultDropTable
}
