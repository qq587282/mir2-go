package script

import (
	"testing"

	"github.com/mir2go/mir2/pkg/game/actor"
)

const benchScript = `[@main]
#IF CHECKLEVELEX > 5
SAY 欢迎，冒险者
BUTTON @buy
BUTTON @leave
#ENDIF

[@buy]
#IF CHECKGOLD > 100
TAKE GOLD 100
GIVE 金创药(小) 1
SAY 购买成功
#ELSE
SAY 金币不足
#ENDIF
`

func BenchmarkRunScript(b *testing.B) {
	se := NewScriptEngine()
	script, err := se.ParseScript("bench.txt", benchScript)
	if err != nil {
		b.Fatalf("parse: %v", err)
	}

	player := actor.NewPlayer(9901, "bench")
	player.Level = 10
	player.Gold = 10000

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ctx := NewContext(player)
		if err := se.RunScriptAt(script, ctx, "main"); err != nil {
			b.Fatalf("run: %v", err)
		}
	}
}

func BenchmarkParseScript(b *testing.B) {
	se := NewScriptEngine()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := se.ParseScript("bench.txt", benchScript); err != nil {
			b.Fatalf("parse: %v", err)
		}
	}
}
