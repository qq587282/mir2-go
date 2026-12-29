package skill

import (
	"math/rand"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

type CastContext struct {
	Caster    *actor.Player
	Magic     *TMagic
	MagicLv   uint8
	TargetX   int
	TargetY   int
	Target    actor.Actor
	SpellCost int32
	Power     int
}

// HasMagic reports whether the player knows the given magic id.
func HasMagic(p *actor.Player, magicID uint16) bool {
	if p == nil {
		return false
	}
	for _, m := range p.MagicList {
		if m != nil && m.MagIdx == magicID {
			return true
		}
	}
	return false
}

// GetMagicLevel returns the trained level (1-3) of the given magic.
func GetMagicLevel(p *actor.Player, magicID uint16) uint8 {
	if p == nil {
		return 1
	}
	for _, m := range p.MagicList {
		if m != nil && m.MagIdx == magicID {
			if m.Level == 0 {
				return 1
			}
			return m.Level
		}
	}
	return 1
}

// Cast performs a spell cast for the given player. It validates the magic,
// consumes MP and applies the effect. It returns false when the cast fails.
func (ms *MagicSystem) Cast(caster *actor.Player, magicID uint16, targetX, targetY int) bool {
	if caster == nil || !caster.IsAlive() {
		return false
	}

	magic := ms.GetMagic(magicID)
	if magic == nil {
		return false
	}

	if !HasMagic(caster, magicID) {
		return false
	}

	level := GetMagicLevel(caster, magicID)
	cost := int32(magic.Spell)
	if caster.MP < cost {
		return false
	}

	ctx := &CastContext{
		Caster:    caster,
		Magic:     magic,
		MagicLv:   level,
		TargetX:   targetX,
		TargetY:   targetY,
		SpellCost: cost,
		Power:     ms.CalcPower(magic, level),
	}
	ctx.Target = FindTargetAt(caster, targetX, targetY)

	caster.AddMP(-cost)
	ms.ApplyEffect(ctx)
	return true
}

// CalcPower computes the spell power for the given magic and level.
func (ms *MagicSystem) CalcPower(magic *TMagic, level uint8) int {
	if magic == nil {
		return 0
	}

	power := int(magic.Power)
	maxPower := int(magic.MaxPower)
	if maxPower > power {
		power += rand.Intn(maxPower - power + 1)
	}

	if level < 1 {
		level = 1
	}
	power = power * (int(level) + 1) / 2
	if power < 1 {
		power = 1
	}
	return power
}

// FindTargetAt finds the closest actor near the target tile.
func FindTargetAt(caster *actor.Player, x, y int) actor.Actor {
	if caster == nil {
		return nil
	}

	gm := gamemap.GetMapManager().GetMap(caster.MapName)
	if gm == nil {
		return nil
	}

	var nearest actor.Actor
	minDist := 2

	for _, obj := range gm.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || !mon.Alive {
			continue
		}
		dist := manhattan(mon.X, mon.Y, x, y)
		if dist <= 1 && dist < minDist {
			minDist = dist
			nearest = mon
		}
	}
	if nearest != nil {
		return nearest
	}

	for _, obj := range gm.GetPlayers() {
		p, ok := obj.(*actor.Player)
		if !ok || p == caster || !p.IsAlive() {
			continue
		}
		dist := manhattan(p.X, p.Y, x, y)
		if dist <= 1 && dist < minDist {
			minDist = dist
			nearest = p
		}
	}
	return nearest
}

