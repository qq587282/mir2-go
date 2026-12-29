package actor

import (
	"testing"
	"time"

	gamemap "github.com/mir2go/mir2/pkg/game/map"
)

func newAbilityMonster(t *testing.T, mapName string, x, y int, ability *SpecialAbilityConfig) *TMonster {
	t.Helper()

	return &TMonster{
		BaseObject: &BaseObject{
			ID:         9600,
			Name:       "special",
			MapName:    mapName,
			X:          x,
			Y:          y,
			Alive:      true,
			RaceServer: byte(RACE_MONSTER),
		},
		ViewRange:   10,
		AttackRange: 1,
		WalkSpeed:   300,
		DC:          10,
		MaxDC:       10,
		MC:          10,
		Ability:     ability,
	}
}

func TestSpecialAbilityElectricAttack(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("904", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	target := NewPlayer(9601, "victim")
	target.MapName = "904"
	target.X, target.Y = 50, 50
	target.HP, target.MaxHP = 500, 500
	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	mon := newAbilityMonster(t, "904", 50, 51, &SpecialAbilityConfig{
		Ability:  AbilityElectric,
		Interval: time.Second,
		Range:    3,
		Chance:   100,
		Power:    40,
	})

	before := target.HP
	if !mon.ApplySpecialAbility(target) {
		t.Fatal("electric attack should fire")
	}
	if target.HP >= before {
		t.Fatalf("expected damage, hp %d -> %d", before, target.HP)
	}

	// 冷却期间不应再次触发
	if mon.ApplySpecialAbility(target) {
		t.Fatal("ability should respect interval")
	}
}

func TestSpecialAbilityAroundAttack(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("905", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	a := NewPlayer(9602, "a")
	a.MapName = "905"
	a.X, a.Y = 60, 60
	a.HP, a.MaxHP = 500, 500

	b := NewPlayer(9603, "b")
	b.MapName = "905"
	b.X, b.Y = 61, 60
	b.HP, b.MaxHP = 500, 500

	far := NewPlayer(9604, "far")
	far.MapName = "905"
	far.X, far.Y = 90, 90
	far.HP, far.MaxHP = 500, 500

	m.AddPlayer(a)
	m.AddPlayer(b)
	m.AddPlayer(far)
	t.Cleanup(func() {
		m.DelPlayer(a.ID)
		m.DelPlayer(b.ID)
		m.DelPlayer(far.ID)
	})

	mon := newAbilityMonster(t, "905", 60, 62, &SpecialAbilityConfig{
		Ability:  AbilityAroundAttack,
		Interval: time.Second,
		Range:    3,
		Chance:   100,
		Power:    20,
	})

	if !mon.ApplySpecialAbility(nil) {
		t.Fatal("around attack should fire")
	}
	if a.HP >= 500 || b.HP >= 500 {
		t.Fatal("nearby players should take damage")
	}
	if far.HP != 500 {
		t.Fatal("far player should not take damage")
	}
}

func TestSpecialAbilityPoisonAttack(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("906", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	target := NewPlayer(9605, "poisoned")
	target.MapName = "906"
	target.X, target.Y = 40, 40
	target.HP, target.MaxHP = 500, 500
	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	mon := newAbilityMonster(t, "906", 40, 41, &SpecialAbilityConfig{
		Ability:    AbilityPoisonAttack,
		Interval:   time.Second,
		Range:      2,
		Chance:     100,
		Power:      5,
		PoisonType: StatusPoisonDamageArmor,
		PoisonTime: 8,
	})

	if !mon.ApplySpecialAbility(target) {
		t.Fatal("poison attack should fire")
	}
	if !target.HasStatus(StatusPoisonDamageArmor) {
		t.Fatal("target should be poisoned")
	}
	if target.StatusRemain(StatusPoisonDamageArmor) != 8 {
		t.Fatalf("unexpected poison duration: %d", target.StatusRemain(StatusPoisonDamageArmor))
	}
}

func TestSpecialAbilityThornsReflect(t *testing.T) {
	mon := newAbilityMonster(t, "0", 0, 0, &SpecialAbilityConfig{
		Ability: AbilityThorns,
		Power:   12,
	})

	if got := mon.ReflectDamage(NewPlayer(9606, "attacker")); got != 12 {
		t.Fatalf("expected 12 reflect damage, got %d", got)
	}

	plain := newAbilityMonster(t, "0", 0, 0, nil)
	if got := plain.ReflectDamage(NewPlayer(9607, "attacker")); got != 0 {
		t.Fatalf("monster without thorns should not reflect, got %d", got)
	}
}

func TestSpecialAbilityEarthQuake(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("907", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	target := NewPlayer(9608, "shaken")
	target.MapName = "907"
	target.X, target.Y = 30, 30
	target.HP, target.MaxHP = 500, 500
	m.AddPlayer(target)
	t.Cleanup(func() { m.DelPlayer(target.ID) })

	mon := newAbilityMonster(t, "907", 30, 31, &SpecialAbilityConfig{
		Ability:  AbilityEarthQuake,
		Interval: time.Second,
		Range:    3,
		Chance:   100,
		Power:    15,
	})

	if !mon.ApplySpecialAbility(target) {
		t.Fatal("earthquake should fire")
	}
	if !target.HasStatus(StatusStone) {
		t.Fatal("target should be stunned")
	}
}

func TestSpecialAbilityHealer(t *testing.T) {
	mm := gamemap.GetMapManager()
	m, err := mm.LoadMap("908", "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	healer := newAbilityMonster(t, "908", 20, 20, &SpecialAbilityConfig{
		Ability:  AbilityHealer,
		Interval: time.Second,
		Range:    5,
		Chance:   100,
		Power:    50,
	})

	wounded := newAbilityMonster(t, "908", 21, 20, nil)
	wounded.ID = 9610
	wounded.MaxHP = 500
	wounded.HP = 200

	healer.ID = 9609
	m.AddMonster(healer)
	m.AddMonster(wounded)
	t.Cleanup(func() {
		m.DelMonster(healer.ID)
		m.DelMonster(wounded.ID)
	})

	if !healer.HealNearbyMonsters() {
		t.Fatal("healer should heal a wounded monster")
	}
	if wounded.HP != 250 {
		t.Fatalf("expected 250 hp, got %d", wounded.HP)
	}
}

func TestSpecialAbilityChanceZeroAlwaysFires(t *testing.T) {
	mon := newAbilityMonster(t, "0", 0, 0, &SpecialAbilityConfig{
		Ability:  AbilityElectric,
		Interval: time.Second,
		Chance:   0,
		Power:    10,
	})

	target := NewPlayer(9611, "dummy")
	target.Alive = true
	target.HP, target.MaxHP = 500, 500

	if !mon.ApplySpecialAbility(target) {
		t.Fatal("chance 0 should always fire")
	}
}

func TestSpecialAbilityNone(t *testing.T) {
	mon := newAbilityMonster(t, "0", 0, 0, nil)
	target := NewPlayer(9612, "dummy")
	target.Alive = true

	if mon.ApplySpecialAbility(target) {
		t.Fatal("monster without ability should not cast")
	}
	if mon.HealNearbyMonsters() {
		t.Fatal("non healer should not heal")
	}
}
