package actor

import (
	"testing"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func TestButchCorpse(t *testing.T) {
	m, err := gamemap.GetMapManager().LoadMap("948", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	player := NewPlayer(9951, "butcher")
	player.MapName = "948"
	player.X, player.Y = 10, 10
	player.Alive = true

	corpse := NewMonster(9952, "corpse", 1)
	corpse.MapName = "948"
	corpse.X, corpse.Y = 11, 10
	corpse.Alive = false
	corpse.BodyLeathery = 50
	corpse.MeatQuality = 500

	m.AddMonster(corpse)
	m.AddPlayer(player)
	t.Cleanup(func() {
		m.DelMonster(corpse.ID)
		m.DelPlayer(player.ID)
	})

	if !corpse.CanButch(player) {
		t.Fatal("corpse should be butchered")
	}

	items, skeleton := corpse.Butch(player)
	if len(items) == 0 {
		t.Fatal("butcher should produce items")
	}
	if skeleton {
		t.Fatal("corpse should not be skeleton on first use")
	}
	if corpse.BodyLeathery >= 50 {
		t.Fatalf("leathery should decrease, got %d", corpse.BodyLeathery)
	}
}

func TestButchRejectsAliveMonster(t *testing.T) {
	player := NewPlayer(9953, "butcher")
	player.X, player.Y = 10, 10

	mon := NewMonster(9954, "alive", 1)
	mon.X, mon.Y = 10, 10
	mon.Alive = true

	if mon.CanButch(player) {
		t.Fatal("alive monster should not be butchered")
	}
}

func TestButchRejectsFarTarget(t *testing.T) {
	player := NewPlayer(9955, "butcher")
	player.X, player.Y = 10, 10

	corpse := NewMonster(9956, "corpse", 1)
	corpse.X, corpse.Y = 50, 50
	corpse.Alive = false

	if corpse.CanButch(player) {
		t.Fatal("far corpse should not be butchered")
	}
}

func TestButchUntilSkeleton(t *testing.T) {
	player := NewPlayer(9957, "butcher")
	player.X, player.Y = 10, 10

	corpse := NewMonster(9958, "corpse", 1)
	corpse.X, corpse.Y = 10, 10
	corpse.Alive = false
	corpse.BodyLeathery = 5

	skeleton := false
	for i := 0; i < 20 && !skeleton; i++ {
		_, skeleton = corpse.Butch(player)
	}

	if !skeleton {
		t.Fatalf("corpse should become skeleton, leathery=%d", corpse.BodyLeathery)
	}
	if !corpse.Skeleton {
		t.Fatal("skeleton flag should be set")
	}
}

func TestButchSkeletonRejected(t *testing.T) {
	player := NewPlayer(9959, "butcher")
	player.X, player.Y = 10, 10

	corpse := NewMonster(9960, "corpse", 1)
	corpse.X, corpse.Y = 10, 10
	corpse.Alive = false
	corpse.Skeleton = true

	if corpse.CanButch(player) {
		t.Fatal("skeleton should not be butchered")
	}
}
