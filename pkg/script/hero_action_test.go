package script

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/skill"
)

func TestScriptColorMessageJobAndExchangeMap(t *testing.T) {
	const src = `[@main]
SENDCOLORMSG 1 251 249 "hello hero"
CHANGEJOB Wizard
EXCHANGEMAP B108
`

	var exchanged string
	prev := actor.OnExchangeMap
	actor.OnExchangeMap = func(player *actor.Player, mapName string) {
		exchanged = mapName
	}
	t.Cleanup(func() { actor.OnExchangeMap = prev })

	se := NewScriptEngine()
	script, err := se.ParseScript("actions2.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7402, "actioner")
	ctx := NewContext(player)
	if err = se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if player.Job != actor.JobWizard {
		t.Fatalf("job = %d, want wizard", player.Job)
	}
	if len(ctx.SystemText) != 1 || ctx.SystemText[0] != "hello hero" {
		t.Fatalf("color message not recorded: %+v", ctx.SystemText)
	}
	if exchanged != "B108" {
		t.Fatalf("exchange map = %q, want B108", exchanged)
	}
}

func TestScriptElseSayBranch(t *testing.T) {
	const src = `[@main]
#IF
CHECKGOLD 1000
#SAY
Rich
#ELSESAY
Poor
`

	se := NewScriptEngine()
	script, err := se.ParseScript("elsesay.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	poor := actor.NewPlayer(7404, "poor")
	poor.Gold = 0
	poorCtx := NewContext(poor)
	if err = se.RunScript(script, poorCtx); err != nil {
		t.Fatalf("run poor: %v", err)
	}
	if len(poorCtx.SayText) != 1 || poorCtx.SayText[0] != "Poor" {
		t.Fatalf("poor branch = %+v, want Poor", poorCtx.SayText)
	}

	rich := actor.NewPlayer(7405, "rich")
	rich.Gold = 2000
	richCtx := NewContext(rich)
	if err = se.RunScript(script, richCtx); err != nil {
		t.Fatalf("run rich: %v", err)
	}
	if len(richCtx.SayText) != 1 || richCtx.SayText[0] != "Rich" {
		t.Fatalf("rich branch = %+v, want Rich", richCtx.SayText)
	}
}

func TestScriptBatchMove(t *testing.T) {
	const src = `[@main]
ADDBATCH A101
ADDBATCH A102
BATCHDELAY 3
BATCHMOVE
`

	var exchanged string
	prev := actor.OnExchangeMap
	actor.OnExchangeMap = func(player *actor.Player, mapName string) {
		exchanged = mapName
	}
	t.Cleanup(func() { actor.OnExchangeMap = prev })

	se := NewScriptEngine()
	script, err := se.ParseScript("batch.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ctx := NewContext(actor.NewPlayer(7403, "batcher"))
	if err = se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}
	if exchanged != "A101" && exchanged != "A102" {
		t.Fatalf("batch move to %q, want A101 or A102", exchanged)
	}
}

func TestScriptGoHome(t *testing.T) {
	called := false
	prev := actor.OnGoHome
	actor.OnGoHome = func(player *actor.Player) { called = true }
	t.Cleanup(func() { actor.OnGoHome = prev })

	se := NewScriptEngine()
	script, err := se.ParseScript("gohome.txt", "[@main]\nGOHOME\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err = se.RunScript(script, NewContext(actor.NewPlayer(7406, "home"))); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !called {
		t.Fatal("GOHOME callback not called")
	}
}

func TestHeroTargetScriptActions(t *testing.T) {
	magics := skill.DefaultMagicManager.GetAllMagics()
	nameCount := make(map[string]int)
	for _, m := range magics {
		if m != nil && m.MagicName != "" {
			nameCount[strings.ToLower(m.MagicName)]++
		}
	}
	var magic *skill.TMagic
	for _, m := range magics {
		if m == nil || m.MagicName == "" || strings.ContainsAny(m.MagicName, " .,@") {
			continue
		}
		if nameCount[strings.ToLower(m.MagicName)] != 1 {
			continue
		}
		magic = m
		break
	}
	if magic == nil {
		t.Fatal("expected a usable default magic")
	}

	src := fmt.Sprintf(`[@main]
HERO.CHANGELEVEL = 50
HERO.HUMANHP + 200
HERO.HUMANMP + 100
HERO.GIVE 木剑 2
HERO.ADDSKILL %s 3
`, magic.MagicName)

	se := NewScriptEngine()
	script, err := se.ParseScript("hero_actions.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(7401, "master")
	hero := actor.NewHero(player, "HeroOne", actor.JobWarr, actor.GenderMan)
	player.HeroRecord = hero
	ctx := NewContext(player)

	if err = se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if hero.Level != 50 {
		t.Fatalf("hero level = %d, want 50", hero.Level)
	}
	if hero.MaxHP < 200 || hero.MaxMP < 100 {
		t.Fatalf("hero stats not increased: hp=%d mp=%d", hero.MaxHP, hero.MaxMP)
	}
	if len(hero.Bag) != 2 {
		t.Fatalf("hero bag size = %d, want 2", len(hero.Bag))
	}
	found := false
	for _, m := range hero.MagicList {
		if m.MagIdx == magic.MagicID {
			found = true
			if m.Level != 3 {
				t.Fatalf("hero magic level = %d, want 3", m.Level)
			}
		}
	}
	if !found {
		t.Fatalf("hero magic not added: name=%q id=%d", magic.MagicName, magic.MagicID)
	}
}
