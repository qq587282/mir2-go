package game

import (
	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

// SpawnCastleDefenders 把城堡守卫与弓箭手作为怪物放入王宫地图。
func (d *CastleDefense) SpawnCastleDefenders() int {
	if d == nil || d.Castle == nil || d.Castle.Palace == nil {
		return 0
	}

	palace := d.Castle.Palace
	if palace.MapName == "" {
		return 0
	}

	spawned := 0
	nextID := int32(800000 + d.Castle.CastleID*1000)

	spawn := func(unit *DefenseUnit, race byte, appr uint16, hp int32, viewRange int) {
		if unit == nil {
			return
		}

		nextID++
		mon := actor.NewMonster(nextID, unit.Name, appr)
		mon.MapName = palace.MapName
		mon.X = unit.X
		mon.Y = unit.Y
		mon.HomeX = unit.X
		mon.HomeY = unit.Y
		mon.HP = hp
		mon.MaxHP = hp
		mon.ViewRange = viewRange
		mon.AttackRange = 1
		mon.RaceServer = race
		mon.AIMode = actor.AI_MODE_GUARD
		mon.DC = 10
		mon.MaxDC = 10
		mon.Exp = 50
		mon.Alive = true

		actor.GetMonsterManager().AddMonster(mon)
		if gameMap := gamemap.GetMapManager().GetMap(palace.MapName); gameMap != nil {
			gameMap.AddMonster(mon)
		}
		d.defenderIDs = append(d.defenderIDs, mon.ID)
		spawned++
	}

	for _, guard := range d.Guards {
		spawn(guard, protocol.RC_GUARD, 0, 800, 8)
	}
	for _, archer := range d.Archers {
		spawn(archer, protocol.RC_ARCHERGUARD, 0, 400, 10)
	}

	return spawned
}

// DespawnCastleDefenders 移除当前城堡的守卫与弓箭手。
func (d *CastleDefense) DespawnCastleDefenders() int {
	if d == nil || d.Castle == nil {
		return 0
	}

	removed := 0
	for _, id := range d.defenderIDs {
		if mon := actor.GetMonsterManager().GetMonster(id); mon != nil {
			if gameMap := gamemap.GetMapManager().GetMap(mon.MapName); gameMap != nil {
				gameMap.DelMonster(mon.ID)
			}
			actor.GetMonsterManager().DelMonster(mon.ID)
			removed++
		}
	}
	d.defenderIDs = nil

	return removed
}
