package main

import (
	"testing"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
)

func TestTakeCurrencyBoxSlot(t *testing.T) {
	if logger == nil {
		logger = zap.NewNop()
	}

	item.EnsureBoxCurrencyItems()
	goldAttr := item.FindItem(item.BoxCurrencyGold)
	if goldAttr == nil {
		t.Fatal("currency item missing")
	}

	sess, _ := newTestSession()
	player := actor.NewPlayer(89001, "boxer")
	player.Gold = 100
	player.BoxOpen = true
	player.BoxType = 0
	player.BoxSlots[0] = &item.TUserItem{Index: uint16(goldAttr.Index), MakeIndex: 5000}

	handleGetSelBoxItem(sess, &SessionData{Player: player, Session: sess}, 0)

	if player.Gold != 5100 {
		t.Fatalf("expected gold 5100, got %d", player.Gold)
	}
	if len(player.BagItems) != 0 {
		t.Fatalf("currency should not enter bag, bag=%d", len(player.BagItems))
	}
	if player.IsBoxOpen() {
		t.Fatal("box should close after last slot")
	}
}

func TestApplyBoxCurrency(t *testing.T) {
	player := actor.NewPlayer(89002, "cur")

	applyBoxCurrency(player, 2, 10)
	applyBoxCurrency(player, 3, 20)
	applyBoxCurrency(player, 4, 30)

	if player.GameGold != 10 || player.CreditPoint != 20 || player.GamePoint != 30 {
		t.Fatalf("unexpected currencies: gold=%d credit=%d point=%d",
			player.GameGold, player.CreditPoint, player.GamePoint)
	}
}
