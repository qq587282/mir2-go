package actor

import "testing"

func newTradeTestPlayers() (*Player, *Player) {
	p1 := NewPlayer(7001, "trader1")
	p1.MapName = "0"
	p1.X = 10
	p1.Y = 10
	p1.Gold = 1000

	p2 := NewPlayer(7002, "trader2")
	p2.MapName = "0"
	p2.X = 11
	p2.Y = 10
	p2.Gold = 500

	return p1, p2
}

func TestTradeComplete(t *testing.T) {
	p1, p2 := newTradeTestPlayers()

	tradeItem := &TItem{MakeIndex: 501, Index: 0, Dura: 10, DuraMax: 10}
	if !p1.AddItem(tradeItem) {
		t.Fatal("failed to add item to p1 bag")
	}

	trade, err := DefaultTradeManager.CreateTrade(p1, p2)
	if err != nil {
		t.Fatalf("create trade failed: %v", err)
	}
	if p1.TradeInfo == nil || p2.TradeInfo == nil {
		t.Fatal("players should reference the trade")
	}

	if err := DefaultTradeManager.AddItem(trade, p1, tradeItem); err != nil {
		t.Fatalf("add item failed: %v", err)
	}
	if len(p1.BagItems) != 0 {
		t.Errorf("item should be removed from bag, got %d", len(p1.BagItems))
	}

	if err := DefaultTradeManager.AddGold(trade, p1, 100); err != nil {
		t.Fatalf("add gold p1 failed: %v", err)
	}
	if err := DefaultTradeManager.AddGold(trade, p2, 50); err != nil {
		t.Fatalf("add gold p2 failed: %v", err)
	}
	if p1.Gold != 900 {
		t.Errorf("expected p1 gold 900, got %d", p1.Gold)
	}
	if p2.Gold != 450 {
		t.Errorf("expected p2 gold 450, got %d", p2.Gold)
	}

	if err := DefaultTradeManager.LockTrade(trade, p1); err != nil {
		t.Fatalf("lock p1 failed: %v", err)
	}
	if trade.State == TRADE_COMPLETED {
		t.Fatal("trade should not complete after only one lock")
	}

	if err := DefaultTradeManager.LockTrade(trade, p2); err != nil {
		t.Fatalf("lock p2 failed: %v", err)
	}
	if trade.State != TRADE_COMPLETED {
		t.Fatalf("trade should complete, state=%d", trade.State)
	}

	if len(p2.BagItems) != 1 {
		t.Errorf("expected p2 to receive 1 item, got %d", len(p2.BagItems))
	}
	if p1.Gold != 950 {
		t.Errorf("expected p1 final gold 950, got %d", p1.Gold)
	}
	if p2.Gold != 550 {
		t.Errorf("expected p2 final gold 550, got %d", p2.Gold)
	}
	if p1.TradeInfo != nil || p2.TradeInfo != nil {
		t.Error("trade references should be cleared after completion")
	}
}

func TestTradeCancelReturnsItems(t *testing.T) {
	p1, p2 := newTradeTestPlayers()

	tradeItem := &TItem{MakeIndex: 601, Index: 1, Dura: 5, DuraMax: 5}
	if !p1.AddItem(tradeItem) {
		t.Fatal("failed to add item to p1 bag")
	}

	trade, err := DefaultTradeManager.CreateTrade(p1, p2)
	if err != nil {
		t.Fatalf("create trade failed: %v", err)
	}

	if err := DefaultTradeManager.AddItem(trade, p1, tradeItem); err != nil {
		t.Fatalf("add item failed: %v", err)
	}
	if err := DefaultTradeManager.AddGold(trade, p1, 100); err != nil {
		t.Fatalf("add gold failed: %v", err)
	}

	if err := DefaultTradeManager.CancelTrade(trade); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}

	if len(p1.BagItems) != 1 {
		t.Errorf("expected item returned to bag, got %d", len(p1.BagItems))
	}
	if p1.Gold != 1000 {
		t.Errorf("expected gold returned, got %d", p1.Gold)
	}
	if p1.TradeInfo != nil || p2.TradeInfo != nil {
		t.Error("trade references should be cleared after cancel")
	}
}

func TestTradeTooFarAway(t *testing.T) {
	p1, p2 := newTradeTestPlayers()
	p2.X = 50
	p2.Y = 50

	if _, err := DefaultTradeManager.CreateTrade(p1, p2); err == nil {
		t.Error("expected trade to fail when players are too far apart")
	}
}

func TestTradeRejectsDuplicateItem(t *testing.T) {
	p1, p2 := newTradeTestPlayers()

	tradeItem := &TItem{MakeIndex: 701, Index: 0, Dura: 10, DuraMax: 10}
	p1.AddItem(tradeItem)

	trade, err := DefaultTradeManager.CreateTrade(p1, p2)
	if err != nil {
		t.Fatalf("create trade failed: %v", err)
	}

	if err := DefaultTradeManager.AddItem(trade, p1, tradeItem); err != nil {
		t.Fatalf("first add failed: %v", err)
	}
	if err := DefaultTradeManager.AddItem(trade, p1, tradeItem); err == nil {
		t.Error("expected duplicate item add to fail")
	}
	DefaultTradeManager.CancelTrade(trade)
}
