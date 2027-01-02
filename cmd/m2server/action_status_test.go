package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupActionStatusTest(t *testing.T) (*gamemap.GameMap, *actor.Player, *networkSession, *networkSession) {
	t.Helper()
	if logger == nil {
		logger = zap.NewNop()
	}

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })

	const mapName = "action_status_test"
	m, err := MapMgr.LoadMap(mapName, "")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	caster := actor.NewPlayer(88001, "caster")
	caster.MapName = mapName
	caster.X, caster.Y = 10, 10
	caster.MP, caster.MaxMP = 100, 100
	m.AddPlayer(caster)

	observer := actor.NewPlayer(88002, "observer")
	observer.MapName = mapName
	observer.X, observer.Y = 11, 10
	m.AddPlayer(observer)

	sess1, ch1 := newViewTestSession()
	sess1.SessionID = 1
	sess2, ch2 := newViewTestSession()
	sess2.SessionID = 2
	sd1 := &SessionData{Player: caster, Session: sess1}
	sd2 := &SessionData{Player: observer, Session: sess2}
	prevSessions := Sessions
	Sessions = map[int32]*SessionData{
		sess1.SessionID: sd1,
		sess2.SessionID: sd2,
	}
	t.Cleanup(func() { Sessions = prevSessions })
	return m, caster, &networkSession{sess: sess1, ch: ch1, sd: sd1, player: caster}, &networkSession{sess: sess2, ch: ch2, sd: sd2, player: observer}
}

type networkSession struct {
	sess   *network.GateSession
	ch     chan []byte
	sd     *SessionData
	player *actor.Player
}

func rawStatusPackets(pkts [][]byte, want string) bool {
	for _, pkt := range pkts {
		if len(pkt) < 6 {
			continue
		}
		body := string(pkt[6:])
		if len(body) >= len(want) && body[:len(want)] == want {
			return true
		}
	}
	return false
}

func decodePackets(pkts [][]byte) []*protocol.TDefaultMessage {
	var out []*protocol.TDefaultMessage
	for _, pkt := range pkts {
		if len(pkt) < 6+protocol.SizeDefaultMessage {
			continue
		}
		if msg := decodeDefault(pkt); msg != nil {
			out = append(out, msg)
		}
	}
	return out
}

func hasPacketIdent(pkts [][]byte, ident uint16) bool {
	for _, msg := range decodePackets(pkts) {
		if msg.Ident == ident {
			return true
		}
	}
	return false
}

func TestHandleSpellSendsMagicFireAndActionStatus(t *testing.T) {
	_, caster, casterSess, observerSess := setupActionStatusTest(t)
	caster.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_FIREBALL, Level: 1})

	handleSpell(casterSess.sess, casterSess.sd, 0, protocol.SKILL_FIREBALL, 0, makeActionRecog(11, 10))

	casterPkts := receivePackets(casterSess.ch)
	observerPkts := receivePackets(observerSess.ch)

	if !rawStatusPackets(casterPkts, "+GOOD/") {
		t.Fatalf("caster did not receive +GOOD status: %x", casterPkts)
	}
	if hasPacketIdent(casterPkts, protocol.SM_SPELL) {
		t.Fatal("caster should not receive self SM_SPELL broadcast")
	}
	if !hasPacketIdent(casterPkts, protocol.SM_MAGICFIRE) {
		t.Fatalf("caster did not receive SM_MAGICFIRE: %x", casterPkts)
	}
	if !hasPacketIdent(observerPkts, protocol.SM_SPELL) {
		t.Fatal("observer did not receive SM_SPELL")
	}
	if !hasPacketIdent(observerPkts, protocol.SM_MAGICFIRE) {
		t.Fatal("observer did not receive SM_MAGICFIRE")
	}

	magic := skill.DefaultMagicManager.GetMagic(protocol.SKILL_FIREBALL)
	if magic == nil {
		t.Fatal("fireball missing")
	}
	foundFire := false
	for _, pkt := range casterPkts {
		msg := decodeDefault(pkt)
		if msg == nil || msg.Ident != protocol.SM_MAGICFIRE {
			continue
		}
		wantSeries := uint16(uint8(magic.EffectType)) | uint16(magic.Effect)<<8
		if msg.Series != wantSeries {
			t.Fatalf("SM_MAGICFIRE series = %d, want %d", msg.Series, wantSeries)
		}
		foundFire = true
		break
	}
	if !foundFire {
		t.Fatal("SM_MAGICFIRE packet missing")
	}

	// 失败路径：MP 不足时释放客户端等待中的施法动画。
	casterSess.player.MP = 0
	handleSpell(casterSess.sess, casterSess.sd, 0, protocol.SKILL_FIREBALL, 0, makeActionRecog(11, 10))
	casterPkts = receivePackets(casterSess.ch)
	if !rawStatusPackets(casterPkts, "+FAIL/") {
		t.Fatal("failed cast did not receive +FAIL status")
	}
	if !hasPacketIdent(casterPkts, protocol.SM_MAGICFIRE_FAIL) {
		t.Fatal("failed cast did not receive SM_MAGICFIRE_FAIL")
	}
}

