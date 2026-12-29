package actor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMonsterTemplateLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Monster.txt")
	content := "Name,Race,Appr,Lvl,Undead,Exp,HP,MP,AC,MAC,DC,DCMAX,MC,SC,SPEED,HIT,WALK_SPD,WalkStep,WalkWait,ATTACK_SPD\n" +
		"测试怪物,3,1234,5,0,100,500,0,1,2,3,9,0,0,10,50,300,2,700,900\n"

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	db := DefaultMonsterTemplateDB
	prev := db.Templates
	t.Cleanup(func() {
		db.Mutex.Lock()
		db.Templates = prev
		db.Mutex.Unlock()
	})

	if err := db.LoadFromFile(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	tpl := db.Get("测试怪物")
	if tpl == nil {
		t.Fatal("monster template missing")
	}
	if tpl.Appr != 1234 || tpl.Level != 5 || tpl.HP != 500 || tpl.MaxDC != 9 {
		t.Fatalf("unexpected template: %+v", tpl)
	}
	if tpl.WalkSpeed != 300 || tpl.WalkStep != 2 || tpl.WalkWait != 700 || tpl.AttackSpeed != 900 {
		t.Fatalf("unexpected speed fields: %+v", tpl)
	}
	if tpl.Race != 3 {
		t.Fatalf("unexpected race: %d", tpl.Race)
	}

	mon := NewMonsterFromTemplate("测试怪物")
	if mon == nil {
		t.Fatal("monster should be created")
	}
	if mon.HP != 500 || mon.WalkStep != 2 || mon.HitSpeed != 900 {
		t.Fatalf("unexpected monster: %+v", mon)
	}
}

func TestMonsterTemplateLoadMissingFile(t *testing.T) {
	db := NewMonsterTemplateDB()
	if err := db.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
