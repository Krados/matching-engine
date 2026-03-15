package engine

import (
	"container/list"

	"github.com/google/btree"
)

type MatchingEngine struct {
	Symbol       string
	BestPrice    uint64
	AskOrderBook *OrderBook
	BidOrderBook *OrderBook
}

type MatchingRequest struct {
	Side          Side          // 買賣方向
	OrderStrategy OrderStrategy // 訂單策略
	OrderType     OrderType     // 訂單類型
	OwnerID       uint64        // 使用者 ID
	OrderID       uint64        // 使用者訂單 ID
	Price         uint64        // 使用者要求的價格
	Quantity      uint64        // 使用者要求的數量
}

type MatchedResult struct {
	TakerID      uint64 // 使用者 ID
	TakerOrderId uint64 // 使用者訂單 ID
	OwnerID      uint64 // 對手使用者 ID
	OrderID      uint64 // 對手使用者訂單 ID
	Price        uint64 // 成交價格
	Quantity     uint64 // 成交數量
}

type OrderBook struct {
	Side            Side
	Tree            *btree.BTree
	AllowPercentage float64
	m               map[uint64]*NodeElem
}

type PriceNode struct {
	Price     uint64
	OrderList *list.List
}

// Less implements [btree.Item].
func (o *PriceNode) Less(than btree.Item) bool {
	return o.Price < than.(*PriceNode).Price
}

type Order struct {
	Side      Side
	OrderType OrderType
	OwnerID   uint64
	OrderID   uint64
	Price     uint64
	Quantity  uint64
}

type NodeElem struct {
	Node *PriceNode
	Elem *list.Element
}

type NeedRestoreElem struct {
	Elem     *list.Element
	Quantity uint64
}

func NewOrderBook(side Side, allowPercentage float64) *OrderBook {
	return &OrderBook{
		Side:            side,
		Tree:            btree.New(32),
		AllowPercentage: allowPercentage,
		m:               make(map[uint64]*NodeElem),
	}
}

func (o *OrderBook) BestPrice() (uint64, bool) {
	switch o.Side {
	case Bid:
		item := o.Tree.Max()
		if item != nil {
			return item.(*PriceNode).Price, true
		}
	case Ask:
		item := o.Tree.Min()
		if item != nil {
			return item.(*PriceNode).Price, true
		}
	}
	return 0, false

}

func (o *OrderBook) Match(order *MatchingRequest) (ms MatchStatus, res []*MatchedResult) {
	if o.Tree.Len() == 0 {
		return NoOrderFoundInOppositeSide, nil
	}
	var need uint64 = order.Quantity
	matchedOrder := make([]*MatchedResult, 0)
	needDeleteElems := make([]*NodeElem, 0)
	needRestoreElems := make([]*NeedRestoreElem, 0)
	if order.Side == Bid {
		bPrice, found := o.BestPrice()
		if found {
			lowestPrice := uint64(float64(bPrice) * (1 - o.AllowPercentage))
			if lowestPrice > order.Price {
				return OrderRejected, nil
			}
		}
		o.Tree.Ascend(func(item btree.Item) bool {
			priceNode := item.(*PriceNode)
			if priceNode.Price == AskMarketPrice && order.OrderType == Market {
				return false
			}
			if priceNode.Price > order.Price {
				return false
			}
			for l := priceNode.OrderList.Front(); l != nil; l = l.Next() {
				currentOrder := l.Value.(*Order)
				quantity := currentOrder.Quantity
				price := priceNode.Price
				if currentOrder.OrderType == Market {
					price = order.Price
				}
				if need >= quantity {
					currentOrder.Quantity = 0
					needDeleteElems = append(needDeleteElems, &NodeElem{
						Node: priceNode,
						Elem: l,
					})
					needRestoreElems = append(needRestoreElems, &NeedRestoreElem{
						Elem:     l,
						Quantity: quantity,
					})
					need -= quantity
					matchedOrder = append(matchedOrder, &MatchedResult{
						TakerID:      order.OwnerID,
						TakerOrderId: order.OrderID,
						OwnerID:      currentOrder.OwnerID,
						OrderID:      currentOrder.OrderID,
						Price:        price,
						Quantity:     quantity,
					})
					continue
				} else {
					needRestoreElems = append(needRestoreElems, &NeedRestoreElem{
						Elem:     l,
						Quantity: need,
					})
					currentOrder.Quantity -= need
					matchedOrder = append(matchedOrder, &MatchedResult{
						TakerID:      order.OwnerID,
						TakerOrderId: order.OrderID,
						OwnerID:      currentOrder.OwnerID,
						OrderID:      currentOrder.OrderID,
						Price:        price,
						Quantity:     need,
					})
					need = 0
					break
				}
			}

			return need > 0
		})
	} else if order.Side == Ask {
		bPrice, found := o.BestPrice()
		if found {
			highestPrice := uint64(float64(bPrice) * (1 + o.AllowPercentage))
			// 出現溢位
			if bPrice == BidMarketPrice && highestPrice < bPrice {
				highestPrice = bPrice
			}
			if highestPrice < order.Price {
				return OrderRejected, nil
			}
		}
		o.Tree.Descend(func(item btree.Item) bool {
			priceNode := item.(*PriceNode)
			if priceNode.Price == BidMarketPrice && order.OrderType == Market {
				return false
			}
			if priceNode.Price < order.Price {
				return false
			}
			for l := priceNode.OrderList.Front(); l != nil; l = l.Next() {
				currentOrder := l.Value.(*Order)
				quantity := currentOrder.Quantity
				price := priceNode.Price
				if currentOrder.OrderType == Market {
					price = order.Price
				}
				if need >= quantity {
					currentOrder.Quantity = 0
					needDeleteElems = append(needDeleteElems, &NodeElem{
						Node: priceNode,
						Elem: l,
					})
					needRestoreElems = append(needRestoreElems, &NeedRestoreElem{
						Elem:     l,
						Quantity: quantity,
					})
					need -= quantity
					matchedOrder = append(matchedOrder, &MatchedResult{
						TakerID:      order.OwnerID,
						TakerOrderId: order.OrderID,
						OwnerID:      currentOrder.OwnerID,
						OrderID:      currentOrder.OrderID,
						Price:        price,
						Quantity:     quantity,
					})
					continue
				} else {
					needRestoreElems = append(needRestoreElems, &NeedRestoreElem{
						Elem:     l,
						Quantity: need,
					})
					currentOrder.Quantity -= need
					matchedOrder = append(matchedOrder, &MatchedResult{
						TakerID:      order.OwnerID,
						TakerOrderId: order.OrderID,
						OwnerID:      currentOrder.OwnerID,
						OrderID:      currentOrder.OrderID,
						Price:        price,
						Quantity:     need,
					})
					need = 0
					break
				}
			}
			return need > 0
		})
	}

	if order.OrderStrategy == FOK && need > 0 {
		for i := 0; i < len(needRestoreElems); i++ {
			needRestoreElems[i].Elem.Value.(*Order).Quantity = needRestoreElems[i].Quantity
		}
		return OrderNotFilled, nil
	}

	for i := 0; i < len(needDeleteElems); i++ {
		priceNode := needDeleteElems[i].Node
		priceNode.OrderList.Remove(needDeleteElems[i].Elem)
		if priceNode.OrderList.Len() == 0 {
			o.Tree.Delete(priceNode)
		}
	}

	if need > 0 && len(matchedOrder) == 0 {
		return NoOrderFoundInOppositeSide, nil
	}

	if need > 0 {
		order.Quantity = need
		return OrderPartiallyFilled, matchedOrder
	}

	return OrderFullyFilled, matchedOrder
}

