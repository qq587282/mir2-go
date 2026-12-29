package skill

import (
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

// PendingArea 表示延迟生效的范围伤害（如流星火雨、火域）。
type PendingArea struct {
	At          time.Time
	MapName     string
	X, Y        int
	Radius      int
	CasterID    int32
	Power       int32
	BroadcastID uint16
}

// ScheduleArea 安排一个延迟生效的范围伤害。
func (ms *MagicSystem) ScheduleArea(now time.Time, caster *actor.Player, x, y, radius int, power int32, delay time.Duration, broadcastID uint16) {
	if ms == nil || caster == nil {
		return
	}

	ms.pendingMu.Lock()
	defer ms.pendingMu.Unlock()

	ms.pending = append(ms.pending, PendingArea{
		At:          now.Add(delay),
		MapName:     caster.MapName,
		X:           x,
		Y:           y,
		Radius:      radius,
		CasterID:    caster.ID,
		Power:       power,
		BroadcastID: broadcastID,
	})
}

// PendingCount 返回当前等待生效的范围效果数量（测试使用）。
func (ms *MagicSystem) PendingCount() int {
	if ms == nil {
		return 0
	}
	ms.pendingMu.Lock()
	defer ms.pendingMu.Unlock()
	return len(ms.pending)
}

// ProcessPending 结算所有到期的范围效果。
func (ms *MagicSystem) ProcessPending(now time.Time) {
	if ms == nil {
		return
	}

	ms.pendingMu.Lock()
	due := make([]PendingArea, 0, len(ms.pending))
	remaining := make([]PendingArea, 0, len(ms.pending))
	for _, area := range ms.pending {
		if !now.Before(area.At) {
			due = append(due, area)
			continue
		}
		remaining = append(remaining, area)
	}
	ms.pending = remaining
	ms.pendingMu.Unlock()

	for _, area := range due {
		ms.applyPendingArea(area)
	}
}

func (ms *MagicSystem) applyPendingArea(area PendingArea) {
	gm := gamemap.GetMapManager().GetMap(area.MapName)
	if gm == nil {
		return
	}

	caster := actor.GetPlayerManager().GetPlayer(area.CasterID)
	if caster == nil {
		return
	}

	if area.BroadcastID != 0 {
		msg := &protocol.TDefaultMessage{
			Ident: area.BroadcastID,
			Param: uint16(area.X),
			Tag:   uint16(area.Y),
		}
		data := msg.Pack()
		if actor.SendPacketToMap != nil {
			actor.SendPacketToMap(area.MapName, area.X, area.Y, 8, data)
		}
	}

	for _, obj := range gm.GetMonsters() {
		mon, ok := obj.(*actor.TMonster)
		if !ok || mon == nil || !mon.Alive {
			continue
		}
		if distance(mon.X, mon.Y, area.X, area.Y) <= area.Radius {
			mon.StruckBy(caster, area.Power)
		}
	}

	for _, obj := range gm.GetPlayers() {
		target, ok := obj.(*actor.Player)
		if !ok || target == nil || target == caster || !target.Alive {
			continue
		}
		if distance(target.X, target.Y, area.X, area.Y) > area.Radius {
			continue
		}
		damage := area.Power
		if reduction := target.DamageReduction(true); reduction > 0 {
			damage = damage * (100 - reduction) / 100
		}
		if damage < 1 {
			damage = 1
		}
		target.AddHP(-damage)
		target.BroadcastStruck(damage)
		if target.GetHP() <= 0 {
			target.Die(caster)
		}
	}
}

// 保证结构体字段的零值可用。
var _ = sync.Mutex{}