func TestHandleSpellSendsMagicFireFailForUnlearnedMagic(t *testing.T) {
	_, _, casterSess, _ := setupActionStatusTest(t)

	handleSpell(casterSess.sess, casterSess.sd, 0, protocol.SKILL_LIGHTNING, 0, makeActionRecog(11, 10))
	pkts := receivePackets(casterSess.ch)
	if !rawStatusPackets(pkts, "+FAIL/") {
		t.Fatal("failed cast did not receive +FAIL status")
	}
	if !hasPacketIdent(pkts, protocol.SM_MAGICFIRE_FAIL) {
		t.Fatal("failed cast did not receive SM_MAGICFIRE_FAIL")
	}
}

func TestHandleWarriorSkillToggleStatus(t *testing.T) {
	_, caster, casterSess, _ := setupActionStatusTest(t)
	caster.AddMagic(&protocol.THumMagic{MagIdx: protocol.SKILL_THRUSTING, Level: 1})

	handleSpell(casterSess.sess, casterSess.sd, 0, protocol.SKILL_THRUSTING, 0, makeActionRecog(2, 0))
	pkts := receivePackets(casterSess.ch)
	if !rawStatusPackets(pkts, "+LNG/") || !rawStatusPackets(pkts, "+GOOD/") {
		t.Fatalf("thrusting toggle packets unexpected: %x", pkts)
	}
	if !caster.UseThrusting {
		t.Fatal("thrusting toggle flag not set")
	}

	handleSpell(casterSess.sess, casterSess.sd, 0, protocol.SKILL_THRUSTING, 0, makeActionRecog(2, 0))
	pkts = receivePackets(casterSess.ch)
	if !rawStatusPackets(pkts, "+ULNG/") {
		t.Fatalf("thrusting untoggle packet unexpected: %x", pkts)
	}
	if caster.UseThrusting {
		t.Fatal("thrusting toggle flag not cleared")
	}
}

func TestToProtocolMagicPascalNameAndEffectType(t *testing.T) {
	magic := &skill.TMagic{
		MagicID:     protocol.SKILL_LIGHTNING,
		MagicName:   "Lightning",
		EffectType:  skill.SkillEffect(6),
		Effect:      8,
		Spell:       30,
		Description: "bolt",
	}
	pm := toProtocolMagic(magic)
	if got := protocol.PascalString(pm.MagicName[:]); got != "Lightning" {
		t.Fatalf("magic name = %q", got)
	}
	if got := protocol.PascalString(pm.Descr[:]); got != "bolt" {
		t.Fatalf("magic descr = %q", got)
	}
	if pm.EffectType != 6 || pm.Effect != 8 || pm.Spell != 30 {
		t.Fatalf("unexpected magic fields: %+v", pm)
	}
}

func TestHandleWalkSendsMoveFailBodyAndActionStatus(t *testing.T) {
	m, player, casterSess, _ := setupActionStatusTest(t)

	handleWalk(casterSess.sess, casterSess.sd, 11, 10, 2)
	pkts := receivePackets(casterSess.ch)
	if !rawStatusPackets(pkts, "+GOOD/") {
		t.Fatal("successful walk did not receive +GOOD status")
	}

	// 越界移动应回发带 CharDesc 的 SM_MOVEFAIL 与 +FAIL。
	handleWalk(casterSess.sess, casterSess.sd, uint16(m.Width+10), uint16(m.Height+10), 2)
	pkts = receivePackets(casterSess.ch)
	if !rawStatusPackets(pkts, "+FAIL/") {
		t.Fatal("failed walk did not receive +FAIL status")
	}
	var failBodyLen int
	for _, pkt := range pkts {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_MOVEFAIL {
			failBodyLen = len(pkt) - 6 - protocol.SizeDefaultMessage
			if msg.Param != uint16(player.X) || msg.Tag != uint16(player.Y) || msg.Series != uint16(player.Direction) {
				t.Fatalf("SM_MOVEFAIL coordinates = %d,%d,%d", msg.Param, msg.Tag, msg.Series)
			}
		}
	}
	if failBodyLen < len(actorCharDescBody(player)) {
		t.Fatalf("SM_MOVEFAIL missing CharDesc body: %d", failBodyLen)
	}
}
