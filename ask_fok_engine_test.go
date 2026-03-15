package engine

import "testing"

// 買入 FOK 市價：對手方委託簿為空，無法撮合

func TestAskFokMarketNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       1,
		OrderID:       1,
		Price:         AskMarketPrice,
		Quantity:      40,
		OrderType:     Market,
	})
	if ms != NoOrderFoundInOppositeSide {
		t.Fatalf("expected match status to be NoOrderFoundInOppositeSide, got %d", ms)
	}
}

// 賣出 FOK 限價：對手方委託簿為空，無法撮合

func TestAskFokLimitNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       1,
		OrderID:       1,
		Price:         100,
		Quantity:      40,
		OrderType:     Limit,
	})
	if ms != NoOrderFoundInOppositeSide {
		t.Fatalf("expected match status to be NoOrderFoundInOppositeSide, got %d", ms)
	}
}

// 賣出 FOK 市價：委託完全成交

func TestAskFokMarketOrderFullyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         98,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         99,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       3,
		OrderID:       3,
		Price:         AskMarketPrice,
		Quantity:      40,
		OrderType:     Market,
	})
	if ms != OrderFullyFilled {
		t.Fatalf("expected match status to be OrderFullyFilled, got %d", ms)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 matched results, got %d", len(res))
	}
}

// 賣出 FOK 限價：委託完全成交

func TestAskFokLimitOrderFullyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         100,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         99,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       3,
		OrderID:       3,
		Price:         99,
		Quantity:      40,
		OrderType:     Limit,
	})
	if ms != OrderFullyFilled {
		t.Fatalf("expected match status to be OrderFullyFilled, got %d", ms)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 matched results, got %d", len(res))
	}
}

// 賣出 FOK 市價：無法完全成交，回傳 OrderNotFilled 並還原買入委託簿

func TestAskFokMarketOrderPartiallyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         100,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         99,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       3,
		OrderID:       3,
		Price:         AskMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	if ms != OrderNotFilled {
		t.Fatalf("expected match status to be OrderNotFilled, got %d", ms)
	}
	if len(res) != 0 {
		t.Fatalf("expected 0 matched results, got %d", len(res))
	}
	bo := e.ListOrderBook(Bid)
	if len(bo) != 2 {
		t.Fatalf("expected 2 orders in bid order book, got %d", len(bo))
	}
}

// 賣出 FOK 限價：無法完全成交，回傳 OrderNotFilled 並還原買入委託簿

func TestAskFokLimitOrderPartiallyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         100,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         99,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: FOK,
		OwnerID:       3,
		OrderID:       3,
		Price:         99,
		Quantity:      60,
		OrderType:     Limit,
	})
	if ms != OrderNotFilled {
		t.Fatalf("expected match status to be OrderNotFilled, got %d", ms)
	}
	if len(res) != 0 {
		t.Fatalf("expected 0 matched results, got %d", len(res))
	}
	bo := e.ListOrderBook(Bid)
	if len(bo) != 2 {
		t.Fatalf("expected 2 orders in bid order book, got %d", len(bo))
	}
}
