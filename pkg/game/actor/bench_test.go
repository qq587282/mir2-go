package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func BenchmarkMonsterThink(b *testing.B) {
	m, err := gamemap.GetMapManager().LoadMap("941", "")
	if err != nil {
		b.Fatalf("load map: %v", err)
	}

	mon := NewMonster(9701, "bench", 1)
	mon.MapName = "941"
	mon.X, mon.Y = 10, 10
	mon.ViewRange = 8
	mon.Alive = true
	m.AddMonster(mon)
	b.Cleanup(func() { m.DelMonster(mon.ID) })

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		mon.Think()
	}
}

func BenchmarkPlayerStatusTick(b *testing.B) {
	player := NewPlayer(9702, "status")
	player.MakeStatus(StatusDefenceUp, 50, 300)
	player.MakeStatus(StatusTransparent, 1, 300)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		player.ProcessStatus()
	}
}

func BenchmarkPlayerRecalculateAbility(b *testing.B) {
	player := NewPlayer(9703, "ability")
	player.Level = 30

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		player.RecalculateAbility()
	}
}

func BenchmarkDistance(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Distance(10, 10, 20, 25)
	}
}

func BenchmarkMonsterSearchTarget(b *testing.B) {
	m, err := gamemap.GetMapManager().LoadMap("942", "")
	if err != nil {
		b.Fatalf("load map: %v", err)
	}

	for i := 0; i < 20; i++ {
		p := NewPlayer(int32(9800+i), "player")
		p.MapName = "942"
		p.X, p.Y = 10+i, 10
		m.AddPlayer(p)
	}

	mon := NewMonster(9704, "bench", 1)
	mon.MapName = "942"
	mon.X, mon.Y = 10, 12
	mon.ViewRange = 10
	m.AddMonster(mon)

	b.Cleanup(func() {
		m.DelMonster(mon.ID)
		for i := 0; i < 20; i++ {
			m.DelPlayer(int32(9800 + i))
		}
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = mon.SearchTarget()
	}
	_ = time.Now()
}
