package main

import (
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

// meleeSkill 描述一个近战技能的耗蓝、伤害倍率与攻击范围。
type meleeSkill struct {
	MagicID   uint16
	MagicName string
	MPCost    int32
	PowerMul  float64
	// Range 为 1 时只攻击正前方一格，2 表示直线两格（刺杀剑术），
	// 0 表示攻击周围所有方向（半月弯刀）。
	Range int
	// Wide 为 true 时攻击周围所有相邻目标。
	Wide bool
}

var meleeSkills = map[uint16]meleeSkill{
	protocol.CM_HEAVYHIT: {MagicID: 0, MagicName: "重击", MPCost: 0, PowerMul: 1.5, Range: 1},
	protocol.CM_BIGHIT:   {MagicID: 0, MagicName: "坚强击", MPCost: 0, PowerMul: 1.2, Range: 1},
	protocol.CM_POWERHIT: {MagicID: protocol.SKILL_FENCING, MagicName: "攻杀剑术", MPCost: 0, PowerMul: 1.5, Range: 1},
	protocol.CM_LONGHIT:  {MagicID: protocol.SKILL_SLAYING, MagicName: "刺杀剑术", MPCost: 25, PowerMul: 1.6, Range: 2},
	protocol.CM_WIDEHIT:  {MagicID: protocol.SKILL_CROSSHALFMOON, MagicName: "半月弯刀", MPCost: 30, PowerMul: 1.3, Wide: true},
	protocol.CM_FIREHIT:  {MagicID: protocol.SKILL_FIRESWORD, MagicName: "烈火剑法", MPCost: 45, PowerMul: 2.0, Range: 1},
	protocol.CM_TWINHIT:  {MagicID: protocol.SKILL_TWINDRAKEBLADE, MagicName: "双龙斩", MPCost: 46, PowerMul: 1.8, Range: 1},
	protocol.CM_CRSHIT:   {MagicID: protocol.SKILL_CROSSHALFMOON, MagicName: "交叉斩", MPCost: 30, PowerMul: 1.4, Wide: true},
}

// castMeleeSkill 校验耗蓝并返回技能配置，未学会或魔法不足时返回 false。
func castMeleeSkill(player *actor.Player, ident uint16) (meleeSkill, bool) {
	skill, ok := meleeSkills[ident]
	if !ok || player == nil {
		return meleeSkill{}, false
	}

	if skill.MPCost > 0 {
		if player.MagicList != nil && skill.MagicID != 0 && !hasPlayerMagic(player, skill.MagicID) {
			return meleeSkill{}, false
		}
		if player.MP < skill.MPCost {
			return meleeSkill{}, false
		}
		player.AddMP(-skill.MPCost)
	}

	return skill, true
}

func hasPlayerMagic(player *actor.Player, magicID uint16) bool {
	for _, m := range player.MagicList {
		if m != nil && m.MagIdx == magicID {
			return true
		}
	}
	return false
}

// meleeDamage 按技能倍率计算伤害。
func meleeDamage(player *actor.Player, skill meleeSkill) int32 {
	if player == nil {
		return 0
	}

	base := player.AddAbility.DC/2 + player.Level/5 + 1
	if base < 1 {
		base = 1
	}

	damage := int32(float64(base) * skill.PowerMul)
	if bonus := player.DamageBonus(); bonus > 0 {
		damage = damage * (100 + bonus) / 100
	}
	if damage < 1 {
		damage = 1
	}
	return damage
}

// attackMeleeSkill 处理近战技能的伤害结算，返回是否成功。
func attackMeleeSkill(player *actor.Player, ident uint16, targetParam uint16) bool {
	skill, ok := castMeleeSkill(player, ident)
	if !ok {
		return false
	}

	damage := meleeDamage(player, skill)

	switch {
	case skill.Wide:
		attackAdjacent(player, damage)
	case skill.Range >= 2:
		if !attackLine(player, int32(targetParam), damage, skill.Range) {
			return false
		}
	default:
		if !damageTarget(player, int32(targetParam), damage) {
			return false
		}
	}

	return true
}

func damageTarget(player *actor.Player, targetID int32, damage int32) bool {
	if target := findActorAnywhere(player.MapName, targetID); target != nil {
		switch t := target.(type) {
		case *actor.TMonster:
			if t.Alive {
				t.StruckBy(player, damage)
				return true
			}
		case *actor.Player:
			if t != player && t.Alive {
				if reduction := t.DamageReduction(false); reduction > 0 {
					damage = damage * (100 - reduction) / 100
				}
				if damage < 1 {
					damage = 1
				}
				t.AddHP(-damage)
				t.BroadcastStruck(damage)
				if t.GetHP() <= 0 {
					killedPlayer(player, t)
				}
				return true
			}
		}
	}

	return false
}

// findActorAnywhere 先在怪物管理器/玩家管理器中查找，再回退到地图对象。
func findActorAnywhere(mapName string, id int32) actor.Actor {
	if mon := actor.GetMonsterManager().GetMonster(id); mon != nil {
		return mon
	}
	if p := getPlayerByID(id); p != nil {
		return p
	}

	m := getMap(mapName)
	if m == nil {
		return nil
	}

	for _, obj := range m.GetMonsters() {
		if mon, ok := obj.(*actor.TMonster); ok && mon != nil && mon.ID == id {
			return mon
		}
	}
	for _, obj := range m.GetPlayers() {
		if p, ok := obj.(*actor.Player); ok && p != nil && p.ID == id {
			return p
		}
	}
	return nil
}

// findActorAt 查找指定地图坐标上的角色（玩家/英雄/怪物）。
func findActorAt(mapName string, x, y int) actor.Actor {
	m := getMap(mapName)
	if m == nil {
		return nil
	}
	for _, obj := range m.GetPlayers() {
		if p, ok := obj.(*actor.Player); ok && p != nil && p.X == x && p.Y == y {
			return p
		}
	}
	for _, obj := range m.GetHeroes() {
		if h, ok := obj.(*actor.Hero); ok && h != nil && h.X == x && h.Y == y {
			return h
		}
	}
	for _, obj := range m.GetMonsters() {
		if mon, ok := obj.(*actor.TMonster); ok && mon != nil && mon.X == x && mon.Y == y {
			return mon
		}
	}
	return nil
}

// getPlayerByID 在全局 PlayerMgr 未初始化时回退到 actor 包的管理器。
func getPlayerByID(id int32) *actor.Player {
	if PlayerMgr != nil {
		return PlayerMgr.GetPlayer(id)
	}
	return actor.GetPlayerManager().GetPlayer(id)
}

// attackAdjacent 攻击周围 8 个方向的目标。
func attackAdjacent(player *actor.Player, damage int32) {
	m := getMap(player.MapName)
	if m == nil {
		return
	}

	for _, obj := range m.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || mon == nil || !mon.Alive {
			continue
		}
		if distanceChebyshev(player.X, player.Y, mon.X, mon.Y) <= 1 {
			mon.StruckBy(player, damage)
		}
	}

	for _, obj := range m.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || target == player || !target.Alive {
			continue
		}
		if distanceChebyshev(player.X, player.Y, target.X, target.Y) <= 1 {
			target.AddHP(-damage)
			target.BroadcastStruck(damage)
			if target.GetHP() <= 0 {
				killedPlayer(player, target)
			}
		}
	}
}

