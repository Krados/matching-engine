package engine

import "math"

// Side 是買賣方向，Bid 是買，Ask 是賣
type Side int

const (
	Bid Side = iota + 1 // Bid 是買
	Ask                 // Ask 是賣
)

// OrderStrategy 是訂單策略
// ROD 是當天有效，IOC 是立即成交或取消，FOK 是全部成交或取消
type OrderStrategy int

const (
	ROD OrderStrategy = iota + 1 // ROD: Rest of Day, 當天有效
	IOC                          // IOC: Immediate or Cancel, 立即成交或取消
	FOK                          // FOK: Fill or Kill, 全部成交或取消
)

// OrderType 是訂單類型
// Limit 是限價單，Market 是市價單
type OrderType int

const (
	Limit  OrderType = iota + 1 // 限價單
	Market                      // 市價單
)

const (
	BidMarketPrice = math.MaxUint64 // 市價買單的價格設定為無限大，確保能夠匹配到對手訂單
	AskMarketPrice = 0              // 市價賣單的價格設定為零，確保能夠匹配到對手訂單
)

// MatchStatus 是訂單匹配的結果狀態
type MatchStatus int

const (
	NoOrderFoundInOppositeSide MatchStatus = iota + 1 // 沒有在對手方找到訂單
	OrderFullyFilled                                  // 訂單完全成交
	OrderPartiallyFilled                              // 訂單部分成交
	OrderNotFilled                                    // 訂單未成交
	OrderRejected                                     // 訂單被拒絕
)
