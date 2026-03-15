package engine

import "testing"

// 賣出 ROD 市價：對手方委託簿為空，無法撮合

func TestAskRODMarketNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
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

// 賣出 ROD 限價：對手方委託簿為空，無法撮合

func TestAskRODLimitNoOrderFoundInOppositeSide(t *testing.T) {
	e := newTestEngine()
	ms, _ := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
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

// 賣出 ROD 市價：完全成交

func TestAskRODMarketOrderFullyFilled(t *testing.T) {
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
		OrderStrategy: ROD,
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

// 賣出 ROD 限價：完全成交

func TestAskRODLimitOrderFullyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         99,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         100,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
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

// 賣出 ROD 市價：部分成交（剩餘數量留在賣出委託簿）

func TestAskRODMarketOrderPartiallyFilled(t *testing.T) {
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
		OrderStrategy: ROD,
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
	bo := e.ListOrderBook(Ask)
	if len(bo) != 1 {
		t.Fatalf("expected 1 order in ask order book, got %d", len(bo))
	}
}

// 賣出 ROD 限價：部分成交 （剩餘數量留在賣出委託簿）

func TestAskRODLimitOrderPartiallyFilled(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         99,
		Quantity:      20,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         100,
		Quantity:      30,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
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
	bo := e.ListOrderBook(Ask)
	if len(bo) != 1 {
		t.Fatalf("expected 1 order in ask order book, got %d", len(bo))
	}
}

// 買賣雙方各自掛入市價單：兩市價單不相撮合

func TestAskRODMarketOnEachSide(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         BidMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         AskMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	if ms != NoOrderFoundInOppositeSide {
		t.Fatalf("expected match status to be NoOrderFoundInOppositeSide, got %d", ms)
	}
	if len(res) != 0 {
		t.Fatalf("expected 0 matched results, got %d", len(res))
	}
	ao := e.ListOrderBook(Ask)
	if len(ao) != 1 {
		t.Fatalf("expected 1 order in ask order book, got %d", len(ao))
	}
	bo := e.ListOrderBook(Bid)
	if len(bo) != 1 {
		t.Fatalf("expected 1 order in bid order book, got %d", len(bo))
	}
}

// 買方市價掛單後，賣方以限價撮合成交

func TestAskRODMarketAndLimit(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         BidMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         1000,
		Quantity:      60,
		OrderType:     Limit,
	})
	if ms != OrderFullyFilled {
		t.Fatalf("expected match status to be OrderFullyFilled, got %d", ms)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 matched result, got %d", len(res))
	}
	ao := e.ListOrderBook(Ask)
	if len(ao) != 0 {
		t.Fatalf("expected 0 orders in ask order book, got %d", len(ao))
	}
	bo := e.ListOrderBook(Bid)
	if len(bo) != 0 {
		t.Fatalf("expected 0 orders in bid order book, got %d", len(bo))
	}
}

// 撤銷已掛入委託簿的買方 ROD 委託

func TestAskRODRevokeOrder(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         BidMarketPrice,
		Quantity:      60,
		OrderType:     Market,
	})
	e.RevokeOrder(Bid, 1)
	bo := e.ListOrderBook(Bid)
	if len(bo) != 0 {
		t.Fatalf("expected 0 orders in bid order book, got %d", len(bo))
	}
}

// 買賣限價差距過大，買方委託被拒

func TestAskRODLimitAndLimit(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         99,
		Quantity:      20,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         160,
		Quantity:      20,
		OrderType:     Limit,
	})
	if ms != OrderRejected {
		t.Fatalf("expected match status to be OrderRejected, got %d", ms)
	}
	if len(res) != 0 {
		t.Fatalf("expected 0 matched results, got %d", len(res))
	}
	ao := e.ListOrderBook(Bid)
	if len(ao) != 1 {
		t.Fatalf("expected 1 order in bid order book, got %d", len(ao))
	}
	bo := e.ListOrderBook(Ask)
	if len(bo) != 0 {
		t.Fatalf("expected 0 orders in ask order book, got %d", len(bo))
	}
}

// TestAskRODLimitPartialFillPriceCeiling 測試賣方升序迴圈中的
// "priceNode.Price > order.Price { return false }" 守衛條件：
// 買單在 $98 部分成交後，遇到 $100 賣單（高於買方限價 $99）即停止撮合
func TestAskRODLimitPartialFillPriceCeiling(t *testing.T) {
	e := newTestEngine()
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         99,
		Quantity:      10,
		OrderType:     Limit,
	})
	e.ProcessOrder(&MatchingRequest{
		Side:          Bid,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         98,
		Quantity:      20,
		OrderType:     Limit,
	})
	ms, res := e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       3,
		OrderID:       3,
		Price:         99,
		Quantity:      15,
		OrderType:     Limit,
	})
	if ms != OrderPartiallyFilled {
		t.Fatalf("expected OrderPartiallyFilled, got %d", ms)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 matched result (only $98 ask filled), got %d", len(res))
	}
	if res[0].Quantity != 10 {
		t.Fatalf("expected matched quantity 10, got %d", res[0].Quantity)
	}
	// $100 的賣單必須保持不變
	bo := e.ListOrderBook(Bid)
	if len(bo) != 1 {
		t.Fatalf("expected 1 remaining ask order, got %d", len(bo))
	}
	if bo[0].Price != 98 {
		t.Fatalf("expected remaining ask at price 98, got %d", bo[0].Price)
	}
}
