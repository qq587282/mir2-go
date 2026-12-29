package actor

import (
	"time"
)

// StatusType 对应 Grobal2.pas 中的状态编号（POISON_* / STATE_*）。
type StatusType byte

const (
	StatusPoisonDecHealth   StatusType = 0
	StatusPoisonDamageArmor StatusType = 1
	StatusFreeze            StatusType = 2
	StatusLockSpell         StatusType = 3
	StatusDontMove          StatusType = 4
	StatusStone             StatusType = 5
	StatusSlowdown          StatusType = 6
	StatusRageDamageUp      StatusType = 7
	StatusTransparent       StatusType = 8
	StatusDefenceUp         StatusType = 9
	StatusMagDefenceUp      StatusType = 10
	StatusBubbleDefenceUp   StatusType = 11
	StatusProtectionField   StatusType = 12
	StatusBlind             StatusType = 13
	StatusChaos             StatusType = 14
	StatusMagicBoosterUp    StatusType = 15

	MaxStatusType = 16
)

func statusValid(status StatusType) bool {
	return int(status) >= 0 && int(status) < MaxStatusType
}

// MakeStatus 设置状态与剩余时间（秒），value 为状态强度。
func (p *Player) MakeStatus(status StatusType, value uint16, seconds int) {
	if p == nil || !statusValid(status) || seconds <= 0 {
		return
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	idx := int(status)
	p.StatusArrValue[idx] = value
	p.StatusTimeArr[idx] = uint32(seconds)
	if p.statusExpire == nil {
		p.statusExpire = make([]time.Time, MaxStatusType)
	}
	p.statusExpire[idx] = time.Now().Add(time.Duration(seconds) * time.Second)
}

// ClearStatus 立即清除状态。
func (p *Player) ClearStatus(status StatusType) {
	if p == nil || !statusValid(status) {
		return
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	idx := int(status)
	p.StatusArrValue[idx] = 0
	p.StatusTimeArr[idx] = 0
	if p.statusExpire != nil {
		p.statusExpire[idx] = time.Time{}
	}
}

// ClearAllStatus 清除全部状态。
func (p *Player) ClearAllStatus() {
	if p == nil {
		return
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	for i := 0; i < MaxStatusType; i++ {
		p.StatusArrValue[i] = 0
		p.StatusTimeArr[i] = 0
	}
	if p.statusExpire != nil {
		for i := range p.statusExpire {
			p.statusExpire[i] = time.Time{}
		}
	}
}

// HasStatus 判断状态是否生效。
func (p *Player) HasStatus(status StatusType) bool {
	if p == nil || !statusValid(status) {
		return false
	}
	return p.StatusArrValue[int(status)] > 0 && p.StatusTimeArr[int(status)] > 0
}

// StatusValue 返回状态强度。
func (p *Player) StatusValue(status StatusType) uint16 {
	if p == nil || !statusValid(status) {
		return 0
	}
	return p.StatusArrValue[int(status)]
}

// StatusRemain 返回状态剩余秒数。
func (p *Player) StatusRemain(status StatusType) int {
	if p == nil || !statusValid(status) {
		return 0
	}
	return int(p.StatusTimeArr[int(status)])
}

// ProcessStatus 按秒递减状态时间并清理过期状态。
func (p *Player) ProcessStatus() {
	if p == nil {
		return
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	now := time.Now()
	for i := 0; i < MaxStatusType; i++ {
		if p.StatusTimeArr[i] == 0 {
			continue
		}

		if p.statusExpire != nil && !p.statusExpire[i].IsZero() {
			remain := int(time.Until(p.statusExpire[i]).Seconds())
			if remain <= 0 {
				p.StatusTimeArr[i] = 0
				p.StatusArrValue[i] = 0
				continue
			}
			p.StatusTimeArr[i] = uint32(remain)
			continue
		}

		if now.IsZero() {
			continue
		}
		p.StatusTimeArr[i]--
		if p.StatusTimeArr[i] == 0 {
			p.StatusArrValue[i] = 0
		}
	}
}

// CanMove 判断是否可移动（冰冻、石僵、禁动）。
func (p *Player) CanMove() bool {
	if p == nil {
		return false
	}
	return !p.HasStatus(StatusFreeze) && !p.HasStatus(StatusStone) && !p.HasStatus(StatusDontMove)
}

// CanCast 判断是否可施法（冰冻、石僵、禁魔）。
func (p *Player) CanCast() bool {
	if p == nil {
		return false
	}
	return !p.HasStatus(StatusFreeze) && !p.HasStatus(StatusStone) && !p.HasStatus(StatusLockSpell)
}

// IsTransparent 判断是否处于隐身状态。
func (p *Player) IsTransparent() bool {
	return p != nil && p.HasStatus(StatusTransparent)
}

// DamageReduction 返回物理/魔法伤害减免百分比（0-100）。
func (p *Player) DamageReduction(magic bool) int32 {
	if p == nil {
		return 0
	}

	reduction := int32(0)
	if magic {
		if p.HasStatus(StatusMagDefenceUp) {
			reduction += int32(p.StatusValue(StatusMagDefenceUp))
		}
		if p.HasStatus(StatusBubbleDefenceUp) {
			reduction += int32(p.StatusValue(StatusBubbleDefenceUp))
		}
	} else {
		if p.HasStatus(StatusDefenceUp) {
			reduction += int32(p.StatusValue(StatusDefenceUp))
		}
		if p.HasStatus(StatusBubbleDefenceUp) {
			reduction += int32(p.StatusValue(StatusBubbleDefenceUp))
		}
	}

	if reduction > 100 {
		reduction = 100
	}
	if reduction < 0 {
		reduction = 0
	}
	return reduction
}

// DamageBonus 返回攻击力加成百分比。
func (p *Player) DamageBonus() int32 {
	if p == nil {
		return 0
	}
	if p.HasStatus(StatusRageDamageUp) {
		return int32(p.StatusValue(StatusRageDamageUp))
	}
	return 0
}
