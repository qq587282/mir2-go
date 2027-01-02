package main

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/duel"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupDuelTest(t *testing.T) (*duel.Engine, *actor.Player, *actor.Player, *SessionData, *SessionData) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	prevEngine := duelEngine
	duelEngine = duel.NewEngine(t.TempDir())
	t.Cleanup(func() { duelEngine = prevEngine })
	initDuelScriptHooks()

	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	duelMap, err := MapMgr.LoadMap("duel_test_map", "")
	if err != nil {
		t.Fatalf("load duel map: %v", err)
	}
	duelMap.Flag.DUEL = true
	t.Cleanup(func() { MapMgr = prevMap })

	prevSessions := Sessions
	Sessions = make(map[int32]*SessionData)
	t.Cleanup(func() { Sessions = prevSessions })

	sessA, _ := newTestSession()
	sessB, _ := newTestSession()

	a := actor.NewPlayer(9001, "duelist_a")
	b := actor.NewPlayer(9002, "duelist_b")
	a.MapName = "0"
	b.MapName = "0"
	a.Alive = true
	b.Alive = true
	a.Gold = 10000
	b.Gold = 10000

	sdA := &SessionData{Player: a, Session: sessA}
	sdB := &SessionData{Player: b, Session: sessB}
	Sessions[1] = sdA
	Sessions[2] = sdB

	pm := actor.GetPlayerManager()
	pm.AddPlayer(a)
	pm.AddPlayer(b)
	t.Cleanup(func() {
		pm.DelPlayer(a.ID)
		pm.DelPlayer(b.ID)
	})

	return duelEngine, a, b, sdA, sdB
}

func drainSession(t *testing.T, sd *SessionData) [][]byte {
	t.Helper()
	return receivePackets(sd.Session.SendChan)
}

func TestDuelDialogFlow(t *testing.T) {
	_, a, b, sdA, _ := setupDuelTest(t)

	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))

	if !a.Dueling || !b.Dueling {
		t.Fatalf("expected both players in duel dialog")
	}

	foundMenu := false
	for _, pkt := range drainSession(t, sdA) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_DUELMENU {
			foundMenu = true
		}
	}
	if !foundMenu {
		t.Fatal("expected SM_DUELMENU for challenger")
	}

	handleDuelTry(sdA.Session, sdA, encodeTextBody("nobody"))
	for _, pkt := range drainSession(t, sdA) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident != protocol.SM_DUELTRY_FAIL {
			t.Fatalf("expected SM_DUELTRY_FAIL, got %d", msg.Ident)
		}
	}
}

func TestDuelAddItemAndGold(t *testing.T) {
	_, a, _, sdA, sdB := setupDuelTest(t)

	ui := item.NewUserItem(3)
	if ui == nil {
		t.Fatal("item missing")
	}
	ui.MakeIndex = 777
	a.BagItems = append(a.BagItems, actor.ToActorItem(ui))

	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))
	drainSession(t, sdA)
	drainSession(t, sdB)

	handleDuelAddItem(sdA.Session, sdA, 777, encodeTextBody("炼狱"))

	if len(a.BagItems) != 0 || len(a.DuelItemList) != 1 {
		t.Fatalf("unexpected bag/duel items: %d/%d", len(a.BagItems), len(a.DuelItemList))
	}

	var okSelf, okRemote bool
	for _, pkt := range drainSession(t, sdA) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_DUELADDITEM_OK {
			okSelf = true
		}
	}
	for _, pkt := range drainSession(t, sdB) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_DUELREMOTEADDITEM {
			okRemote = true
		}
	}
	if !okSelf || !okRemote {
		t.Fatalf("missing duel item packets: self=%v remote=%v", okSelf, okRemote)
	}

	handleDuelChgGold(sdA.Session, sdA, 500)
	if a.DuelGold != 500 || a.Gold != 9500 {
		t.Fatalf("unexpected gold: duel=%d gold=%d", a.DuelGold, a.Gold)
	}

	handleDuelDelItem(sdA.Session, sdA, 777, encodeTextBody("炼狱"))
	if len(a.DuelItemList) != 0 || len(a.BagItems) != 1 {
		t.Fatalf("item should be returned: duel=%d bag=%d", len(a.DuelItemList), len(a.BagItems))
	}
}

