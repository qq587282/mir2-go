package main

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

func setupItemUseTest(t *testing.T) (*actor.Player, *SessionData, *network.GateSession) {
	t.Helper()

	if logger == nil {
		logger = zap.NewNop()
	}

	prevCfg := cfg
	prevMap := MapMgr
	cfg = config.GetDefaultConfig()
	MapMgr = gamemap.GetMapManager()
	t.Cleanup(func() {
		cfg = prevCfg
		MapMgr = prevMap
	})

	sess, _ := newTestSession()
	player := actor.NewPlayer(99001, "user")
	player.MapName = "961"
	player.X, player.Y = 10, 10
	player.Alive = true
	player.HP, player.MaxHP = 100, 200
	player.MP, player.MaxMP = 50, 100

	return player, &SessionData{Player: player, Session: sess}, sess
}

func addTestItem(t *testing.T, player *actor.Player, attr item.ItemAttr, makeIndex int32, dura uint16) *item.ItemAttr {
	t.Helper()

	item.AddItem(attr)
	stored := item.FindItem(attr.Name)
	if stored == nil {
		t.Fatalf("item %s not registered", attr.Name)
	}

	ui := item.NewUserItem(stored.Index)
	if ui == nil {
		t.Fatalf("item %s creation failed", attr.Name)
	}
	ui.MakeIndex = makeIndex
	ui.Dura = dura
	ui.DuraMax = stored.DuraMax

	it := actor.ToActorItem(ui)
	if it == nil {
		t.Fatalf("item %s conversion failed", attr.Name)
	}
	player.BagItems = append(player.BagItems, it)
	return stored
}

func TestClientUseItemsPotion(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试金创药",
		StdMode: 0,
		Shape:   0,
		HP:      100,
		DuraMax: 1,
	}, 1001, 1)

	clientUseItems(sess, sd, 1001, "测试金创药")

	if player.HP != 200 {
		t.Fatalf("expected HP 200, got %d", player.HP)
	}
	if len(player.BagItems) != 0 {
		t.Fatalf("potion should be consumed, bag=%d", len(player.BagItems))
	}

	pkts := receivePackets(sess.SendChan)
	if len(pkts) == 0 {
		t.Fatal("expected response")
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_EAT_OK {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestClientUseItemsRepairWater(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	weapon := addTestItem(t, player, item.ItemAttr{
		Name:    "测试武器",
		StdMode: 5,
		Shape:   0,
		DuraMax: 40,
	}, 1002, 10)
	_ = weapon

	player.UseItems[protocol.U_WEAPON] = actor.TItem{
		MakeIndex: 2002,
		Index:     player.BagItems[0].Index,
		Dura:      10,
		DuraMax:   40,
	}

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试修复神水",
		StdMode: 2,
		Shape:   1,
		DuraMax: 100,
	}, 1003, 100)

	clientUseItems(sess, sd, 1003, "测试修复神水")

	if player.UseItems[protocol.U_WEAPON].Dura != 40 {
		t.Fatalf("weapon should be repaired, dura=%d", player.UseItems[protocol.U_WEAPON].Dura)
	}
	if len(player.BagItems) != 1 {
		t.Fatalf("repair water should be consumed, bag=%d", len(player.BagItems))
	}
}

func TestClientUseItemsRandomScroll(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	if _, err := loadTestMap("961"); err != nil {
		t.Fatalf("load map: %v", err)
	}

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试随机传送石",
		StdMode: 2,
		Shape:   2,
		DuraMax: 1000,
	}, 1004, 1000)

	clientUseItems(sess, sd, 1004, "测试随机传送石")

	if player.MapName != "961" {
		t.Fatalf("random scroll should stay on map, got %s", player.MapName)
	}
	m := MapMgr.GetMap("961")
	if m != nil && !m.CanWalk(player.X, player.Y) {
		t.Fatalf("random scroll moved to invalid position %d,%d", player.X, player.Y)
	}
	if len(player.BagItems) != 0 {
		t.Fatalf("scroll should be consumed, bag=%d", len(player.BagItems))
	}
}

