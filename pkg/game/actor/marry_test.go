package actor

import "testing"

func TestMarryAndDivorce(t *testing.T) {
	manager := GetPlayerManager()

	male := NewPlayer(81001, "marry_man")
	male.Gender = GenderMan
	male.MapName = "0"
	male.Alive = true

	female := NewPlayer(81002, "marry_woman")
	female.Gender = GenderWoman
	female.MapName = "0"
	female.Alive = true

	manager.AddPlayer(male)
	manager.AddPlayer(female)
	t.Cleanup(func() {
		manager.DelPlayer(male.ID)
		manager.DelPlayer(female.ID)
	})

	if !male.Marry(female) {
		t.Fatal("marry should succeed")
	}
	if male.SpouseName != female.Name || female.SpouseName != male.Name {
		t.Fatalf("spouse mismatch: %q / %q", male.SpouseName, female.SpouseName)
	}
	if male.MarryCount != 1 || female.MarryCount != 1 {
		t.Fatalf("marry count mismatch: %d / %d", male.MarryCount, female.MarryCount)
	}
	if male.Marry(female) {
		t.Fatal("already married player should not marry again")
	}

	if !male.Divorce() {
		t.Fatal("divorce should succeed")
	}
	if male.SpouseName != "" || female.SpouseName != "" {
		t.Fatalf("spouse should be cleared: %q / %q", male.SpouseName, female.SpouseName)
	}
	if !female.Divorced {
		t.Fatal("divorced flag should be set")
	}
}

func TestMarryRejectsSameGender(t *testing.T) {
	a := NewPlayer(81003, "same_a")
	a.Gender = GenderMan
	b := NewPlayer(81004, "same_b")
	b.Gender = GenderMan

	if a.Marry(b) {
		t.Fatal("same gender should not marry")
	}
}

func TestMarryRejectsDifferentMap(t *testing.T) {
	a := NewPlayer(81005, "map_a")
	a.Gender = GenderMan
	a.MapName = "0"
	b := NewPlayer(81006, "map_b")
	b.Gender = GenderWoman
	b.MapName = "3"

	if a.Marry(b) {
		t.Fatal("different map should not marry")
	}
}
