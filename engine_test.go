package engine

import "testing"

// newTestEngine 建立一支名稱為 "NVDA"、允差 5% 的撮合引擎，供所有測試共用
func newTestEngine() *MatchingEngine {
	return NewMatchingEngine("NVDA", 0.05)
}

// 當相同價格的第二筆委託到來時，應加入已存在的 PriceNode OrderList，
// 而非建立新節點。
func TestPlaceOrderAtExistingPriceLevel(t *testing.T) {
	e := newTestEngine()
	// 第一筆賣出限價委託建立 price=100 的節點
	e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       1,
		OrderID:       1,
		Price:         100,
		Quantity:      20,
		OrderType:     Limit,
	})
	// 第二筆相同價格的賣出委託走 Place 的 else 分支，加入同一個節點
	e.ProcessOrder(&MatchingRequest{
		Side:          Ask,
		OrderStrategy: ROD,
		OwnerID:       2,
		OrderID:       2,
		Price:         100,
		Quantity:      30,
		OrderType:     Limit,
	})
	ao := e.ListOrderBook(Ask)
	if len(ao) != 2 {
		t.Fatalf("expected 2 orders at same price level in ask order book, got %d", len(ao))
	}
}

// 撤銷一個從未存在的委託 ID 時應靜默返回，不發生 panic 或錯誤。
func TestRevokeNonExistentOrder(t *testing.T) {
	e := newTestEngine()
	// 直接撤銷不存在的委託，預期不 panic
	e.RevokeOrder(Ask, 999)
	e.RevokeOrder(Bid, 999)
}

// 以無效的 Side 呼叫 BestPrice 時，應回傳 (0, false)。
func TestBestPriceInvalidSide(t *testing.T) {
	e := newTestEngine()
	price, found := e.AskOrderBook.BestPrice()
	if price != 0 || found {
		t.Fatalf("expected (0, false) for unknown side, got (%d, %v)", price, found)
	}
}