func manhattan(x1, y1, x2, y2 int) int {
	dx := x1 - x2
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y2
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

// ApplyEffect dispatches the spell effect based on its id.
func (ms *MagicSystem) ApplyEffect(ctx *CastContext) {
	if ms.ApplyMagicByID(ctx) {
		return
	}

	switch ctx.Magic.MagicID {
	case protocol.SKILL_FIREBALL, protocol.SKILL_GREATFIREBALL,
		protocol.SKILL_FIREBOOM, protocol.SKILL_HELLFIRE,
		protocol.SKILL_SOULFIREBALL:
		ms.applySingleDamage(ctx)

	case protocol.SKILL_LIGHTNING, protocol.SKILL_THUNDERBOLT,
		protocol.SKILL_EARTHFIRE, protocol.SKILL_LIGHTFLOWER:
		ms.applySingleDamage(ctx)

	case protocol.SKILL_SNOWWIND, protocol.SKILL_BANWOL,
		protocol.SKILL_BLIZZARD, protocol.SKILL_FROSTCRUNCH:
		ms.applyAreaDamage(ctx, 2)

	case protocol.SKILL_HEALLING:
		ms.applyHeal(ctx)

	case protocol.SKILL_POISONING:
		ms.applyPoison(ctx)

	case protocol.SKILL_DEJIWONHO:
		ms.applySummonSkeleton(ctx)

	case protocol.SKILL_SPACEMOVE:
		ms.applyRandomMove(ctx)

	default:
		// Non-damaging / passive skills are accepted without further effect.
	}
}

func mapOf(mapName string) *gamemap.GameMap {
	if mapName == "" {
		return nil
	}
	return gamemap.GetMapManager().GetMap(mapName)
}

func distance(x1, y1, x2, y2 int) int {
	dx := absInt(x1 - x2)
	dy := absInt(y1 - y2)
	if dx > dy {
		return dx
	}
	return dy
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// pushAway 把目标沿远离来源的方向推 step 格。
func pushAway(gm *gamemap.GameMap, source *actor.Player, target actor.Actor, step int) {
	if gm == nil || source == nil || target == nil {
		return
	}

	dx := target.GetX() - source.X
	dy := target.GetY() - source.Y
	if dx > 0 {
		dx = 1
	} else if dx < 0 {
		dx = -1
	}
	if dy > 0 {
		dy = 1
	} else if dy < 0 {
		dy = -1
	}

	for i := 0; i < step; i++ {
		nx := target.GetX() + dx
		ny := target.GetY() + dy
		if !gm.CanWalk(nx, ny) {
			return
		}
		target.SetX(nx)
		target.SetY(ny)
	}
}

func (ms *MagicSystem) applySingleDamage(ctx *CastContext) {
	if ctx.Target == nil {
		return
	}
	ms.damageActor(ctx.Caster, ctx.Target, int32(ctx.Power))
}

func (ms *MagicSystem) applyAreaDamage(ctx *CastContext, radius int) {
	gm := gamemap.GetMapManager().GetMap(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for _, obj := range gm.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || !mon.Alive {
			continue
		}
		if manhattan(mon.X, mon.Y, ctx.TargetX, ctx.TargetY) <= radius {
			mon.StruckBy(ctx.Caster, int32(ctx.Power))
		}
	}
}

func (ms *MagicSystem) applyHeal(ctx *CastContext) {
	target := ctx.Target
	if target == nil {
		target = ctx.Caster
	}

	switch t := target.(type) {
	case *actor.Player:
		t.AddHP(int32(ctx.Power))
	}
}

func (ms *MagicSystem) applyPoison(ctx *CastContext) {
	if ctx.Target == nil {
		return
	}

	switch t := ctx.Target.(type) {
	case *actor.TMonster:
		t.Poisoned = true
		t.PoisonDamage = int32(ctx.Power) / 4
		t.StruckBy(ctx.Caster, int32(ctx.Power)/2)
	case *actor.Player:
		t.Poisoned = true
		t.Status |= protocol.POISON_DECHEALTH
		t.AddHP(-int32(ctx.Power) / 4)
	}
}

func (ms *MagicSystem) applySummonSkeleton(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	monster := actor.NewMonsterFromTemplate("骷髅")
	if monster == nil {
		monster = actor.NewMonster(0, "变异骷髅", 47)
	}

	monster.MapName = ctx.Caster.MapName
	monster.X = ctx.Caster.X
	monster.Y = ctx.Caster.Y
	monster.HomeX = ctx.Caster.X
	monster.HomeY = ctx.Caster.Y
	monster.HP = 100
	monster.MaxHP = 100
	monster.DC = 5
	monster.MaxDC = 10

	monster.MakeSummon(ctx.Caster, 10*time.Minute)

	actor.GetMonsterManager().AddMonster(monster)
	if gm := gamemap.GetMapManager().GetMap(ctx.Caster.MapName); gm != nil {
		gm.AddMonster(monster)
	}
	monster.BroadcastAppear()
}

func (ms *MagicSystem) applyRandomMove(ctx *CastContext) {
	gm := gamemap.GetMapManager().GetMap(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for i := 0; i < 10; i++ {
		nx := ctx.Caster.X + rand.Intn(9) - 4
		ny := ctx.Caster.Y + rand.Intn(9) - 4
		if gm.CanWalk(nx, ny) {
			ctx.Caster.X = nx
			ctx.Caster.Y = ny
			return
		}
	}
}

func (ms *MagicSystem) damageActor(caster *actor.Player, target actor.Actor, damage int32) {
	if damage < 1 {
		damage = 1
	}

	switch t := target.(type) {
	case *actor.TMonster:
		t.StruckBy(caster, damage)
	case *actor.Player:
		t.AddHP(-damage)
		t.BroadcastStruck(damage)
		if t.GetHP() <= 0 {
			t.Die(caster)
		}
	}
}
