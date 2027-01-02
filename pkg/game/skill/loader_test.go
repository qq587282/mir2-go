package skill

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const magicSample = `MagicID,Name,EffectType,Spell,Power,MaxPower,Job,DelayTime,Description
1,测试火球,FIRE,15,20,40,1,500,火系魔法
2,测试治疗,NONE,20,30,50,2,600,恢复生命
`

func TestLoadMagicsFromTextTabSeparated(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()
	prev := mm.GetAllMagics()
	t.Cleanup(func() { mm.ReplaceAll(prev) })

	sample := "MagicID\tName\tEffectType\tSpell\tPower\tMaxPower\tJob\tDelayTime\tDescription\n" +
		"7\t制表火球\tFIRE\t15\t20\t40\t1\t500\t制表符分隔\n"

	path := filepath.Join(t.TempDir(), "Magic.txt")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := mm.LoadMagicsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	magic := mm.FindByName("制表火球")
	if magic == nil {
		t.Fatal("tab separated magic not found")
	}
	if magic.MagicID != 7 || magic.Spell != 15 {
		t.Fatalf("unexpected magic: %+v", magic)
	}
}

func TestLoadMagicsFromTextTrainingColumns(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()
	prev := mm.GetAllMagics()
	t.Cleanup(func() { mm.ReplaceAll(prev) })

	sample := "MagicID,Name,EffectType,Effect,Spell,Power,MaxPower,DefSpell,DefPower,DefMaxPower,Job,NeedL1,L1Train,NeedL2,L2Train,NeedL3,L3Train,DelayTime,Description\n" +
		"9,训练火球,FIRE,1,15,20,40,2,3,4,1,5,100,10,200,15,300,500,训练用\n"

	path := filepath.Join(t.TempDir(), "Magic.txt")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := mm.LoadMagicsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	magic := mm.FindByName("训练火球")
	if magic == nil {
		t.Fatal("magic not found")
	}
	if magic.Effect != 1 || magic.DefSpell != 2 || magic.DefPower != 3 || magic.DefMaxPower != 4 {
		t.Fatalf("unexpected effect fields: %+v", magic)
	}
	if magic.TrainLevel[0] != 5 || magic.TrainLevel[1] != 10 || magic.TrainLevel[2] != 15 {
		t.Fatalf("unexpected train levels: %v", magic.TrainLevel)
	}
	if magic.MaxTrain[0] != 100 || magic.MaxTrain[1] != 200 || magic.MaxTrain[2] != 300 {
		t.Fatalf("unexpected max train: %v", magic.MaxTrain)
	}
}

func TestLoadMagicsFromText(t *testing.T) {
	mm := NewMagicManager()
	mm.LoadDefaultMagics()
	prev := mm.GetAllMagics()
	t.Cleanup(func() { mm.ReplaceAll(prev) })

	path := filepath.Join(t.TempDir(), "Magic.txt")
	if err := os.WriteFile(path, []byte(magicSample), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := mm.LoadMagicsFromText(path); err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := len(mm.GetAllMagics()); got != 2 {
		t.Fatalf("expected 2 magics, got %d", got)
	}

	fire := mm.GetMagic(1)
	if fire == nil {
		t.Fatal("magic 1 missing")
	}
	if fire.MagicName != "测试火球" || fire.Spell != 15 || fire.Power != 20 || fire.MaxPower != 40 {
		t.Fatalf("unexpected magic: %+v", fire)
	}
	if fire.EffectType != EFFECT_FIRE {
		t.Fatalf("unexpected effect: %d", fire.EffectType)
	}
	if fire.Job != 1 || fire.DelayTime != 500 {
		t.Fatalf("unexpected job/delay: %+v", fire)
	}

	heal := mm.GetMagic(2)
	if heal == nil || heal.EffectType != EFFECT_NONE {
		t.Fatalf("unexpected heal magic: %+v", heal)
	}
}

func TestParseEffectTypePreservesNumericType(t *testing.T) {
	for n := 0; n <= 15; n++ {
		want := SkillEffect(n)
		if got := parseEffectType(strconv.Itoa(n)); got != want {
			t.Fatalf("parseEffectType(%q) = %d, want %d", strconv.Itoa(n), got, want)
		}
	}
}

func TestLoadMagicsMissingFile(t *testing.T) {
	mm := NewMagicManager()
	if err := mm.LoadMagicsFromText(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadMagicsEmptyFile(t *testing.T) {
	mm := NewMagicManager()
	path := filepath.Join(t.TempDir(), "Magic.txt")
	if err := os.WriteFile(path, []byte("MagicID,Name\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := mm.LoadMagicsFromText(path); err == nil {
		t.Fatal("expected error for empty table")
	}
}

func TestParseEffectType(t *testing.T) {
	cases := map[string]SkillEffect{
		"FIRE":    EFFECT_FIRE,
		"ice":     EFFECT_ICE,
		"3":       EFFECT_LIGHTNING,
		"WIND":    EFFECT_WIND,
		"":        EFFECT_NONE,
		"unknown": EFFECT_NONE,
	}

	for input, want := range cases {
		if got := parseEffectType(input); got != want {
			t.Fatalf("parseEffectType(%q) = %d, want %d", input, got, want)
		}
	}
}