func TestDuelEndAndSettle(t *testing.T) {
	engine, a, b, sdA, sdB := setupDuelTest(t)

	ui := item.NewUserItem(3)
	ui.MakeIndex = 888
	a.BagItems = append(a.BagItems, actor.ToActorItem(ui))

	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))
	handleDuelAddItem(sdA.Session, sdA, 888, encodeTextBody("炼狱"))
	handleDuelChgGold(sdA.Session, sdA, 300)

	a.DuelLastTick = time.Now().Add(-duelOKInterval * 2)
	b.DuelLastTick = time.Now().Add(-duelOKInterval * 2)

	handleDuelEnd(sdA.Session, sdA)
	if engine.Count() != 0 {
		t.Fatal("duel should not be recorded before both confirm")
	}

	handleDuelEnd(sdB.Session, sdB)

	if engine.Count() != 1 {
		t.Fatalf("expected 1 recorded duel, got %d", engine.Count())
	}

	info := engine.Find(a.Name, b.Name)
	if info == nil || info.Owner.Gold != 300 || info.Duel.Gold != 0 {
		t.Fatalf("unexpected duel info: %+v", info)
	}
	if len(info.Items) != 1 {
		t.Fatalf("expected 1 staked item, got %d", len(info.Items))
	}

	if !a.StartDuel || !b.StartDuel {
		t.Fatal("both players should be dueling after confirmation")
	}

	before := a.Gold
	if !duelDefeat(b, a) {
		t.Fatal("duel defeat settlement failed")
	}

	if a.Gold != before+300 {
		t.Fatalf("winner should collect stake: before=%d after=%d", before, a.Gold)
	}
	if len(a.BagItems) != 1 {
		t.Fatalf("winner should collect staked item, got %d", len(a.BagItems))
	}
	if engine.Count() != 0 {
		t.Fatal("settled duel should be removed")
	}
}

func TestDuelCancelReturnsItems(t *testing.T) {
	_, a, _, sdA, sdB := setupDuelTest(t)

	ui := item.NewUserItem(3)
	ui.MakeIndex = 999
	a.BagItems = append(a.BagItems, actor.ToActorItem(ui))

	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))
	handleDuelAddItem(sdA.Session, sdA, 999, encodeTextBody("炼狱"))
	handleDuelChgGold(sdA.Session, sdA, 200)

	handleDuelCancel(sdA.Session, sdA)

	if a.Gold != 10000 || len(a.BagItems) != 1 || len(a.DuelItemList) != 0 {
		t.Fatalf("cancel should restore state: gold=%d bag=%d duel=%d", a.Gold, len(a.BagItems), len(a.DuelItemList))
	}
	if a.Dueling || a.DuelCreat != nil {
		t.Fatal("duel state should be cleared")
	}

	found := false
	for _, pkt := range drainSession(t, sdB) {
		msg := decodeDefault(pkt)
		if msg != nil && msg.Ident == protocol.SM_DUELCANCEL {
			found = true
		}
	}
	if !found {
		t.Fatal("partner should receive SM_DUELCANCEL")
	}
}

func TestDuelTryRejectsBusyPlayer(t *testing.T) {
	_, a, b, sdA, _ := setupDuelTest(t)

	b.Dueling = true
	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))

	if a.Dueling {
		t.Fatal("duel should not start with a busy target")
	}
}

func TestDuelEndCancelsWithoutDuelMap(t *testing.T) {
	engine, a, b, sdA, sdB := setupDuelTest(t)
	prevMap := MapMgr
	MapMgr = gamemap.NewMapManager()
	t.Cleanup(func() { MapMgr = prevMap })

	handleDuelTry(sdA.Session, sdA, encodeTextBody("duelist_b"))
	drainSession(t, sdA)
	drainSession(t, sdB)
	handleDuelEnd(sdA.Session, sdA)
	drainSession(t, sdA)
	handleDuelEnd(sdB.Session, sdB)
	drainSession(t, sdB)

	if engine.Count() != 0 {
		t.Fatalf("duel without map should not be recorded, count=%d", engine.Count())
	}
	if a.Dueling || b.Dueling || a.StartDuel || b.StartDuel {
		t.Fatal("duel state should be cleared when no duel map is available")
	}
}

func TestDuelMapResolveAndClear(t *testing.T) {
	_, a, b, _, _ := setupDuelTest(t)
	initDuelScriptHooks()

	a.DuelCreat = b
	b.DuelCreat = a
	a.StartDuel = true
	b.StartDuel = true

	mapName, ok := resolveDuelMapFor(a)
	if !ok || mapName != "duel_test_map" {
		t.Fatalf("resolve duel map = %q ok=%v", mapName, ok)
	}
	if a.DuelMapName != mapName || b.DuelMapName != mapName {
		t.Fatalf("duel map not shared: a=%q b=%q", a.DuelMapName, b.DuelMapName)
	}
	dm := MapMgr.GetMap(mapName)
	if dm == nil || !dm.Dueling {
		t.Fatal("duel map should be reserved")
	}
	second, ok := resolveDuelMapFor(b)
	if !ok || second != mapName {
		t.Fatalf("second resolve = %q ok=%v, want %q", second, ok, mapName)
	}

	if _, err := MapMgr.LoadMap("0", ""); err != nil {
		t.Fatalf("load home map: %v", err)
	}
	a.MapName = mapName
	b.MapName = mapName
	dm.AddPlayer(a)
	dm.AddPlayer(b)

	clearDuelMapFor(a, mapName)
	if dm.Dueling {
		t.Fatal("duel map should be released after CLEARDUELMAP")
	}
	if a.MapName != "0" || b.MapName != "0" {
		t.Fatalf("duel players should return home: a=%q b=%q", a.MapName, b.MapName)
	}
	if a.DuelMapName != "" || b.DuelMapName != "" || a.StartDuel || b.StartDuel {
		t.Fatal("duel map state should be cleared")
	}
}