func TestClientUseItemsSkillBook(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	magic := skill.DefaultMagicManager.GetMagic(protocol.SKILL_FIREBALL)
	if magic == nil {
		t.Fatal("fireball magic missing")
	}

	addTestItem(t, player, item.ItemAttr{
		Name:    magic.MagicName,
		StdMode: 4,
		Shape:   0,
		DuraMax: 1,
	}, 1005, 1)

	clientUseItems(sess, sd, 1005, magic.MagicName)

	if !skill.HasMagic(player, magic.MagicID) {
		t.Fatal("skill book should teach magic")
	}

	pkts := receivePackets(sess.SendChan)
	found := false
	for _, pkt := range pkts {
		if msg := decodeDefault(pkt); msg != nil && msg.Ident == protocol.SM_ADDMAGIC {
			found = true
		}
	}
	if !found {
		t.Fatal("expected SM_ADDMAGIC")
	}
}

func TestClientUseItemsWeaponRepair(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	player.UseItems[protocol.U_WEAPON] = actor.TItem{
		MakeIndex: 3003,
		Index:     1,
		Dura:      10,
		DuraMax:   40,
	}

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试修复油",
		StdMode: 3,
		Shape:   9,
		DuraMax: 1,
	}, 1006, 1)

	clientUseItems(sess, sd, 1006, "测试修复油")

	if player.UseItems[protocol.U_WEAPON].Dura != 39 {
		t.Fatalf("expected weapon dura 39, got %d", player.UseItems[protocol.U_WEAPON].Dura)
	}
}

func TestClientUseItemsWeaponLuck(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	player.UseItems[protocol.U_WEAPON] = actor.TItem{
		MakeIndex: 3004,
		Index:     1,
		Dura:      40,
		DuraMax:   40,
	}

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试祝福油",
		StdMode: 3,
		Shape:   4,
		DuraMax: 1,
	}, 1007, 1)

	clientUseItems(sess, sd, 1007, "测试祝福油")

	weapon := player.UseItems[protocol.U_WEAPON]
	if int(weapon.Value[3])+int(weapon.Value[4]) < 1 {
		t.Fatalf("weapon luck should change, value3=%d value4=%d", weapon.Value[3], weapon.Value[4])
	}
}

func TestClientUseItemsBox(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试宝箱",
		StdMode: 31,
		Shape:   13,
		DuraMax: 1,
	}, 1008, 1)

	clientUseItems(sess, sd, 1008, "测试宝箱")

	if !player.IsBoxOpen() {
		t.Fatal("box should be open")
	}

	pkts := receivePackets(sess.SendChan)
	found := false
	for _, pkt := range pkts {
		if msg := decodeDefault(pkt); msg != nil && msg.Ident == protocol.SM_SHOWITEMBOX {
			found = true
		}
	}
	if !found {
		t.Fatal("expected SM_SHOWITEMBOX")
	}
}

func TestClientUseItemsRejectsEquipment(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试不可用物品",
		StdMode: 5,
		Shape:   0,
		DuraMax: 10,
	}, 1009, 10)

	clientUseItems(sess, sd, 1009, "测试不可用物品")

	if len(player.BagItems) != 1 {
		t.Fatal("equipment should not be consumed")
	}

	pkts := receivePackets(sess.SendChan)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_EAT_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestClientUseItemsChargeItem(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	addTestItem(t, player, item.ItemAttr{
		Name:    "测试次数物品",
		StdMode: 7,
		Shape:   0,
		DuraMax: 1000,
	}, 1010, 1000)

	clientUseItems(sess, sd, 1010, "测试次数物品")

	if len(player.BagItems) != 0 {
		t.Fatalf("charge item should be consumed, bag=%d", len(player.BagItems))
	}
}

