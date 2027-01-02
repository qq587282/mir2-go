package actor

import (
	"math/rand"
	"strings"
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
	AddValue2 [14]byte
	MaxDate   float64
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

	MyHero     *Hero
	HeroRecord *Hero
	HeroName   string

	QuestFlag  protocol.TQuestFlag
	BonusAbil  protocol.TNakedAbility
	BunusPoint int32
	CastleType byte

	CharStatus     int32
	StatusTimeArr  [protocol.MAX_STATUS_ATTRIBUTE]uint32
	StatusArrValue [protocol.MAX_STATUS_ATTRIBUTE]uint16
	statusExpire   []time.Time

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

	DuelCreat      *Player
	StartDuelCreat *Player
	DuelItemList   []*TItem
	DuelGold       int32
	DuelOK         bool
	Dueling        bool
	StartDuel      bool
	DuelLastTick   time.Time
	DuelMapName    string

	StoreItems    []*TStoreItem
	Store         bool
	StoreMsg      string
	StoreLastTick time.Time

	GroupItems []*item.GroupItem
	GroupFlags [item.GroupFlagCount]bool

	RobotEnabled bool

	AdminMode bool
	SuperMan  bool
	Observer  bool

	BoxOpen  bool
	BoxType  byte
	BoxSlots [item.BoxSlotCount]*item.TUserItem
	BoxTaken [item.BoxSlotCount]bool

	IncHealth    int32
	IncSpell     int32
	HungerStatus int32

	RememberItemIndex int32
	RememberItemName  string

	UpgradeItemIndex int32
	UpgradeItemName  string

	GamePoint   int32
	GameGold    int32
	CreditPoint int32

	LineNoticeIdx  int
	LineNoticeTick time.Time

	QuestFlags map[int32]int32

	SpouseName string
	Divorced   bool
	MarryCount int

	LastMagicID    uint16
	SeriesSpell    bool
	SeriesNextTick time.Time

	UseThrusting bool
	UseHalfMoon  bool
	UseCrsHit    bool

	TimeRecallEnabled bool
	TimeRecallMap     string
	TimeRecallX       int
	TimeRecallY       int
	TimeRecallAt      time.Time

	VisibleActors map[int32]struct{}
	VisibleItems  map[int32]struct{}
	VisibleDoors  map[uint32]struct{}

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
	UseItems      TUseItems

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

func makeHumanFeature(gender Gender, hair byte, items *TUseItems) int32 {
	dress := 0
	weapon := 0
	if items != nil {
		if items[protocol.U_DRESS].Index > 0 {
			if attr := item.GetItemByIndex(int(items[protocol.U_DRESS].Index)); attr != nil {
				dress = int(attr.Shape) * 2
			}
		}
		if items[protocol.U_WEAPON].Index > 0 {
			if attr := item.GetItemByIndex(int(items[protocol.U_WEAPON].Index)); attr != nil {
				weapon = int(attr.Shape) * 2
			}
		}
	}
	dress += int(gender)
	weapon += int(gender)

	hairIndex := 0
	if items != nil && items[protocol.U_HELMET].Index > 0 {
		if attr := item.GetItemByIndex(int(items[protocol.U_HELMET].Index)); attr != nil {
			switch attr.Shape {
			case 1:
				hairIndex = 4
			case 2:
				hairIndex = 5
			}
		}
	}
	if hairIndex == 0 {
		hairIndex = int(hair)*2 + int(gender)
	} else {
		hairIndex = hairIndex*2 + int(gender)
	}

	feature := int32(0)
	feature |= int32(weapon&0xFF) << 8
	feature |= int32(hairIndex&0xFF) << 16
	feature |= int32(dress&0xFF) << 24
	return feature
}

func (p *Player) GetFeature() int32 {
	return makeHumanFeature(p.Gender, p.Hair, &p.UseItems)
}

func (p *Player) GetCharDesc() *protocol.TCharDesc {
	addStatus := uint32(p.Job) | uint32(p.CastleType)<<8
	if p.Store {
		addStatus |= 1 << 16
	}
	return &protocol.TCharDesc{
		Feature:   p.GetFeature(),
		Status:    p.Status,
		Level:     p.Level,
		HP:        p.HP,
		MaxHP:     p.MaxHP,
		AddStatus: int32(addStatus),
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

	p.AddAbility.AC = 0
	p.AddAbility.MAC = 0
	p.AddAbility.DC = 0
	p.AddAbility.MC = 0
	p.AddAbility.SC = 0
	p.AddAbility.CC = 0
	p.AddAbility.HitPoint = 0
	p.AddAbility.SpeedPoint = 0
	p.AddAbility.AntiMagic = 0
	p.AddAbility.AntiPoison = 0
	p.AddAbility.PoisonRecover = 0
	p.AddAbility.HealthRecover = 0
	p.AddAbility.SpellRecover = 0
	for i := range p.GroupFlags {
		p.GroupFlags[i] = false
	}

	p.ApplyGroupItems()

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

// GetQuestFlag 读取任务标记（对应 MapQuest 的 `check [n] v`）。
func (p *Player) GetQuestFlag(idx int32) int32 {
	if p == nil || p.QuestFlags == nil {
		return 0
	}
	return p.QuestFlags[idx]
}

// SetQuestFlag 写入任务标记（对应 MapQuest 脚本的 `SET [n] v`）。
func (p *Player) SetQuestFlag(idx int32, value int32) {
	if p == nil {
		return
	}
	if p.QuestFlags == nil {
		p.QuestFlags = make(map[int32]int32)
	}
	p.QuestFlags[idx] = value
}

// Marry 与另一名玩家结婚（对应 ObjNpc 的结婚流程）。
func (p *Player) Marry(partner *Player) bool {
	if p == nil || partner == nil || p == partner {
		return false
	}
	if p.SpouseName != "" || partner.SpouseName != "" {
		return false
	}
	if p.Gender == partner.Gender {
		return false
	}
	if p.MapName != partner.MapName {
		return false
	}

	p.SpouseName = partner.Name
	partner.SpouseName = p.Name
	p.MarryCount++
	partner.MarryCount++
	p.Divorced = false
	partner.Divorced = false
	return true
}

// Divorce 解除婚姻关系。
func (p *Player) Divorce() bool {
	if p == nil || p.SpouseName == "" {
		return false
	}

	if spouse := FindPlayerByName(p.SpouseName); spouse != nil {
		spouse.SpouseName = ""
		spouse.Divorced = true
	}

	p.SpouseName = ""
	p.Divorced = true
	return true
}

// MakeWeaponUnlock 对应 TActorObject.MakeWeaponUnlock（祝福油失败时诅咒武器）。
func (p *Player) MakeWeaponUnlock() {
	weapon := &p.UseItems[protocol.U_WEAPON]
	if weapon.MakeIndex == 0 {
		return
	}

	if weapon.Value[3] > 0 {
		weapon.Value[3]--
	} else if weapon.Value[4] < 10 {
		weapon.Value[4]++
	}
}

// WeightChanged 重新计算负重上限（对应 TPlayObject.WeightChanged）。
func (p *Player) WeightChanged() {
	p.lock.Lock()
	p.Ability.MaxWeight = uint16(50 + p.Level*3 + p.AddAbility.WHP/10)
	p.lock.Unlock()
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

// EquipPosition 返回物品装备后的位置（用于 QFunction @TakeOn<位置> 触发）。
func (p *Player) EquipPosition(attr *item.ItemAttr) int {
	if attr == nil {
		return -1
	}
	return p.equipPosition(attr)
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

// ApplyGroupItems 计算套装（物品组）加成，规则与 ObjActor.pas 的套装属性一致。
func (p *Player) ApplyGroupItems() {
	p.GroupItems = p.GroupItems[:0]

	groups := item.GetDefaultGroupItems().Match(itemUseIndexes(p), itemUseOccupied(p))
	if len(groups) == 0 {
		return
	}

	p.GroupItems = append(p.GroupItems, groups...)

	for _, group := range groups {
		if group == nil {
			continue
		}

		p.MaxHP = item.RateValue(group.Rate[item.GroupRateMaxHP], p.MaxHP)
		p.MaxMP = item.RateValue(group.Rate[item.GroupRateMaxMP], p.MaxMP)

		p.AddAbility.AC = item.RateValue(group.Rate[item.GroupRateAC], p.AddAbility.AC)
		p.AddAbility.MAC = item.RateValue(group.Rate[item.GroupRateMAC], p.AddAbility.MAC)
		p.AddAbility.DC = item.RateValue(group.Rate[item.GroupRateDC], p.AddAbility.DC)
		p.AddAbility.MC = item.RateValue(group.Rate[item.GroupRateMC], p.AddAbility.MC)
		p.AddAbility.SC = item.RateValue(group.Rate[item.GroupRateSC], p.AddAbility.SC)
		p.AddAbility.CC = item.RateValue(group.Rate[item.GroupRateCC], p.AddAbility.CC)

		p.AddAbility.HitPoint = uint16(item.RateValue(group.Rate[item.GroupRateHit], int32(p.AddAbility.HitPoint)))
		p.AddAbility.SpeedPoint = uint16(item.RateValue(group.Rate[item.GroupRateSpeed], int32(p.AddAbility.SpeedPoint)))
		p.AddAbility.AntiMagic = uint16(item.RateValue(group.Rate[item.GroupRateAntiMagic], int32(p.AddAbility.AntiMagic)))
		p.AddAbility.AntiPoison = uint16(item.RateValue(group.Rate[item.GroupRateAntiPoison], int32(p.AddAbility.AntiPoison)))
		p.AddAbility.PoisonRecover = uint16(item.RateValue(group.Rate[item.GroupRatePoisonRecover], int32(p.AddAbility.PoisonRecover)))
		p.AddAbility.HealthRecover = uint16(item.RateValue(group.Rate[item.GroupRateHealthRecover], int32(p.AddAbility.HealthRecover)))
		p.AddAbility.SpellRecover = uint16(item.RateValue(group.Rate[item.GroupRateSpellRecover], int32(p.AddAbility.SpellRecover)))

		for flag, value := range group.Flag {
			if value {
				p.GroupFlags[flag] = true
			}
		}
	}
}

func itemUseIndexes(p *Player) [item.UseItemCount]uint16 {
	var indexes [item.UseItemCount]uint16
	for i := 0; i < item.UseItemCount; i++ {
		indexes[i] = p.UseItems[i].Index
	}
	return indexes
}

func itemUseOccupied(p *Player) [item.UseItemCount]bool {
	var occupied [item.UseItemCount]bool
	for i := 0; i < item.UseItemCount; i++ {
		occupied[i] = p.UseItems[i].MakeIndex != 0
	}
	return occupied
}

func (p *Player) HasGroupFlag(flag int) bool {
	if flag < 0 || flag >= item.GroupFlagCount {
		return false
	}
	return p.GroupFlags[flag]
}

func (p *Player) AddExp(amount int64) bool {
	if amount <= 0 {
		return false
	}

	leveledUp := false

	p.lock.Lock()
	p.Ability.Exp += uint32(amount)
	needExp := ExpForLevel(p.Level)
	p.Ability.MaxExp = needExp

	if p.Ability.Exp >= needExp {
		p.Ability.Exp -= needExp
		p.Level++
		p.Ability.Level = p.Level
		p.Ability.MaxExp = ExpForLevel(p.Level)
		leveledUp = true
	}
	p.lock.Unlock()

	if leveledUp && OnPlayerLevelUp != nil {
		OnPlayerLevelUp(p)
	}
	return leveledUp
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
	if SendMessageToPlayer != nil {
		SendMessageToPlayer(p, msg)
	}
}

// SendMessageToPlayer 由服务端注入，用于把系统消息发送给指定玩家。
var SendMessageToPlayer func(player *Player, msg string)

// SendGoldChanged 由服务端注入，用于 `@AddGold` 等命令同步金币变化。
var SendGoldChanged func(player *Player, gold int32)

// SendUserCastle 由服务端注入，用于同步沙巴克徽记。
var SendUserCastle func(player *Player, castleType byte)

// SendHealthChanged 由服务端注入，用于同步玩家 HP/MP 变化。
var SendHealthChanged func(player *Player)

// OnPlayerLevelUp 由服务端注入，用于触发升级脚本（QFunction @PlayLevelUp）。
var OnPlayerLevelUp func(player *Player)

// OnPlayerDie 由服务端注入，用于触发死亡脚本（QFunction @PlayDie）。
var OnPlayerDie func(player *Player, killer Actor)

// OnHeroCreated 由服务端注入，用于触发英雄创建脚本（QFunction @MasterOK）。
var OnHeroCreated func(player *Player, hero *Hero)

// OnHeroRecordChanged 由服务端注入，在英雄创建/删除后立即保存角色数据。
var OnHeroRecordChanged func(player *Player)

// OnHorseChanged 由服务端注入，用于触发骑马脚本（QFunction @OnHorse）。
var OnHorseChanged func(player *Player, on bool)

// OnMapMove 由服务端注入，用于脚本 MAPMOVE 的真实换地图与客户端同步。
var OnMapMove func(player *Player, mapName string, x, y int)

// OnExchangeMap 由服务端注入，用于脚本 EXCHANGEMAP 随机传送到目标地图。
var OnExchangeMap func(player *Player, mapName string)

// OnGoHome 由服务端注入，用于脚本 GOHOME 回城。
var OnGoHome func(player *Player)

// OnPlayerScatter 由服务端注入，用于触发 @ScatterBagItems（死亡散落背包）。
var OnPlayerScatter func(killer, dead *Player, itemName, mapName string, x, y int)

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
		if mon, ok := killer.(*TMonster); ok && mon != nil {
			mon.SayMsg(MonSayKillHuman, p)
		}
	}

	p.scatterBagItems(killer)

	if SendPacketToMap != nil && p.MapName != "" {
		msg := &protocol.TDefaultMessage{
			Recog:  p.ID,
			Ident:  protocol.SM_DEATH,
			Param:  uint16(p.X),
			Tag:    uint16(p.Y),
			Series: uint16(p.Direction),
		}
		data := make([]byte, 0, protocol.SizeDefaultMessage+32)
		data = append(data, msg.Pack()...)
		data = append(data, encodeCharDesc(p.GetCharDesc())...)
		SendPacketToMap(p.MapName, p.X, p.Y, p.viewRange(), data)
	}

	if OnPlayerDie != nil {
		OnPlayerDie(p, killer)
	}
}

func FindPlayerByName(name string) *Player {
	return GetPlayerManager().GetPlayerByName(name)
}

// MaxBagItems 是角色背包容量（对应 MAXBAGITEM）。
const MaxBagItems = protocol.MAXBAGITEM

// CountMonstersOnMap 统计指定地图上名称匹配的怪物数量。
func CountMonstersOnMap(mapName, monsterName string) int {
	if mapName == "" || monsterName == "" {
		return 0
	}
	count := 0
	for _, mon := range GetMonsterManager().GetAllMonsters() {
		if mon == nil || !mon.Alive {
			continue
		}
		if mon.MapName == mapName && strings.EqualFold(mon.MonsterName, monsterName) {
			count++
		}
	}
	return count
}

// DieScatterBagRate 对应 g_Config.nDieScatterBagRate（默认 3，即 1/3 概率）。
var DieScatterBagRate = 3

// scatterBagItems 死亡时按概率把背包物品散落到地面（对应 TPlayObject.ScatterBagItems）。
func (p *Player) scatterBagItems(killer Actor) {
	if len(p.BagItems) == 0 {
		return
	}

	killerPlayer, _ := killer.(*Player)
	scatterAll := DieScatterBagRate <= 1
	kept := make(TBagItems, 0, len(p.BagItems))

	for _, it := range p.BagItems {
		if it == nil {
			continue
		}
		if !scatterAll && rand.Intn(DieScatterBagRate) != 0 {
			kept = append(kept, it)
			continue
		}

		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			kept = append(kept, it)
			continue
		}

		userItem := ToUserItem(it)
		if userItem == nil {
			kept = append(kept, it)
			continue
		}
		userItem.MakeIndex = item.DefaultItemManager.GetNextIndex()

		x := p.X + rand.Intn(3) - 1
		y := p.Y + rand.Intn(3) - 1
		drop := &item.ItemDrop{
			Item:       userItem,
			MapName:    p.MapName,
			X:          x,
			Y:          y,
			DropTime:   time.Now().Unix(),
			CreateTime: time.Now(),
		}
		if killerPlayer != nil {
			drop.OwnerID = killerPlayer.ID
			drop.ProtectFor = item.DefaultPickupProtect
		}

		if item.DefaultItemManager.AddItem(drop) == 0 {
			kept = append(kept, it)
			continue
		}
		BroadcastItemShow(drop)

		if killerPlayer != nil && OnPlayerScatter != nil {
			OnPlayerScatter(killerPlayer, p, attr.Name, p.MapName, x, y)
		}
	}

	p.BagItems = kept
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
	copy(dst.AddValue2[:], src.AddValue2[:])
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
	copy(dst.AddValue2[:], src.AddValue2[:])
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
	copy(dst.AddValue2[:], src.AddValue2[:])
	return dst
}
