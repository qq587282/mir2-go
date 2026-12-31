package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/protocol"
)

func TestLoadNpcGoods(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shop-0.txt")
	content := "[@main]\nSAY hi\n\n[goods]\n;Item Amount Time\nMeat 100 1\nChicken 50 2\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	goods := loadNpcGoods(path)
	if len(goods) != 2 {
		t.Fatalf("expected 2 goods, got %d", len(goods))
	}
	if goods[0].ItemName != "Meat" || goods[0].Count != 100 || goods[0].RefillTime != 1 {
		t.Fatalf("unexpected goods: %+v", goods[0])
	}
}

func TestHandleUserBuyItemClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "购买测试剑", StdMode: 5, Price: 500, DuraMax: 10})
	attr := item.FindItem("购买测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(89501, "buyer")
	player.Gold = 1000
	sd := &SessionData{Player: player, Session: sess}

	body := []byte(protocol.EncodeBuffer([]byte(attr.Name)))
	handleUserBuyItem(sess, sd, 0, 0, body)

	if player.Gold != 500 {
		t.Fatalf("expected gold 500, got %d", player.Gold)
	}
	if len(player.BagItems) != 1 {
		t.Fatalf("expected 1 item, got %d", len(player.BagItems))
	}
	ok := false
	for _, pkt := range receivePackets(ch) {
		if msg := decodeDefault(pkt); msg != nil && msg.Ident == protocol.SM_BUYITEM_SUCCESS {
			ok = true
		}
	}
	if !ok {
		t.Fatal("expected SM_BUYITEM_SUCCESS")
	}
}

func TestHandleUserSellItemClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "出售测试剑", StdMode: 5, Price: 400, DuraMax: 10})
	attr := item.FindItem("出售测试剑")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89502, "seller")
	ui := item.NewUserItem(attr.Index)
	ui.MakeIndex = 1234
	player.BagItems = append(player.BagItems, actor.ToActorItem(ui))
	sd := &SessionData{Player: player, Session: sess}

	handleUserSellItem(sess, sd, 1234, 0, nil)

	if len(player.BagItems) != 0 {
		t.Fatalf("item should be sold, bag=%d", len(player.BagItems))
	}
	if player.Gold != 200 {
		t.Fatalf("expected 200 gold, got %d", player.Gold)
	}
}

func TestSendGoodsListClientFormat(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}
	item.AddItem(item.ItemAttr{Name: "列表测试药", StdMode: 2, Price: 60, DuraMax: 1})
	attr := item.FindItem("列表测试药")
	if attr == nil {
		t.Fatal("item missing")
	}

	sess, ch := newTestSession()
	player := actor.NewPlayer(89503, "viewer")
	sd := &SessionData{Player: player, Session: sess}
	sd.NPC = npc.NewNormNpc(777, "测试商人", "0", 0, 0)
	sd.NPC.GoodsList = []npc.TGoods{{ItemName: attr.Name, Count: 5}}

	sendGoodsList(sess, sd)

	pkts := receivePackets(ch)
	if len(pkts) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(pkts))
	}
	msg := decodeDefault(pkts[0])
	if msg == nil || msg.Ident != protocol.SM_SENDGOODSLIST {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Recog != 777 || msg.Param != 1 {
		t.Fatalf("unexpected header: recog=%d param=%d", msg.Recog, msg.Param)
	}
	raw, err := protocol.DecodeBuffer(string(pkts[0][6+protocol.SizeDefaultMessage:]))
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if !strings.Contains(string(raw), "列表测试药/0/60/5/") {
		t.Fatalf("unexpected goods body: %q", string(raw))
	}
}
