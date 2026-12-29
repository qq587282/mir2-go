package skill

import (
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/protocol"
)

// ApplyMagicByID 按 MagicID 派发技能特效，覆盖 Magic.pas 中的常见技能。
// 返回 true 表示该技能已由专用逻辑处理。
func (ms *MagicSystem) ApplyMagicByID(ctx *CastContext) bool {
	if ctx == nil || ctx.Magic == nil {
		return false
	}

	switch ctx.Magic.MagicID {
	case protocol.SKILL_SOULSHIELD, protocol.SKILL_AEGISSHIELD, protocol.SKILL_PROTECTIONFIELD:
		ms.applyBubbleShield(ctx)
	case protocol.SKILL_HOLYSHIELD:
		ms.applyHolyShield(ctx)
	case protocol.SKILL_CLOAK, protocol.SKILL_BIGCLOAK, protocol.SKILL_STEALTH, protocol.SKILL_DARKBODY:
		ms.applyHide(ctx)
	case protocol.SKILL_REPULSION, protocol.SKILL_ENERGYREPULSOR:
		ms.applyRepulsion(ctx)
	case protocol.SKILL_MOOTEBO, protocol.SKILL_CRASH:
		ms.applyCharge(ctx)
	case protocol.SKILL_LIONROAR:
		ms.applyLionRoar(ctx)
	case protocol.SKILL_BIGHEALLING:
		ms.applyGroupHeal(ctx)
	case protocol.SKILL_SKELLETON, protocol.SKILL_SINSU, protocol.SKILL_SUMMONHOLYDEVA:
		ms.applySummon(ctx)
	case protocol.SKILL_RAGE, protocol.SKILL_MAGICBOOSTER, protocol.SKILL_ULTIMATEENHANCER:
		ms.applyBuff(ctx)
	case protocol.SKILL_SHOWHP:
		ms.applyShowHP(ctx)
	case protocol.SKILL_FIREBURST, protocol.SKILL_SUPERFIRECROSS, protocol.SKILL_GROUPFIREBALL,
		protocol.SKILL_GROUPFIREBALL2, protocol.SKILL_MASSSOULFIREBALL:
		ms.applyAreaDamage(ctx, 3)
	case protocol.SKILL_METEORSTRIKE:
		// 流星火雨：延迟 600ms 落地，范围 2 格
		ms.ScheduleArea(time.Now(), ctx.Caster, ctx.TargetX, ctx.TargetY, 2, int32(ctx.Power), 600*time.Millisecond, protocol.RM_MAGICFIRE)
	case protocol.SKILL_FLAMEFIELD:
		// 火域：延迟 400ms 生效，范围 2 格
		ms.ScheduleArea(time.Now(), ctx.Caster, ctx.TargetX, ctx.TargetY, 2, int32(ctx.Power), 400*time.Millisecond, protocol.RM_MAGICFIRE)
	case protocol.SKILL_ICETHRUST, protocol.SKILL_REDSTRIKE, protocol.SKILL_KTZSWORD,
		protocol.SKILL_MABE, protocol.SKILL_FENGPO:
		ms.applySingleDamage(ctx)
		if ctx.Target != nil {
			if target, ok := ctx.Target.(*actor.Player); ok {
				target.MakeStatus(actor.StatusSlowdown, 1, 5)
			}
		}
	case protocol.SKILL_VAMP:
		ms.applyVamp(ctx)
	case protocol.SKILL_MIRRORING:
		if ctx.Caster != nil {
			ctx.Caster.MakeStatus(actor.StatusProtectionField, 30, 30)
		}
	case protocol.SKILL_CURSE, protocol.SKILL_GRANDCURSE:
		ms.applyCurse(ctx)
	case protocol.SKILL_PURIFICATION:
		if ctx.Caster != nil {
			ctx.Caster.ClearAllStatus()
		}
	case protocol.SKILL_REINCARNATION:
		ms.applyReincarnation(ctx)
	case protocol.SKILL_SPACELOCK:
		ms.applySpaceLock(ctx)
	case protocol.SKILL_RECALLMOB:
		ms.applyRecallMob(ctx)
	default:
		return false
	}

	return true
}

