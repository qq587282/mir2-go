package actor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMonsterSayMsgLoadAndTrigger(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MonSayMsg.txt")
	content := "1 1 3 测试怪 %s 被 %d 激怒\n3 1 3 测试怪 刷新了\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	count, err := LoadMonSayMsg(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 entries, got %d", count)
	}

	var gotText string
	var gotColor, gotState int
	prevHook := OnMonsterSay
	OnMonsterSay = func(mon *TMonster, text string, color int, state int, target *Player) {
		gotText = text
		gotColor = color
		gotState = state
	}
	t.Cleanup(func() { OnMonsterSay = prevHook })

	mon := NewMonster(1, "测试怪", 1)
	attacker := NewPlayer(2, "攻击者")

	mon.SayMsg(MonSayUnderFire, attacker)
	if gotState != MonSayUnderFire || gotColor != 3 {
		t.Fatalf("unexpected state/color: %d/%d", gotState, gotColor)
	}
	if gotText != "测试怪 被 攻击者 激怒" {
		t.Fatalf("unexpected text: %q", gotText)
	}

	gotText = ""
	mon.SayMsg(MonSayMonGen, nil)
	if gotState != MonSayMonGen || gotText != "刷新了" {
		t.Fatalf("unexpected gen say: state=%d text=%q", gotState, gotText)
	}
}
