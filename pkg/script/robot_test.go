package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

func TestScriptTimeOpenClose(t *testing.T) {
	const openSrc = `[@main]
TIMEOPEN
`
	const closeSrc = `[@main]
TIMECLOSE
`

	se := NewScriptEngine()

	player := actor.NewPlayer(7501, "robot")

	openScript, err := se.ParseScript("open.txt", openSrc)
	if err != nil {
		t.Fatalf("parse open: %v", err)
	}
	if err := se.RunScript(openScript, NewContext(player)); err != nil {
		t.Fatalf("run open: %v", err)
	}
	if !player.RobotEnabled {
		t.Fatal("TIMEOPEN should enable the personal robot")
	}

	closeScript, err := se.ParseScript("close.txt", closeSrc)
	if err != nil {
		t.Fatalf("parse close: %v", err)
	}
	if err := se.RunScript(closeScript, NewContext(player)); err != nil {
		t.Fatalf("run close: %v", err)
	}
	if player.RobotEnabled {
		t.Fatal("TIMECLOSE should disable the personal robot")
	}
}

func TestScriptRecallGroup(t *testing.T) {
	const src = `[@main]
RECALLGROUP
`

	se := NewScriptEngine()
	script, err := se.ParseScript("recall.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	leader := actor.NewPlayer(7502, "leader")
	leader.MapName = "0"
	leader.X, leader.Y = 100, 200

	member := actor.NewPlayer(7503, "member")
	member.MapName = "3"
	member.X, member.Y = 10, 20

	gm := actor.GetGroupManager()
	group := gm.CreateGroup(leader)
	t.Cleanup(func() { gm.DeleteGroup(group.GroupID) })
	group.AddMember(member)

	if err := se.RunScript(script, NewContext(leader)); err != nil {
		t.Fatalf("run: %v", err)
	}

	if member.MapName != "0" || member.X != 100 || member.Y != 200 {
		t.Fatalf("member should be recalled: %s %d %d", member.MapName, member.X, member.Y)
	}
}

func TestScriptFormatMsg(t *testing.T) {
	const src = `[@main]
FORMATMSG 欢迎光临
`

	se := NewScriptEngine()
	script, err := se.ParseScript("format.txt", src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	ctx := NewContext(actor.NewPlayer(7504, "visitor"))
	if err := se.RunScript(script, ctx); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(ctx.SayText) != 1 || ctx.SayText[0] != "欢迎光临" {
		t.Fatalf("unexpected say text: %v", ctx.SayText)
	}
}