func (ms *MagicSystem) applyBubbleShield(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}
	value := uint16(30 + 10*int(ctx.MagicLv))
	ctx.Caster.MakeStatus(actor.StatusBubbleDefenceUp, value, 120)
}

func (ms *MagicSystem) applyHolyShield(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}
	value := uint16(20 + 5*int(ctx.MagicLv))
	ctx.Caster.MakeStatus(actor.StatusMagDefenceUp, value, 120)
}

func (ms *MagicSystem) applyHide(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}
	ctx.Caster.MakeStatus(actor.StatusTransparent, 1, 60)
}

// applyRepulsion 实现抗拒火环：把周围目标推开并造成少量伤害。
func (ms *MagicSystem) applyRepulsion(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	damage := int32(ctx.Power) / 2
	for _, obj := range gm.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || target == ctx.Caster || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 2 {
			continue
		}
		pushAway(gm, ctx.Caster, target, 2)
		if damage > 0 {
			ms.damageActor(ctx.Caster, target, damage)
		}
	}

	for _, obj := range gm.GetMonsters() {
		target, ok := obj.(*actor.TMonster)
		if !ok || target == nil || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 2 {
			continue
		}
		pushAway(gm, ctx.Caster, target, 2)
		if damage > 0 {
			target.StruckBy(ctx.Caster, damage)
		}
	}
}

// applyCharge 实现野蛮冲撞：移动到目标身边并造成伤害。
func (ms *MagicSystem) applyCharge(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	target := ctx.Target
	if target == nil || !target.IsAlive() {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	dx := target.GetX() - ctx.Caster.X
	dy := target.GetY() - ctx.Caster.Y
	if absInt(dx) > 0 {
		dx = dx / absInt(dx)
	}
	if absInt(dy) > 0 {
		dy = dy / absInt(dy)
	}

	nx := target.GetX() - dx
	ny := target.GetY() - dy
	if gm.CanWalk(nx, ny) {
		ctx.Caster.X = nx
		ctx.Caster.Y = ny
	}

	ms.damageActor(ctx.Caster, target, int32(ctx.Power))
}

func (ms *MagicSystem) applyLionRoar(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for _, obj := range gm.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || target == ctx.Caster || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 3 {
			continue
		}
		target.MakeStatus(actor.StatusStone, 1, 2)
	}

	for _, obj := range gm.GetMonsters() {
		target, ok := obj.(*actor.TMonster)
		if !ok || target == nil || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 3 {
			continue
		}
		target.StruckBy(ctx.Caster, int32(ctx.Power)/2)
	}
}

func (ms *MagicSystem) applyGroupHeal(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for _, obj := range gm.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 3 {
			continue
		}
		target.AddHP(int32(ctx.Power))
	}
}

func (ms *MagicSystem) applySummon(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	name := "骷髅"
	switch ctx.Magic.MagicID {
	case protocol.SKILL_SINSU:
		name = "虎卫"
	case protocol.SKILL_SUMMONHOLYDEVA:
		name = "月灵"
	}

	ms.spawnSummon(ctx.Caster, name)
}

func (ms *MagicSystem) applyBuff(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	switch ctx.Magic.MagicID {
	case protocol.SKILL_RAGE:
		ctx.Caster.MakeStatus(actor.StatusRageDamageUp, uint16(10+5*int(ctx.MagicLv)), 60)
	case protocol.SKILL_MAGICBOOSTER:
		ctx.Caster.MakeStatus(actor.StatusMagicBoosterUp, uint16(10+5*int(ctx.MagicLv)), 60)
	case protocol.SKILL_ULTIMATEENHANCER:
		ctx.Caster.MakeStatus(actor.StatusDefenceUp, uint16(10+5*int(ctx.MagicLv)), 60)
		ctx.Caster.MakeStatus(actor.StatusMagDefenceUp, uint16(10+5*int(ctx.MagicLv)), 60)
	}
}