// attackLine 处理刺杀剑术这类直线攻击：命中目标及其身后一格。
func attackLine(player *actor.Player, targetID int32, damage int32, length int) bool {
	if !damageTarget(player, targetID, damage) {
		return false
	}

	target := findActorAnywhere(player.MapName, targetID)
	if target == nil {
		return true
	}

	dx := target.GetX() - player.X
	dy := target.GetY() - player.Y
	if abs(dx) > 0 {
		dx = dx / abs(dx)
	}
	if abs(dy) > 0 {
		dy = dy / abs(dy)
	}

	for step := 2; step <= length; step++ {
		x := target.GetX() + dx
		y := target.GetY() + dy
		if m := getMap(player.MapName); m != nil {
			if !m.CanWalk(x, y) {
				break
			}
		}
		if !damageAt(player, x, y, damage) {
			break
		}
	}

	return true
}

func damageAt(player *actor.Player, x, y int, damage int32) bool {
	m := getMap(player.MapName)
	if m == nil {
		return false
	}

	for _, obj := range m.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if ok && mon != nil && mon.Alive && mon.X == x && mon.Y == y {
			mon.StruckBy(player, damage)
			return true
		}
	}

	for _, obj := range m.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if ok && target != nil && target != player && target.Alive && target.X == x && target.Y == y {
			target.AddHP(-damage)
			target.BroadcastStruck(damage)
			return true
		}
	}

	return false
}

func findActorByID(id int32) actor.Actor {
	if mon := actor.GetMonsterManager().GetMonster(id); mon != nil {
		return mon
	}
	if p := PlayerMgr.GetPlayer(id); p != nil {
		return p
	}
	return nil
}

func distanceChebyshev(x1, y1, x2, y2 int) int {
	dx := abs(x1 - x2)
	dy := abs(y1 - y2)
	if dx > dy {
		return dx
	}
	return dy
}
