package script

import (
	"github.com/mir2go/mir2/pkg/protocol"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptRevive(t *testing.T) {
	const src = `[@main]
REVIVE
SAY 复活完成
`

	se := NewScriptEngine()
	script, err := se.ParseScript("revive.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7301, "dead")
	player.Alive = false
	player.HP = 0
	player.MaxHP = 400

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !player.Alive || player.HP <= 0 {
		t.Fatalf("player should be revived: alive=%v hp=%d", player.Alive, player.HP)
	}
}

func TestScriptHorse(t *testing.T) {
	const src = `[@main]
GIVEHORSE 2
TAKEHORSE
`

	se := NewScriptEngine()
	script, err := se.ParseScript("horse.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7302, "rider")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.OnHorse || player.HorseType != 0 {
		t.Fatalf("horse should be removed: onHorse=%v type=%d", player.OnHorse, player.HorseType)
	}
}

func TestScriptHero(t *testing.T) {
	const src = `[@main]
GIVEHERO 1 0
CLEARHERO
`

	se := NewScriptEngine()
	script, err := se.ParseScript("hero.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7303, "master")
	ctx := NewContext(player)

	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.MyHero != nil {
		t.Fatal("hero should be cleared")
	}
}

func TestScriptOpenShop(t *testing.T) {
	const src = `[@main]
OPENSHOP
`

	se := NewScriptEngine()
	script, err := se.ParseScript("shop.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7304, "shopper"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !ctx.OpenShop {
		t.Fatal("open shop flag should be set")
	}
}

func TestScriptClearSkill(t *testing.T) {
	const src = `[@main]
CLEARSKILL 火球术
`

	se := NewScriptEngine()
	script, err := se.ParseScript("skill.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7305, "mage")
	player.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_FIREBALL, Level: 1})

	ctx := NewContext(player)
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	for _, m := range player.MagicList {
		if m != nil && m.MagIdx == protocol.SKILL_FIREBALL {
			t.Fatal("fireball should be removed")
		}
	}
}
