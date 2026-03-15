package engine

import "testing"

// 賣出 IOC 市價：對手方委託簿為空，無法撮合

func TestAskIOCMarketNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: IOC,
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

// 賣出 IOC 限價：對手方委託簿為空，無法撮合

func TestAskIOCLimitNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: IOC,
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

// 賣出 IOC 市價：委託完全成交

func TestAskIOCMarketOrderFullyFilled(t *testing.T) {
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
		OrderStrategy: IOC,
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

// 賣出 IOC 限價：委託完全成交

func TestAskIOCLimitOrderFullyFilled(t *testing.T) {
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
		OrderStrategy: IOC,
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

// 賣出 IOC 市價：部分成交（剩餘數量不進入賣出委託簿）

func TestAskIOCMarketOrderPartiallyFilled(t *testing.T) {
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
		OrderStrategy: IOC,
		OwnerID:       3,
		OrderID:       3,
		Price:         AskMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	if ms != OrderPartiallyFilled {
		t.Fatalf("expected match status to be OrderPartiallyFilled, got %d", ms)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 matched results, got %d", len(res))
	}
	// IOC 市價：未成交的剩餘數量不得掛入賣出委託簿
	ao := e.ListOrderBook(Ask)
	if len(ao) != 0 {
		t.Fatalf("expected 0 orders in ask order book, got %d", len(ao))
	}
}

// 賣出 IOC 限價：部分成交（剩餘數量不進入賣出委託簿）

func TestAskIOCLimitOrderPartiallyFilled(t *testing.T) {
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
		OrderStrategy: IOC,
		OwnerID:       3,
		OrderID:       3,
		Price:         99,
		Quantity:      60,
		OrderType:     Limit,
	})
	if ms != OrderPartiallyFilled {
		t.Fatalf("expected match status to be OrderPartiallyFilled, got %d", ms)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 matched results, got %d", len(res))
	}
	// IOC 限價：未成交的剩餘數量不得掛入賣出委託簿
	ao := e.ListOrderBook(Ask)
	if len(ao) != 0 {
		t.Fatalf("expected 0 orders in ask order book, got %d", len(ao))
	}
}
