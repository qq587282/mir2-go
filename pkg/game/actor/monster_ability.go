package actor

import (
	"math/rand"
	"strings"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

// SpecialAbility 对应 ObjMonMir3.pas 中各特殊怪物的技能类型。
type SpecialAbility byte

const (
	AbilityNone SpecialAbility = iota
	AbilityHealer
	AbilityElectric
	AbilityAroundAttack
	AbilityThunderBolt
	AbilityMassAttack
	AbilityPoisonAttack
	AbilityThorns
	AbilityEarthQuake
)

// SpecialAbilityConfig 描述特殊技能的触发概率、范围与强度。
type SpecialAbilityConfig struct {
	Ability    SpecialAbility
	Interval   time.Duration
	Range      int
	Chance     int // 0-100，0 表示必中
	Power      int32
	PoisonType StatusType
	PoisonTime int
}

func (c SpecialAbilityConfig) chance() int {
	if c.Chance <= 0 {
		return 100
	}
	if c.Chance > 100 {
		return 100
	}
	return c.Chance
}

// ApplySpecialAbility 在攻击阶段尝试释放特殊技能，返回是否释放。
func (m *TMonster) ApplySpecialAbility(target Actor) bool {
	if m == nil || m.Ability == nil || m.Ability.Ability == AbilityNone {
		return false
	}

	switch m.Ability.Ability {
	case AbilityAroundAttack, AbilityMassAttack, AbilityEarthQuake:
		// 范围技能不需要指定目标
	default:
		if target == nil {
			return false
		}
	}

	now := time.Now()
	if !m.AbilityTick.IsZero() && now.Sub(m.AbilityTick) < m.Ability.Interval {
		return false
	}

	if rand.Intn(100) >= m.Ability.chance() {
		return false
	}

	switch m.Ability.Ability {
	case AbilityElectric:
		return m.electricAttack(target)
	case AbilityAroundAttack:
		return m.aroundAttack()
	case AbilityThunderBolt:
		return m.thunderBolt(target)
	case AbilityMassAttack:
		return m.massAttack()
	case AbilityPoisonAttack:
		return m.poisonAttack(target)
	case AbilityEarthQuake:
		return m.earthQuake()
	}

	return false
}

func (m *TMonster) abilityRange() int {
	if m.Ability == nil || m.Ability.Range <= 0 {
		return 3
	}
	return m.Ability.Range
}

func (m *TMonster) abilityPower() int32 {
	if m.Ability == nil || m.Ability.Power <= 0 {
		if m.MC > 0 {
			return m.MC
		}
		return m.DC
	}
	return m.Ability.Power
}

// HealNearbyMonsters 实现 TFeederAnt 的治疗光环。
func (m *TMonster) HealNearbyMonsters() bool {
	if m == nil || m.Ability == nil || m.Ability.Ability != AbilityHealer {
		return false
	}

	now := time.Now()
	if !m.AbilityTick.IsZero() && now.Sub(m.AbilityTick) < m.Ability.Interval {
		return false
	}

	gameMap := monsterMap(m)
	if gameMap == nil {
		return false
	}

	radius := m.abilityRange()
	for _, obj := range gameMap.GetMonsters() {
		other, ok := obj.(*TMonster)
		if !ok || other == nil || other == m || !other.Alive {
			continue
		}
		if other.HP >= other.MaxHP {
			continue
		}
		if Distance(m.X, m.Y, other.X, other.Y) > radius {
			continue
		}

		heal := m.abilityPower()
		other.AddHP(heal)
		m.AbilityTick = now
		m.broadcast(protocol.RM_MAGHEALING, uint16(heal), uint16(other.X), uint16(other.Y), nil)
		return true
	}

	return false
}

func (m *TMonster) electricAttack(target Actor) bool {
	dir := directionTo(m.X, m.Y, target.GetX(), target.GetY())
	m.Direction = byte(dir)

	m.broadcast(protocol.RM_LIGHTING, uint16(dir), uint16(m.X), uint16(m.Y), nil)

	damage := m.abilityPower()
	if damage <= 0 {
		return true
	}

	if player, ok := target.(*Player); ok && player != nil {
		if player.HasStatus(StatusLockSpell) {
			return true
		}
		if rand.Intn(20) < 10 {
			player.MakeStatus(StatusLockSpell, 1, 5)
		}
	}

	damageActor(m, target, damage)
	m.AbilityTick = time.Now()
	return true
}

func (m *TMonster) thunderBolt(target Actor) bool {
	m.broadcast(protocol.RM_LIGHTING, uint16(m.Direction), uint16(m.X), uint16(m.Y), nil)

	damage := m.abilityPower()
	if damage > 0 {
		damageActor(m, target, damage)
	}
	m.AbilityTick = time.Now()
	return true
}

func (m *TMonster) aroundAttack() bool {
	gameMap := monsterMap(m)
	if gameMap == nil {
		return false
	}

	radius := m.abilityRange()
	hit := false
	damage := m.abilityPower()

	for _, obj := range gameMap.GetPlayers() {
		player, ok := obj.(*Player)
		if !ok || player == nil || !player.Alive {
			continue
		}
		if Distance(m.X, m.Y, player.X, player.Y) > radius {
			continue
		}
		if damage > 0 {
			damageActor(m, player, damage)
		}
		hit = true
	}

	if hit {
		m.AbilityTick = time.Now()
		m.broadcast(protocol.RM_MAGICFIRE, 0, uint16(m.X), uint16(m.Y), nil)
	}
	return hit
}

func (m *TMonster) massAttack() bool {
	return m.aroundAttack()
}

func (m *TMonster) poisonAttack(target Actor) bool {
	player, ok := target.(*Player)
	if !ok || player == nil {
		return false
	}

	status := StatusPoisonDecHealth
	duration := 10
	if m.Ability != nil {
		if m.Ability.PoisonType != 0 {
			status = m.Ability.PoisonType
		}
		if m.Ability.PoisonTime > 0 {
			duration = m.Ability.PoisonTime
		}
	}

	player.MakeStatus(status, 1, duration)
	damageActor(m, player, m.abilityPower())
	m.AbilityTick = time.Now()
	return true
}

func (m *TMonster) earthQuake() bool {
	gameMap := monsterMap(m)
	if gameMap == nil {
		return false
	}

	radius := m.abilityRange()
	damage := m.abilityPower()
	hit := false

	for _, obj := range gameMap.GetPlayers() {
		player, ok := obj.(*Player)
		if !ok || player == nil || !player.Alive {
			continue
		}
		if Distance(m.X, m.Y, player.X, player.Y) > radius {
			continue
		}
		player.MakeStatus(StatusStone, 1, 3)
		if damage > 0 {
			damageActor(m, player, damage)
		}
		hit = true
	}

	if hit {
		m.AbilityTick = time.Now()
		m.broadcast(protocol.RM_MAGICFIRE, 0, uint16(m.X), uint16(m.Y), nil)
	}
	return hit
}

// ApplyMir3Ability 按怪物名称赋予 ObjMonMir3.pas 中的特殊能力。
func (m *TMonster) ApplyMir3Ability() bool {
	if m == nil {
		return false
	}

	name := strings.ToLower(m.Name)
	var ability *SpecialAbilityConfig

	switch name {
	case "feederant", "食蚁兽":
		ability = &SpecialAbilityConfig{Ability: AbilityHealer, Interval: 3 * time.Second, Range: 12, Chance: 100, Power: 30}
	case "shocktopus", "电鳗":
		ability = &SpecialAbilityConfig{Ability: AbilityElectric, Interval: 2 * time.Second, Range: 3, Chance: 60, Power: 35}
	case "marafin", "玛拉芬":
		ability = &SpecialAbilityConfig{Ability: AbilityAroundAttack, Interval: 3 * time.Second, Range: 2, Chance: 50, Power: 20}
	case "numamonk", "努马僧侣":
		ability = &SpecialAbilityConfig{Ability: AbilityThunderBolt, Interval: 2 * time.Second, Range: 5, Chance: 50, Power: 40}
	case "evilredmonk", "红魔僧":
		ability = &SpecialAbilityConfig{Ability: AbilityMassAttack, Interval: 3 * time.Second, Range: 2, Chance: 40, Power: 30}
	case "sandshark", "沙鲨":
		ability = &SpecialAbilityConfig{Ability: AbilityPoisonAttack, Interval: 3 * time.Second, Range: 2, Chance: 40, Power: 20, PoisonType: StatusPoisonDamageArmor, PoisonTime: 10}
	case "cursedcactuar", "诅咒仙人掌":
		ability = &SpecialAbilityConfig{Ability: AbilityThorns, Power: 15}
	case "deserthermit", "沙漠隐士":
		m.RangedAttack = true
		ability = &SpecialAbilityConfig{Ability: AbilityThunderBolt, Interval: 2 * time.Second, Range: 6, Chance: 50, Power: 35}
	case "evilemperor", "恶魔皇帝":
		ability = &SpecialAbilityConfig{Ability: AbilityEarthQuake, Interval: 5 * time.Second, Range: 4, Chance: 40, Power: 50}
	default:
		return false
	}

	m.Ability = ability
	return true
}

// ReflectDamage 实现 TCursedCactuar 的荆棘反伤。
func (m *TMonster) ReflectDamage(attacker Actor) int32 {
	if m == nil || m.Ability == nil || m.Ability.Ability != AbilityThorns || attacker == nil {
		return 0
	}
	if m.Ability.Power <= 0 {
		return 0
	}
	return m.Ability.Power
}

func damageActor(attacker Actor, target Actor, damage int32) {
	if attacker == nil || target == nil || !target.IsAlive() {
		return
	}

	if player, ok := target.(*Player); ok && player != nil {
		if reduction := player.DamageReduction(true); reduction > 0 {
			damage = damage * (100 - reduction) / 100
		}
	}

	if damage < 1 {
		damage = 1
	}

	target.AddHP(-damage)

	switch t := target.(type) {
	case *Player:
		t.BroadcastStruck(damage)
	case *TMonster:
		t.BroadcastStruck(damage)
	}
}

func monsterMap(m *TMonster) *gamemap.GameMap {
	if m == nil {
		return nil
	}
	return gamemap.GetMapManager().GetMap(m.MapName)
}
