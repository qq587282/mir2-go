package actor

import (
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

type Gender byte
type Job byte

const (
	GenderMan   Gender = 0
	GenderWoman Gender = 1
)

const (
	JobWarr   Job = 0
	JobWizard Job = 1
	JobTaos   Job = 2
	JobRogue  Job = 3
)

type TAbility struct {
	Level         int32
	AC, MAC       int32
	DC, MC, SC    int32
	CC            int32
	HP, MP        int32
	MaxHP, MaxMP  int32
	Exp, MaxExp   uint32
	Weight        uint16
	MaxWeight     uint16
	WearWeight    uint16
	MaxWearWeight uint16
	HandWeight    uint16
	MaxHandWeight uint16
}

type TAddAbility struct {
	WHP, WMP      int32
	HitPoint      uint16
	SpeedPoint    uint16
	AC, MAC       int32
	DC, MC, SC    int32
	CC            int32
	AntiPoison    uint16
	PoisonRecover uint16
	HealthRecover uint16
	SpellRecover  uint16
	AntiMagic     uint16
	Luck, UnLuck  int8
	HitSpeed      int32
}

type TCharState struct {
	X, Y      int
	Direction byte
	Feature   int32
	Status    int32
	Level     int32
	HP, MaxHP int32
}

type Actor interface {
	GetID() int32
	GetName() string
	GetX() int
	GetY() int
	SetX(int)
	SetY(int)
	GetDirection() byte
	SetDirection(byte)
	GetRaceServer() byte
	GetMapName() string
	IsAlive() bool
	GetHP() int32
	AddHP(value int32)
}

type BaseObject struct {
	ID           int32
	Name         string
	MapName      string
	X, Y         int
	Direction    byte
	Hair         byte
	Gender       Gender
	Job          Job
	Gold         int32
	Level        int32
	Ability      TAbility
	AddAbility   TAddAbility
	HP, MP       int32
	MaxHP, MaxMP int32
	PKPoint      int32
	Feature      int32
	Status       int32
	RaceServer   byte
	ViewRange    int
	WalkSpeed    int
	HitSpeed     int
	OnHorse      bool
	HorseType    byte

	GroupID   int32
	GuildID   int32
	GuildRank int

	Alive          bool
	LoginTime      time.Time
	LastActiveTime time.Time

	lock sync.RWMutex
}

func (o *BaseObject) GetID() int32          { return o.ID }
func (o *BaseObject) GetName() string       { return o.Name }
func (o *BaseObject) GetX() int             { return o.X }
func (o *BaseObject) GetY() int             { return o.Y }
func (o *BaseObject) SetX(x int)            { o.X = x }
func (o *BaseObject) SetY(y int)            { o.Y = y }
func (o *BaseObject) GetDirection() byte    { return o.Direction }
func (o *BaseObject) SetDirection(dir byte) { o.Direction = dir }
func (o *BaseObject) GetRaceServer() byte   { return o.RaceServer }
func (o *BaseObject) GetMapName() string    { return o.MapName }
func (o *BaseObject) IsAlive() bool         { return o.Alive }
func (o *BaseObject) GetHP() int32          { return o.HP }
func (o *BaseObject) AddHP(value int32) {
	o.lock.Lock()
	defer o.lock.Unlock()
	o.HP += value
	if o.HP > o.MaxHP {
		o.HP = o.MaxHP
	}
	if o.HP < 0 {
		o.HP = 0
	}
}

func (o *BaseObject) AddMP(value int32) {
	o.lock.Lock()
	defer o.lock.Unlock()
	o.MP += value
	if o.MP > o.MaxMP {
		o.MP = o.MaxMP
	}
	if o.MP < 0 {
		o.MP = 0
	}
}

type TItem struct {
	MakeIndex int32
	Index     uint16
	Dura      uint16
	DuraMax   uint16
	Value     [14]byte
	AddValue  [14]byte
	AddPoint  [14]byte
	MaxDate   int64
}

type TUseItems [protocol.U_CHARM + 1]TItem
type TBagItems []*TItem

type Player struct {
	*BaseObject
	CharID    int32
	Account   string
	UserAddr  string
	SessionID int32

	UseItems  TUseItems
	BagItems  TBagItems
	MagicList []*protocol.THumMagic

	BagGold     int32
	StorageGold int32

	Master    *Player
	SlaveList []*Player

	MyHero *Hero

	QuestFlag  protocol.TQuestFlag
	BonusAbil  protocol.TNakedAbility
	BunusPoint int32

	CharStatus     int32
	StatusTimeArr  [protocol.MAX_STATUS_ATTRIBUTE]uint32
	StatusArrValue [protocol.MAX_STATUS_ATTRIBUTE]uint16

	Poisoned     bool
	PoisonDamage int32

	DeathTime   time.Time
	ReclaimTick time.Time

	ConnectionID int32
	Session      interface{}

	Permission int
	GameMaster bool
	AllowMsg   bool

	TradeInfo interface{}

	Items []*item.TUserItem
}

type Hero struct {
	*BaseObject
	Owner         *Player
	AngryValue    int32
	Loyality      int32
	Exp           uint32
	HeroGender    Gender
	HeroJob       Job
	Hair          byte
	Weapon        uint16
	Clothes       uint16
	Armor         uint16
	Helmet        uint16
	Necklace      uint16
	Bracelet      uint16
	Ring          uint16
	Belt          uint16
	Shoes         uint16
	Bag           TBagItems
	MagicList     []*protocol.THumMagic
	Items         []*TItem
	StatusTimeArr [protocol.MAX_STATUS_ATTRIBUTE]uint32

	TargetID   int32
	WalkTick   time.Time
	AttackTick time.Time
	SearchTick time.Time
	HomeX      int
	HomeY      int
}

func NewHero(owner *Player, name string, job Job, gender Gender) *Hero {
	return &Hero{
		BaseObject: &BaseObject{
			ID:         0,
			Name:       name,
			Job:        job,
			Gender:     gender,
			Level:      1,
			Alive:      true,
			WalkSpeed:  350,
			HitSpeed:   1000,
			RaceServer: protocol.RC_HEROOBJECT,
			HP:         100,
			MP:         100,
			MaxHP:      100,
			MaxMP:      100,
		},
		Owner:      owner,
		HeroJob:    job,
		HeroGender: gender,
		Hair:       1,
		Bag:        make(TBagItems, 0, protocol.MAXHEROBAGITEM),
		MagicList:  make([]*protocol.THumMagic, 0, protocol.MAXMAGIC),
		Items:      make([]*TItem, 0),
	}
}

func NewPlayer(id int32, name string) *Player {
	return &Player{
		BaseObject: &BaseObject{
			ID:         id,
			Name:       name,
			Alive:      true,
			WalkSpeed:  300,
			HitSpeed:   1000,
			Level:      1,
			RaceServer: protocol.RC_PLAYOBJECT,
			HP:         100,
			MP:         100,
			MaxHP:      100,
			MaxMP:      100,
			Ability: TAbility{
				Level:         1,
				MaxHP:         100,
				MaxMP:         100,
				MaxExp:        ExpForLevel(1),
				MaxWeight:     50,
				MaxWearWeight: 15,
				MaxHandWeight: 5,
			},
		},
		BagItems:  make(TBagItems, 0, protocol.MAXBAGITEM),
		MagicList: make([]*protocol.THumMagic, 0, protocol.MAXMAGIC),
	}
}

func (p *Player) GetFeature() int32 {
	feature := int32(p.Gender)
	feature |= int32(p.Hair) << 8
	feature |= int32(p.BaseObject.Job) << 16
	feature |= int32(0) << 24
	return feature
}

func (p *Player) GetCharDesc() *protocol.TCharDesc {
	return &protocol.TCharDesc{
		Feature:   p.GetFeature(),
		Status:    p.Status,
		Level:     p.Level,
		HP:        p.HP,
		MaxHP:     p.MaxHP,
		AddStatus: 0,
	}
}

func (p *Player) GetAbility() *protocol.TAbility {
	return &protocol.TAbility{
		Level:         p.Level,
		AC:            int32(p.AddAbility.AC) + int32(p.BonusAbil.AC),
		MAC:           int32(p.AddAbility.MAC) + int32(p.BonusAbil.MAC),
		DC:            int32(p.AddAbility.DC) + int32(p.BonusAbil.DC),
		MC:            int32(p.AddAbility.MC) + int32(p.BonusAbil.MC),
		SC:            int32(p.AddAbility.SC) + int32(p.BonusAbil.SC),
		CC:            int32(p.AddAbility.CC) + int32(p.BonusAbil.CC),
		HP:            p.HP,
		MP:            p.MP,
		MaxHP:         p.MaxHP,
		MaxMP:         p.MaxMP,
		Exp:           p.Ability.Exp,
		MaxExp:        p.Ability.MaxExp,
		Weight:        p.Ability.Weight,
		MaxWeight:     p.Ability.MaxWeight,
		WearWeight:    p.Ability.WearWeight,
		MaxWearWeight: p.Ability.MaxWearWeight,
		HandWeight:    p.Ability.HandWeight,
		MaxHandWeight: p.Ability.MaxHandWeight,
	}
}

func (p *Player) RecalculateAbility() {
	baseHP := int32(100 + p.Level*20)
	baseMP := int32(50 + p.Level*15)

	switch p.Job {
	case JobWarr:
		baseHP += p.Level * 30
	case JobWizard:
		baseMP += p.Level * 25
	case JobTaos:
		baseHP += p.Level * 15
		baseMP += p.Level * 20
	}

	p.MaxHP = baseHP + int32(p.BonusAbil.HP)
	p.MaxMP = baseMP + int32(p.BonusAbil.MP)

	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
	if p.MP > p.MaxMP {
		p.MP = p.MaxMP
	}
}

func (p *Player) AddItem(item *TItem) bool {
	if len(p.BagItems) >= protocol.MAXBAGITEM {
		return false
	}
	p.BagItems = append(p.BagItems, item)
	return true
}

func (p *Player) equipPosition(attr *item.ItemAttr) int {
	switch attr.ItemType {
	case item.ItemTypeWeapon:
		return protocol.U_WEAPON
	case item.ItemTypeArmor:
		return protocol.U_DRESS
	case item.ItemTypeHelmet:
		return protocol.U_HELMET
	case item.ItemTypeNecklace:
		return protocol.U_NECKLACE
	case item.ItemTypeBelt:
		return protocol.U_BELT
	case item.ItemTypeRing:
		if p.UseItems[protocol.U_RINGL].MakeIndex == 0 {
			return protocol.U_RINGL
		}
		return protocol.U_RINGR
	case item.ItemTypeBracelet:
		if p.UseItems[protocol.U_ARMRINGL].MakeIndex == 0 {
			return protocol.U_ARMRINGL
		}
		return protocol.U_ARMRINGR
	}
	return -1
}

// TakeOnItem equips the bag item at bagIdx into the matching equipment slot.
func (p *Player) TakeOnItem(bagIdx int) bool {
	if bagIdx < 0 || bagIdx >= len(p.BagItems) {
		return false
	}

	bagItem := p.BagItems[bagIdx]
	if bagItem == nil {
		return false
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil || attr.NeedLevel > p.Level {
		return false
	}

	pos := p.equipPosition(attr)
	if pos < 0 {
		return false
	}

	old := p.UseItems[pos]
	if old.MakeIndex != 0 {
		if !p.AddItem(&old) {
			return false
		}
	}

	p.DelItem(bagItem.MakeIndex)
	p.UseItems[pos] = *bagItem
	p.RecalculateAbility()
	return true
}

// TakeOffItem removes the equipment at pos and returns it to the bag.
func (p *Player) TakeOffItem(pos int) bool {
	if pos < 0 || pos > int(protocol.U_CHARM) {
		return false
	}
	if p.UseItems[pos].MakeIndex == 0 {
		return false
	}

	it := p.UseItems[pos]
	if !p.AddItem(&it) {
		return false
	}

	p.UseItems[pos] = TItem{}
	p.RecalculateAbility()
	return true
}

func (p *Player) DelItem(makeIndex int32) bool {
	for i, item := range p.BagItems {
		if item != nil && item.MakeIndex == makeIndex {
			p.BagItems = append(p.BagItems[:i], p.BagItems[i+1:]...)
			return true
		}
	}
	return false
}

func (p *Player) AddMagic(magic *protocol.THumMagic) bool {
	if len(p.MagicList) >= protocol.MAXMAGIC {
		return false
	}
	for _, m := range p.MagicList {
		if m.MagIdx == magic.MagIdx {
			return false
		}
	}
	p.MagicList = append(p.MagicList, magic)
	return true
}

func (p *Player) AddExp(amount int64) bool {
	if amount <= 0 {
		return false
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	p.Ability.Exp += uint32(amount)
	needExp := ExpForLevel(p.Level)
	p.Ability.MaxExp = needExp

	if p.Ability.Exp >= needExp {
		p.Ability.Exp -= needExp
		p.Level++
		p.Ability.Level = p.Level
		p.Ability.MaxExp = ExpForLevel(p.Level)
		return true
	}
	return false
}

func ExpForLevel(level int32) uint32 {
	if level < 1 {
		level = 1
	}
	return uint32(100 * int64(level) * int64(level))
}

type PlayerManager struct {
	Players       map[int32]*Player
	PlayersByName map[string]*Player
	Mutex         sync.RWMutex
	NextID        int32
}

var DefaultPlayerManager *PlayerManager

func init() {
	DefaultPlayerManager = NewPlayerManager()
}

func NewPlayerManager() *PlayerManager {
	return &PlayerManager{
		Players:       make(map[int32]*Player),
		PlayersByName: make(map[string]*Player),
		NextID:        1,
	}
}

func (pm *PlayerManager) GetNextID() int32 {
	id := pm.NextID
	pm.NextID++
	return id
}

func (pm *PlayerManager) AddPlayer(player *Player) {
	pm.Mutex.Lock()
	defer pm.Mutex.Unlock()

	if player.ID == 0 {
		player.ID = pm.GetNextID()
	}
	pm.Players[player.ID] = player
	pm.PlayersByName[player.Name] = player
}

func (pm *PlayerManager) DelPlayer(id int32) {
	pm.Mutex.Lock()
	defer pm.Mutex.Unlock()

	if player, ok := pm.Players[id]; ok {
		delete(pm.PlayersByName, player.Name)
	}
	delete(pm.Players, id)
}

func (pm *PlayerManager) GetPlayer(id int32) *Player {
	pm.Mutex.RLock()
	defer pm.Mutex.RUnlock()
	return pm.Players[id]
}

func (pm *PlayerManager) GetPlayerByName(name string) *Player {
	pm.Mutex.RLock()
	defer pm.Mutex.RUnlock()
	return pm.PlayersByName[name]
}

func (pm *PlayerManager) GetAllPlayers() []*Player {
	pm.Mutex.RLock()
	defer pm.Mutex.RUnlock()

	result := make([]*Player, 0, len(pm.Players))
	for _, p := range pm.Players {
		result = append(result, p)
	}
	return result
}

func GetPlayerManager() *PlayerManager {
	return DefaultPlayerManager
}

func (p *Player) SendMessage(msg string) {
}

func (p *Player) Kick() {
	p.Alive = false
}

// Die handles the player's death: it marks the player dead, applies the
// experience penalty and broadcasts the death animation to nearby players.
func (p *Player) Die(killer Actor) {
	if p.HP > 0 {
		return
	}

	wasAlive := p.Alive
	p.Alive = false

	if !wasAlive {
		return
	}

	if p.Ability.Exp > 0 {
		lost := uint32(float64(p.Ability.Exp) * 0.1)
		if lost > p.Ability.Exp {
			lost = p.Ability.Exp
		}
		p.Ability.Exp -= lost
	}

	if killer != nil {
		if k, ok := killer.(*Player); ok && k != nil && k != p {
			k.PKPoint += 100
		}
	}

	if SendPacketToMap != nil && p.MapName != "" {
		msg := &protocol.TDefaultMessage{
			Recog:  p.ID,
			Ident:  protocol.SM_DEATH,
			Param:  uint16(p.X),
			Tag:    uint16(p.Y),
			Series: uint16(p.Direction),
		}
		data := make([]byte, 0, 14+20)
		data = append(data, msg.Pack()...)
		data = append(data, p.GetCharDesc().Pack()...)
		SendPacketToMap(p.MapName, p.X, p.Y, p.viewRange(), data)
	}
}

func FindPlayerByName(name string) *Player {
	return GetPlayerManager().GetPlayerByName(name)
}

func ToUserItem(src *TItem) *item.TUserItem {
	if src == nil {
		return nil
	}
	dst := &item.TUserItem{
		MakeIndex: src.MakeIndex,
		Index:     src.Index,
		Dura:      src.Dura,
		DuraMax:   src.DuraMax,
		MaxDate:   src.MaxDate,
	}
	copy(dst.Value[:], src.Value[:])
	copy(dst.AddValue[:], src.AddValue[:])
	copy(dst.AddPoint[:], src.AddPoint[:])
	return dst
}

func ToActorItem(src *item.TUserItem) *TItem {
	if src == nil {
		return nil
	}
	dst := &TItem{
		MakeIndex: src.MakeIndex,
		Index:     src.Index,
		Dura:      src.Dura,
		DuraMax:   src.DuraMax,
		MaxDate:   src.MaxDate,
	}
	copy(dst.Value[:], src.Value[:])
	copy(dst.AddValue[:], src.AddValue[:])
	copy(dst.AddPoint[:], src.AddPoint[:])
	return dst
}

func TItemToProtocolTUserItem(src *TItem) *protocol.TUserItem {
	if src == nil {
		return nil
	}
	dst := &protocol.TUserItem{
		MakeIndex: src.MakeIndex,
		Index:     src.Index,
		Dura:      src.Dura,
		DuraMax:   src.DuraMax,
		MaxDate:   src.MaxDate,
	}
	copy(dst.Value[:], src.Value[:])
	copy(dst.AddValue[:], src.AddValue[:])
	copy(dst.AddPoint[:], src.AddPoint[:])
	return dst
}