func (ms *MagicSystem) applyShowHP(ctx *CastContext) {
	if ctx.Target == nil {
		return
	}
	// 显示血量由客户端根据状态处理，这里只给出一个治疗/标记提示
	switch t := ctx.Target.(type) {
	case *actor.TMonster:
		t.BroadcastStruck(0)
	}
}

// applyVamp 实现吸血术：造成伤害并按比例回复自身生命。
func (ms *MagicSystem) applyVamp(ctx *CastContext) {
	if ctx.Target == nil {
		return
	}

	damage := int32(ctx.Power)
	before := int32(0)
	switch t := ctx.Target.(type) {
	case *actor.TMonster:
		before = t.HP
	case *actor.Player:
		before = t.HP
	}

	ms.damageActor(ctx.Caster, ctx.Target, damage)

	after := int32(0)
	switch t := ctx.Target.(type) {
	case *actor.TMonster:
		after = t.HP
	case *actor.Player:
		after = t.HP
	}

	leeched := before - after
	if leeched > 0 && ctx.Caster != nil {
		ctx.Caster.AddHP(leeched / 2)
	}
}

// applyCurse 给目标附加混乱/失明减益。
func (ms *MagicSystem) applyCurse(ctx *CastContext) {
	if ctx.Target == nil {
		return
	}

	if target, ok := ctx.Target.(*actor.Player); ok {
		target.MakeStatus(actor.StatusChaos, 1, 15)
		target.MakeStatus(actor.StatusBlind, 1, 15)
	}

	ms.damageActor(ctx.Caster, ctx.Target, int32(ctx.Power)/2)
}

// applyReincarnation 实现复活术：复活并恢复一半生命。
func (ms *MagicSystem) applyReincarnation(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	target := ctx.Target
	if target == nil {
		target = ctx.Caster
	}

	if player, ok := target.(*actor.Player); ok {
		player.Alive = true
		player.HP = player.MaxHP / 2
		if player.HP < 1 {
			player.HP = 1
		}
		player.ClearAllStatus()
	}
}

// applySpaceLock 实现空间锁定：范围内玩家禁动。
func (ms *MagicSystem) applySpaceLock(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for _, obj := range gm.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || target == ctx.Caster || !target.Alive {
			continue
		}
		if distance(ctx.Caster.X, ctx.Caster.Y, target.X, target.Y) > 2 {
			continue
		}
		target.MakeStatus(actor.StatusDontMove, 1, 3)
	}
}

// applyRecallMob 把施法者的召唤物召回身边。
func (ms *MagicSystem) applyRecallMob(ctx *CastContext) {
	if ctx.Caster == nil {
		return
	}

	gm := mapOf(ctx.Caster.MapName)
	if gm == nil {
		return
	}

	for _, obj := range gm.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || mon == nil || !mon.Alive || !mon.IsSummon {
			continue
		}
		if mon.SummonOwnerID != ctx.Caster.ID {
			continue
		}
		if gm.CanWalk(ctx.Caster.X, ctx.Caster.Y) {
			mon.X = ctx.Caster.X
			mon.Y = ctx.Caster.Y
			mon.BroadcastAppear()
		}
	}
}

func (ms *MagicSystem) spawnSummon(caster *actor.Player, name string) {
	monster := actor.NewMonsterFromTemplate(name)
	if monster == nil {
		monster = actor.NewMonster(0, name, 47)
	}

	monster.MapName = caster.MapName
	monster.X = caster.X
	monster.Y = caster.Y
	monster.HomeX = caster.X
	monster.HomeY = caster.Y
	if monster.MaxHP <= 0 {
		monster.MaxHP = 100
	}
	monster.HP = monster.MaxHP
	if monster.DC <= 0 {
		monster.DC = 5
		monster.MaxDC = 10
	}

	monster.MakeSummon(caster, 5*time.Minute)

	actor.GetMonsterManager().AddMonster(monster)
	if gm := mapOf(caster.MapName); gm != nil {
		gm.AddMonster(monster)
	}
	monster.BroadcastAppear()
}
