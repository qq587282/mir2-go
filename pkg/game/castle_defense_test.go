package game

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/guild"
)

func newDefenseTestCastle() *TCastle {
	c := newTestCastle()
	c.MainDoor = &MapPoint{MapName: "0", X: 679, Y: 330}
	c.BkWall = &MapPoint{MapName: "0", X: 655, Y: 274}
	c.LeftWall = &MapPoint{MapName: "0", X: 650, Y: 274}
	c.RightWall = &MapPoint{MapName: "0", X: 660, Y: 274}
	return c
}

func TestCastleDefenseStructure(t *testing.T) {
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	if d.Door == nil || d.Door.HP != defaultDoorHP {
		t.Fatalf("unexpected door: %+v", d.Door)
	}
	if d.WallCount() != 3 {
		t.Fatalf("expected 3 walls, got %d", d.WallCount())
	}
	if d.GuardCount() != castleGuardMax {
		t.Fatalf("expected %d guards, got %d", castleGuardMax, d.GuardCount())
	}
	if d.ArcherCount() != castleArcherMax {
		t.Fatalf("expected %d archers, got %d", castleArcherMax, d.ArcherCount())
	}
	if !d.Walls[0].StoneMode {
		t.Fatal("walls should be stone mode during peace")
	}
}

func TestDoorDamageOpens(t *testing.T) {
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	changed := false
	d.OnDoorChanged = func(_ *TCastle, open bool) { changed = open }

	if d.DamageDoor(defaultDoorHP / 2) {
		t.Fatal("door should still stand")
	}
	if d.DoorOpen {
		t.Fatal("door should stay closed")
	}

	if !d.DamageDoor(defaultDoorHP) {
		t.Fatal("door should be destroyed")
	}
	if !d.DoorOpen {
		t.Fatal("door should open when destroyed")
	}
	if !changed {
		t.Fatal("door change should notify")
	}
}

func TestWallsImmuneDuringPeace(t *testing.T) {
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	if d.DamageWall(0, defaultWallHP) {
		t.Fatal("wall should be immune during peace")
	}
	if d.Walls[0].HP != defaultWallHP {
		t.Fatalf("wall HP should be unchanged, got %d", d.Walls[0].HP)
	}

	d.SetWarMode(true)
	if !d.DamageWall(0, defaultWallHP) {
		t.Fatal("wall should be destroyable during war")
	}
}

func TestCanOpenDoor(t *testing.T) {
	c := newDefenseTestCastle()
	owner := &guild.TGuild{ID: 5, Name: "拥有者"}
	c.Guild = owner
	d := NewCastleDefense(c)

	if !d.CanOpenDoor(owner.ID) {
		t.Fatal("owner guild should open the door")
	}
	if d.CanOpenDoor(99) {
		t.Fatal("other guild should not open the door during peace")
	}

	c.State = CASTLE_STATE_WAR
	if !d.CanOpenDoor(99) {
		t.Fatal("anyone should open the door during war")
	}

	c.State = CASTLE_STATE_OPEN
	d.OpenDoor()
	if !d.CanOpenDoor(99) {
		t.Fatal("open door should be passable")
	}
}

func TestNearDoor(t *testing.T) {
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	if !d.NearDoor("0", 679, 330, 2) {
		t.Fatal("should be near the door")
	}
	if d.NearDoor("0", 600, 300, 2) {
		t.Fatal("should not be near the door")
	}
	if d.NearDoor("1", 679, 330, 2) {
		t.Fatal("different map should not match")
	}
}

func TestDefenseSaveLoad(t *testing.T) {
	dir := t.TempDir()
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	d.DamageDoor(1234)
	d.SetWarMode(true)
	d.DamageWall(0, 5000)
	d.CloseDoor()

	if err := d.SaveTo(dir); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded := NewCastleDefense(c)
	if err := loaded.LoadFrom(dir); err != nil {
		t.Fatalf("load: %v", err)
	}

	if loaded.Door.HP != d.Door.HP {
		t.Fatalf("door HP mismatch: %d vs %d", loaded.Door.HP, d.Door.HP)
	}
	if loaded.Walls[0].HP != d.Walls[0].HP {
		t.Fatalf("wall HP mismatch: %d vs %d", loaded.Walls[0].HP, d.Walls[0].HP)
	}
}

func TestDefenseSaveLoadMissingFile(t *testing.T) {
	c := newDefenseTestCastle()
	d := NewCastleDefense(c)

	if err := d.LoadFrom(t.TempDir()); err != nil {
		t.Fatalf("missing file should be ignored: %v", err)
	}
}

func TestEnsureCastleDefenseSingleton(t *testing.T) {
	c := newDefenseTestCastle()
	first := EnsureCastleDefense(c)
	second := EnsureCastleDefense(c)

	if first == nil || first != second {
		t.Fatal("defense should be a singleton per castle")
	}
	if GetCastleDefense(c.CastleID) != first {
		t.Fatal("defense should be retrievable by castle id")
	}
}

func TestDefenseUnitRepair(t *testing.T) {
	unit := newDefenseUnit("测试", "0", 0, 0, 100)
	unit.TakeDamage(50)
	if unit.HP != 50 {
		t.Fatalf("expected 50 HP, got %d", unit.HP)
	}

	unit.TakeDamage(100)
	if !unit.Destroyed {
		t.Fatal("unit should be destroyed")
	}

	unit.Repair()
	if unit.Destroyed || unit.HP != 100 {
		t.Fatalf("unexpected repair result: %+v", unit)
	}
}

func TestDefenseUnitIgnoresInvalidDamage(t *testing.T) {
	unit := newDefenseUnit("测试", "0", 0, 0, 100)

	if unit.TakeDamage(0) {
		t.Fatal("zero damage should not destroy")
	}
	if unit.TakeDamage(-10) {
		t.Fatal("negative damage should not destroy")
	}
	if unit.HP != 100 {
		t.Fatalf("HP should be unchanged, got %d", unit.HP)
	}
}
