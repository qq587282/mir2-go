package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestMakeAndClearStatus(t *testing.T) {
	p := NewPlayer(8401, "status")

	p.MakeStatus(StatusDefenceUp, 50, 10)
	if !p.HasStatus(StatusDefenceUp) {
		t.Fatal("status should be active")
	}
	if p.StatusValue(StatusDefenceUp) != 50 {
		t.Fatalf("unexpected value: %d", p.StatusValue(StatusDefenceUp))
	}
	if p.StatusRemain(StatusDefenceUp) != 10 {
		t.Fatalf("unexpected remain: %d", p.StatusRemain(StatusDefenceUp))
	}

	p.ClearStatus(StatusDefenceUp)
	if p.HasStatus(StatusDefenceUp) {
		t.Fatal("status should be cleared")
	}
}

func TestMakeStatusRejectsInvalid(t *testing.T) {
	p := NewPlayer(8402, "status")

	p.MakeStatus(StatusType(99), 10, 10)
	if p.HasStatus(StatusType(99)) {
		t.Fatal("invalid status should be ignored")
	}

	p.MakeStatus(StatusDefenceUp, 10, 0)
	if p.HasStatus(StatusDefenceUp) {
		t.Fatal("zero duration should be ignored")
	}
}

func TestStatusExpire(t *testing.T) {
	p := NewPlayer(8403, "status")

	p.MakeStatus(StatusFreeze, 1, 1)
	if !p.HasStatus(StatusFreeze) {
		t.Fatal("status should be active")
	}

	time.Sleep(1100 * time.Millisecond)
	p.ProcessStatus()

	if p.HasStatus(StatusFreeze) {
		t.Fatalf("status should expire, remain=%d", p.StatusRemain(StatusFreeze))
	}
}

func TestCanMoveAndCast(t *testing.T) {
	p := NewPlayer(8404, "status")

	if !p.CanMove() || !p.CanCast() {
		t.Fatal("player should move and cast by default")
	}

	p.MakeStatus(StatusFreeze, 1, 5)
	if p.CanMove() || p.CanCast() {
		t.Fatal("frozen player should not move or cast")
	}

	p.ClearStatus(StatusFreeze)
	p.MakeStatus(StatusLockSpell, 1, 5)
	if !p.CanMove() {
		t.Fatal("locked spell should still allow movement")
	}
	if p.CanCast() {
		t.Fatal("locked spell should block casting")
	}

	p.ClearStatus(StatusLockSpell)
	p.MakeStatus(StatusDontMove, 1, 5)
	if p.CanMove() {
		t.Fatal("dont move should block movement")
	}
}

func TestDamageReduction(t *testing.T) {
	p := NewPlayer(8405, "status")

	if p.DamageReduction(false) != 0 || p.DamageReduction(true) != 0 {
		t.Fatal("no reduction by default")
	}

	p.MakeStatus(StatusDefenceUp, 30, 10)
	if got := p.DamageReduction(false); got != 30 {
		t.Fatalf("expected 30 physical reduction, got %d", got)
	}
	if got := p.DamageReduction(true); got != 0 {
		t.Fatalf("expected 0 magic reduction, got %d", got)
	}

	p.MakeStatus(StatusBubbleDefenceUp, 20, 10)
	if got := p.DamageReduction(false); got != 50 {
		t.Fatalf("expected 50 physical reduction, got %d", got)
	}
	if got := p.DamageReduction(true); got != 20 {
		t.Fatalf("expected 20 magic reduction, got %d", got)
	}

	p.MakeStatus(StatusMagDefenceUp, 90, 10)
	if got := p.DamageReduction(true); got != 100 {
		t.Fatalf("reduction should be capped at 100, got %d", got)
	}
}

func TestDamageBonus(t *testing.T) {
	p := NewPlayer(8406, "status")

	if p.DamageBonus() != 0 {
		t.Fatal("no bonus by default")
	}

	p.MakeStatus(StatusRageDamageUp, 25, 10)
	if p.DamageBonus() != 25 {
		t.Fatalf("expected 25 bonus, got %d", p.DamageBonus())
	}
}

func TestTransparent(t *testing.T) {
	p := NewPlayer(8407, "status")

	if p.IsTransparent() {
		t.Fatal("not transparent by default")
	}

	p.MakeStatus(StatusTransparent, 1, 10)
	if !p.IsTransparent() {
		t.Fatal("should be transparent")
	}
}

func TestClearAllStatus(t *testing.T) {
	p := NewPlayer(8408, "status")

	p.MakeStatus(StatusDefenceUp, 10, 10)
	p.MakeStatus(StatusTransparent, 1, 10)
	p.ClearAllStatus()

	for i := 0; i < MaxStatusType; i++ {
		if p.HasStatus(StatusType(i)) {
			t.Fatalf("status %d should be cleared", i)
		}
	}
}

func TestMonsterIgnoresTransparentPlayer(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("903", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := NewPlayer(8409, "hider")
	player.MapName = "903"
	player.X, player.Y = 70, 70
	m.AddPlayer(player)
	t.Cleanup(func() { m.DelPlayer(player.ID) })

	mon := &TMonster{
		BaseObject: &BaseObject{
			ID:         8410,
			Name:       "watcher",
			MapName:    "903",
			X:          70,
			Y:          72,
			Alive:      true,
			RaceServer: byte(RACE_MONSTER),
		},
		ViewRange: 10,
	}

	player.MakeStatus(StatusTransparent, 1, 30)
	if target := mon.SearchTarget(); target != nil {
		t.Fatal("monster should ignore transparent players")
	}

	player.ClearStatus(StatusTransparent)
	if target := mon.SearchTarget(); target == nil {
		t.Fatal("monster should see the player again")
	}
}