func TestClientUseItemsUnknownItem(t *testing.T) {
	_, sd, sess := setupItemUseTest(t)

	clientUseItems(sess, sd, 9999, "不存在")

	pkts := receivePackets(sess.SendChan)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_EAT_FAIL {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestRunQFunctionTrigger(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	prevSessions := Sessions
	Sessions = map[int32]*SessionData{player.ID: sd}
	t.Cleanup(func() { Sessions = prevSessions })

	dir := t.TempDir()
	cfg.Market.Def = dir
	reloadQFunction()
	t.Cleanup(func() { reloadQFunction() })

	content := "[@PlayLevelUp]\nSENDMSG 6 升级啦 %s\n"
	if err := os.WriteFile(filepath.Join(dir, "QFunction-0.txt"), []byte(content), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	if !runQFunction(player, "@PlayLevelUp") {
		t.Fatal("trigger should run")
	}

	pkts := receivePackets(sess.SendChan)
	found := false
	for _, pkt := range pkts {
		if msg := decodeDefault(pkt); msg != nil && msg.Ident == protocol.SM_SYSMESSAGE {
			found = true
		}
	}
	if !found {
		t.Fatal("expected system message from QFunction")
	}
}

func TestRunQFunctionMissingLabel(t *testing.T) {
	player, _, _ := setupItemUseTest(t)

	dir := t.TempDir()
	cfg.Market.Def = dir
	reloadQFunction()
	t.Cleanup(func() { reloadQFunction() })

	if err := os.WriteFile(filepath.Join(dir, "QFunction-0.txt"), []byte("[@Other]\nSENDMSG 6 x\n"), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	if runQFunction(player, "@PlayDie") {
		t.Fatal("missing label should not run")
	}
}

func TestStdModeFuncTrigger(t *testing.T) {
	player, sd, sess := setupItemUseTest(t)

	dir := t.TempDir()
	cfg.Market.Def = dir
	reloadQFunction()
	t.Cleanup(func() { reloadQFunction() })

	if err := os.WriteFile(filepath.Join(dir, "QFunction-0.txt"), []byte("[@StdModeFunc77]\nSENDMSG 6 自定义物品\n"), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}

	addTestItem(t, player, item.ItemAttr{
		Name:     "测试自定义物品",
		StdMode:  31,
		Shape:    0,
		AniCount: 77,
		DuraMax:  1,
	}, 1011, 1)

	clientUseItems(sess, sd, 1011, "测试自定义物品")

	if len(player.BagItems) != 0 {
		t.Fatal("custom item should be consumed")
	}
}

func TestSpaceMovePlayer(t *testing.T) {
	player, _, sess := setupItemUseTest(t)

	m, err := loadTestMap("960")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}

	if !spaceMovePlayer(sess, player, "960", 10, 10, false) {
		t.Fatal("space move should succeed")
	}
	if player.MapName != "960" || player.X != 10 || player.Y != 10 {
		t.Fatalf("unexpected position %s %d,%d", player.MapName, player.X, player.Y)
	}

	if !spaceMovePlayer(sess, player, "960", 0, 0, true) {
		t.Fatal("random space move should succeed")
	}
	if !m.CanWalk(player.X, player.Y) {
		t.Fatalf("random position invalid: %d,%d", player.X, player.Y)
	}
}

func TestGiveUnbindItems(t *testing.T) {
	player, _, sess := setupItemUseTest(t)

	item.AddItem(item.ItemAttr{Name: "测试捆绑物品", StdMode: 0, Shape: 1, DuraMax: 1})
	attr := item.FindItem("测试捆绑物品")
	if attr == nil {
		t.Fatal("bundle item missing")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "UnbindList.txt")
	content := "7 测试捆绑物品\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write unbind list: %v", err)
	}

	prevPath := unbindListPath
	unbindListPath = path
	reloadUnbindList()
	t.Cleanup(func() {
		unbindListPath = prevPath
		reloadUnbindList()
	})

	if got := unbindItemName(7); got != "测试捆绑物品" {
		t.Fatalf("unexpected unbind name: %q", got)
	}

	if added := giveUnbindItems(sess, player, 7); added != 1 {
		t.Fatalf("expected 1 item, got %d", added)
	}
}