func (o *OrderBook) Place(order *MatchingRequest) {
	item := o.Tree.Get(&PriceNode{Price: order.Price})
	if item == nil {
		l := list.New()
		newElem := l.PushBack(&Order{
			OrderType: order.OrderType,
			OwnerID:   order.OwnerID,
			Quantity:  order.Quantity,
			OrderID:   order.OrderID,
			Price:     order.Price,
			Side:      order.Side,
		})
		pn := &PriceNode{
			Price:     order.Price,
			OrderList: l,
		}
		o.Tree.ReplaceOrInsert(pn)
		o.m[order.OrderID] = &NodeElem{
			Node: pn,
			Elem: newElem,
		}
	} else {
		priceNode := item.(*PriceNode)
		newElem := priceNode.OrderList.PushBack(&Order{
			OrderType: order.OrderType,
			OwnerID:   order.OwnerID,
			Quantity:  order.Quantity,
			OrderID:   order.OrderID,
			Price:     order.Price,
			Side:      order.Side,
		})
		o.m[order.OrderID] = &NodeElem{
			Node: priceNode,
			Elem: newElem,
		}
	}
}

func (o *OrderBook) Revoke(orderId uint64) {
	nde, exist := o.m[orderId]
	if !exist {
		return
	}
	nde.Node.OrderList.Remove(nde.Elem)
	if nde.Node.OrderList.Len() == 0 {
		o.Tree.Delete(nde.Node)
	}
	delete(o.m, orderId)
}

func NewMatchingEngine(symbol string, allowPercentage float64) *MatchingEngine {
	return &MatchingEngine{
		Symbol:       symbol,
		AskOrderBook: NewOrderBook(Ask, allowPercentage),
		BidOrderBook: NewOrderBook(Bid, allowPercentage),
	}
}

// ListOrderBook 列出指定買賣方向的訂單簿狀態，主要用於測試驗證
func (e *MatchingEngine) ListOrderBook(side Side) []Order {
	res := make([]Order, 0)
	if side == Bid {
		e.BidOrderBook.Tree.Descend(func(item btree.Item) bool {
			priceNode := item.(*PriceNode)
			for o := priceNode.OrderList.Front(); o != nil; o = o.Next() {
				order := o.Value.(*Order)
				res = append(res, *order)
			}
			return true
		})
		return res
	}
	e.AskOrderBook.Tree.Ascend(func(item btree.Item) bool {
		priceNode := item.(*PriceNode)
		for o := priceNode.OrderList.Front(); o != nil; o = o.Next() {
			order := o.Value.(*Order)
			res = append(res, *order)
		}
		return true
	})
	return res
}

func (e *MatchingEngine) ProcessOrder(order *MatchingRequest) (MatchStatus, []*MatchedResult) {
	var targetOb *OrderBook
	var selfOb *OrderBook
	if order.Side == Bid {
		targetOb = e.AskOrderBook
		selfOb = e.BidOrderBook
	} else {
		targetOb = e.BidOrderBook
		selfOb = e.AskOrderBook
	}
	ms, res := targetOb.Match(order)
	if (ms == NoOrderFoundInOppositeSide ||
		ms == OrderPartiallyFilled) && order.OrderStrategy == ROD {
		selfOb.Place(order)
	}
	if len(res) > 0 {
		e.BestPrice = res[len(res)-1].Price
	}

	return ms, res
}

func (e *MatchingEngine) RevokeOrder(side Side, orderId uint64) {
	if side == Bid {
		e.BidOrderBook.Revoke(orderId)
	} else {
		e.AskOrderBook.Revoke(orderId)
	}
}
