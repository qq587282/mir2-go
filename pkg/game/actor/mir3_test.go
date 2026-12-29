package actor

import "testing"

func TestApplyMir3AbilityByName(t *testing.T) {
	cases := map[string]SpecialAbility{
		"FeederAnt":     AbilityHealer,
		"Shocktopus":    AbilityElectric,
		"Marafin":       AbilityAroundAttack,
		"NumaMonk":      AbilityThunderBolt,
		"EvilRedMonk":   AbilityMassAttack,
		"SandShark":     AbilityPoisonAttack,
		"CursedCactuar": AbilityThorns,
		"DesertHermit":  AbilityThunderBolt,
		"EvilEmperor":   AbilityEarthQuake,
	}

	for name, want := range cases {
		mon := &TMonster{BaseObject: &BaseObject{Name: name}}
		if !mon.ApplyMir3Ability() {
			t.Fatalf("%s should get a special ability", name)
		}
		if mon.Ability == nil || mon.Ability.Ability != want {
			t.Fatalf("%s ability mismatch: %+v", name, mon.Ability)
		}
	}
}

func TestApplyMir3AbilityUnknown(t *testing.T) {
	mon := &TMonster{BaseObject: &BaseObject{Name: "普通怪物"}}
	if mon.ApplyMir3Ability() {
		t.Fatal("unknown monster should not get an ability")
	}
	if mon.Ability != nil {
		t.Fatal("ability should stay nil")
	}
}

func TestDesertHermitIsRanged(t *testing.T) {
	mon := &TMonster{BaseObject: &BaseObject{Name: "DesertHermit"}}
	mon.ApplyMir3Ability()
	if !mon.RangedAttack {
		t.Fatal("DesertHermit should be a ranged monster")
	}
}

func TestApplyMir3AbilityNilMonster(t *testing.T) {
	var mon *TMonster
	if mon.ApplyMir3Ability() {
		t.Fatal("nil monster should not crash")
	}
}
