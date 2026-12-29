package actor

import (
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func mapOfMonster(m *TMonster) *gamemap.GameMap {
	if m == nil || m.MapName == "" {
		return nil
	}
	return gamemap.GetMapManager().GetMap(m.MapName)
}

const (
	// DefaultSummonDuration 是未指定时长时召唤物的存活时间。
	DefaultSummonDuration = 5 * time.Minute
)

// MakeSummon 标记该怪物为召唤物，绑定主人并在到期后自动消失。
func (m *TMonster) MakeSummon(owner *Player, duration time.Duration) {
	if m == nil {
		return
	}
	if duration <= 0 {
		duration = DefaultSummonDuration
	}

	m.Master = owner
	if owner != nil {
		m.SummonOwnerID = owner.ID
		m.MapName = owner.MapName
	}
	m.SummonExpire = time.Now().Add(duration)
	m.IsSummon = true
}

// SummonExpired 判断召唤物是否已到期。
func (m *TMonster) SummonExpired(now time.Time) bool {
	if m == nil || !m.IsSummon || m.SummonExpire.IsZero() {
		return false
	}
	return !now.Before(m.SummonExpire)
}

// DismissSummons 移除指定玩家的全部召唤物，返回移除数量。
func DismissSummons(ownerID int32) int {
	if ownerID == 0 {
		return 0
	}

	manager := GetMonsterManager()
	removed := 0

	for _, mon := range manager.GetAllMonsters() {
		if mon == nil || !mon.IsSummon || mon.SummonOwnerID != ownerID {
			continue
		}
		if gm := mapOfMonster(mon); gm != nil {
			gm.DelMonster(mon.ID)
		}
		manager.DelMonster(mon.ID)
		removed++
	}

	return removed
}

// ProcessSummons 清理到期的召唤物，返回移除数量。
func ProcessSummons(now time.Time) int {
	manager := GetMonsterManager()
	removed := 0

	for _, mon := range manager.GetAllMonsters() {
		if mon == nil || !mon.SummonExpired(now) {
			continue
		}
		if gm := mapOfMonster(mon); gm != nil {
			gm.DelMonster(mon.ID)
		}
		manager.DelMonster(mon.ID)
		removed++
	}

	return removed
}
