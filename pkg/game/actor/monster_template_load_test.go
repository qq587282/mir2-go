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

func TestMonsterTemplateLoadMonItems(t *testing.T) {
	dir := t.TempDir()
	monFile := filepath.Join(dir, "Monster.txt")
	if err := os.WriteFile(monFile, []byte("Name,Race,Appr,Lvl,HP,MP,Exp\n测试掉落怪,3,100,1,100,0,10\n"), 0o644); err != nil {
		t.Fatalf("write monster: %v", err)
	}

	dropDir := filepath.Join(dir, "MonItems")
	if err := os.Mkdir(dropDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dropDir, "测试掉落怪.txt"), []byte("1/2 测试剑 5\n1/100 测试药\n1/1 gold 1000\n"), 0o644); err != nil {
		t.Fatalf("write drops: %v", err)
	}

	db := DefaultMonsterTemplateDB
	prev := db.Templates
	t.Cleanup(func() {
		db.Mutex.Lock()
		db.Templates = prev
		db.Mutex.Unlock()
	})

	if err := db.LoadFromFile(monFile); err != nil {
		t.Fatalf("load monster: %v", err)
	}
	drops, err := db.LoadMonItemsFromDir(dropDir)
	if err != nil {
		t.Fatalf("load drops: %v", err)
	}
	if drops != 2 {
		t.Fatalf("expected 2 drops (gold skipped), got %d", drops)
	}

	tpl := db.Get("测试掉落怪")
	if tpl == nil || len(tpl.DropItems) != 2 {
		t.Fatalf("unexpected drops: %+v", tpl)
	}
	if tpl.DropItems[0].ItemName != "测试剑" || tpl.DropItems[0].DropRate != 5000 || tpl.DropItems[0].DropCount != 5 {
		t.Fatalf("unexpected drop: %+v", tpl.DropItems[0])
	}
	if tpl.DropItems[1].DropRate != 100 {
		t.Fatalf("unexpected rate: %d", tpl.DropItems[1].DropRate)
	}
}

func TestMonsterTemplateLoadMissingFile(t *testing.T) {
	db := NewMonsterTemplateDB()
	if err := db.LoadFromFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
