# Matching Engine

一個使用 Go 實作的[股票撮合引擎](https://medium.com/@lll85216070/%E5%8F%88%E5%8F%8C%E5%8F%92%E7%88%86%E5%80%89%E5%95%A6-%E4%BD%BF%E7%94%A8-go-%E5%AF%A6%E4%BD%9C%E4%B8%80%E5%80%8B%E6%90%93%E5%90%88%E5%BC%95%E6%93%8E-ca277ca9354d)（order matching engine），支援雙邊訂單簿、限價/市價單，以及常見委託策略（ROD、IOC、FOK）。

## 專案特色

- 以 `B-Tree` 維護價格層級，撮合與掛單效率高。
- 以 FIFO（先進先出）處理同價位訂單優先序。
- 支援 `Limit`（限價）與 `Market`（市價）訂單。
- 支援 `ROD`、`IOC`、`FOK` 三種訂單策略。
- 支援撤單（Revoke）與訂單簿快照（供測試/偵錯）。
- 內建完整單元測試，涵蓋 ROD/IOC/FOK 主要情境。

## 目錄

- [資料結構與核心模型](#資料結構與核心模型)
- [撮合規則](#撮合規則)
- [訂單策略行為](#訂單策略行為)
- [狀態碼](#狀態碼)
- [API 參考](#api-參考)
- [快速開始](#快速開始)
- [使用範例](#使用範例)
- [批次處理範例](#批次處理範例)
- [執行測試](#執行測試)
- [注意事項](#注意事項)

## 資料結構與核心模型

### MatchingEngine

| 欄位 | 型別 | 說明 |
|------|------|------|
| `Symbol` | `string` | 股票代碼 |
| `AskOrderBook` | `*OrderBook` | 賣方訂單簿 |
| `BidOrderBook` | `*OrderBook` | 買方訂單簿 |
| `BestPrice` | `uint64` | 最近一次成交價格 |

### OrderBook

| 欄位 | 型別 | 說明 |
|------|------|------|
| `Tree` | `*btree.BTree` | 按價格儲存 `PriceNode`，使用 `github.com/google/btree` |
| `AllowPercentage` | `float64` | 允許成交價格偏離比例（價格保護機制） |
| `PriceNode.OrderList` | `*list.List` | 同價位訂單鏈結串列（FIFO） |

### MatchingRequest（送單參數）

| 欄位 | 型別 | 說明 |
|------|------|------|
| `Side` | `Side` | 買賣方向：`Bid`（買）／`Ask`（賣） |
| `OrderStrategy` | `OrderStrategy` | 訂單策略：`ROD`／`IOC`／`FOK` |
| `OrderType` | `OrderType` | 訂單類型：`Limit`（限價）／`Market`（市價） |
| `OwnerID` | `uint64` | 委託人 ID |
| `OrderID` | `uint64` | 委託單 ID（應全域唯一） |
| `Price` | `uint64` | 委託價格；市價買單用 `BidMarketPrice`，市價賣單用 `AskMarketPrice` |
| `Quantity` | `uint64` | 委託數量 |

### MatchedResult（成交回報）

| 欄位 | 型別 | 說明 |
|------|------|------|
| `TakerID` | `uint64` | 主動方委託人 ID |
| `TakerOrderId` | `uint64` | 主動方委託單 ID |
| `OwnerID` | `uint64` | 被動方委託人 ID |
| `OrderID` | `uint64` | 被動方委託單 ID |
| `Price` | `uint64` | 成交價格 |
| `Quantity` | `uint64` | 成交數量 |

## 撮合規則

### 價格優先 + 時間優先

- 買單撮合賣盤時，由最低賣價開始。
- 賣單撮合買盤時，由最高買價開始。
- 同價位按進入順序成交（FIFO）。

### 市價單價格表示

- 市價買單價格使用 `BidMarketPrice = math.MaxUint64`。
- 市價賣單價格使用 `AskMarketPrice = 0`。

### 價格保護機制（AllowPercentage）

建立引擎時可設定允許偏離比例，例如 `0.05` 代表 5%。

- 對買單（Bid）：若對手價位的 `price * (1 - allowPercentage) > order.Price`，訂單會被拒絕。
- 對賣單（Ask）：若對手價位的 `price * (1 + allowPercentage) < order.Price`，訂單會被拒絕。

## 訂單策略行為

### ROD（Rest of Day）

- 可成交部分先成交。
- 若有剩餘量，剩餘部分掛入同邊訂單簿。

### IOC（Immediate or Cancel）

- 只保留立即可成交部分。
- 無法即時成交的剩餘量直接取消，不入簿。

### FOK（Fill or Kill）

- 必須一次全部成交。
- 若無法全部成交，整筆取消，且不產生部分成交結果。

## 狀態碼

引擎輸出狀態（`MatchStatus`）：

- `NoOrderFoundInOppositeSide`：對手盤無可成交訂單。
- `OrderFullyFilled`：完全成交。
- `OrderPartiallyFilled`：部分成交。
- `OrderNotFilled`：未成交（常見於 FOK 無法全部成交）。
- `OrderRejected`：因價格保護等條件拒絕。

## API 參考

### `NewMatchingEngine(symbol string, allowPercentage float64) *MatchingEngine`

建立撮合引擎。`allowPercentage` 為價格保護容忍比例（例如 `0.05` 代表 5%），設為 `0` 表示不啟用保護。

### `ProcessOrder(order *MatchingRequest) (MatchStatus, []*MatchedResult)`

送出一筆委託。回傳撮合狀態與所有成交明細列表。

### `RevokeOrder(side Side, orderId uint64)`

撤銷已掛入簿的委託。若該 `orderId` 不存在，靜默返回，不報錯。

### `ListOrderBook(side Side) []Order`

取得指定方向的訂單簿快照。買盤由高到低排列；賣盤由低到高排列。主要供測試與偵錯使用。

---

## 快速開始

### 1. 安裝依賴

```bash
go mod tidy
```

### 2. 建立引擎

```go
package main

import (
	"fmt"

	engine "github.com/Krados/matching-engine"
)

func main() {
	// 建立 NVDA 撮合引擎，允許價格偏離 5%
	e := engine.NewMatchingEngine("NVDA", 0.05)

	// 掛一筆賣單：99 元、20 股
	e.ProcessOrder(&engine.MatchingRequest{
		Side:          engine.Ask,
		OrderStrategy: engine.ROD,
		OrderType:     engine.Limit,
		OwnerID:       1,
		OrderID:       1001,
		Price:         99,
		Quantity:      20,
	})

	// 送一筆買單：100 元、10 股
	status, matched := e.ProcessOrder(&engine.MatchingRequest{
		Side:          engine.Bid,
		OrderStrategy: engine.IOC,
		OrderType:     engine.Limit,
		OwnerID:       2,
		OrderID:       2001,
		Price:         100,
		Quantity:      10,
	})

	// OrderFullyFilled
	fmt.Println("status:", status)
	// MatchedResult {TakerID: 2, TakerOrderId: 2001, OwnerID: 1, OrderID: 1001, Price: 99, Quantity: 10}
	fmt.Println("matched:", matched)
	// 99
	fmt.Println("best price:", e.BestPrice)
}
```

## 使用範例

### 送單

```go
status, trades := e.ProcessOrder(&engine.MatchingRequest{
	Side:          engine.Bid,
	OrderStrategy: engine.ROD,
	OrderType:     engine.Market,
	OwnerID:       10,
	OrderID:       5001,
	Price:         engine.BidMarketPrice,
	Quantity:      50,
})
```

### 撤單

```go
e.RevokeOrder(engine.Bid, 5001)
```

### 查看訂單簿（偵錯用途）

```go
asks := e.ListOrderBook(engine.Ask)
bids := e.ListOrderBook(engine.Bid)
fmt.Println(asks, bids)
```

## 批次處理範例

`example/matchTestData` 目錄提供一個可直接執行的批次範例，示範如何從文字檔讀取大量委託並依序送入撮合引擎。

### Testdata 格式

每行一筆委託，以 `;` 分隔，共 7 個欄位：

```
orderID;side;orderStrategy;orderType;ownerID;price;quantity
```

| 欄位 | 型別 | 說明 |
|------|------|------|
| `orderID` | uint64 | 委託單 ID |
| `side` | uint64 | `1` = Bid（買）、`2` = Ask（賣） |
| `orderStrategy` | uint64 | `1` = ROD、`2` = IOC、`3` = FOK |
| `orderType` | uint64 | `1` = Limit（限價）、`2` = Market（市價） |
| `ownerID` | uint64 | 委託人 ID |
| `price` | uint64 | 委託價格；市價單由程式自動替換為 `BidMarketPrice` 或 `AskMarketPrice` |
| `quantity` | uint64 | 委託數量 |

範例資料行：

```
736185;1;2;1;495358;104;20
# orderID=736185, Bid, IOC, Limit, ownerID=495358, price=104, qty=20
```

### 執行方式

```bash
go run example/matchTestData/main.go -file testdata/matching_requests.txt
```

### 程式流程

1. 開啟 `testdata/matching_requests_10000.txt`。
2. 逐行解析欄位，市價單自動補上市場價格（`BidMarketPrice` / `AskMarketPrice`）。
3. 呼叫 `e.ProcessOrder(req)` 依序撮合。

---

## 執行測試

```bash
go test -cover ./...
```

目前測試檔包含：

| 檔案 | 說明 |
|------|------|
| `engine_test.go` | 基礎功能：同價位掛單、撤銷不存在委託 |
| `ask_rod_engine_test.go` | 賣出 ROD 策略（市價／限價） |
| `ask_ioc_engine_test.go` | 賣出 IOC 策略（市價／限價） |
| `ask_fok_engine_test.go` | 賣出 FOK 策略（市價／限價） |
| `bid_rod_engine_test.go` | 買入 ROD 策略（市價／限價） |
| `bid_ioc_engine_test.go` | 買入 IOC 策略（市價／限價） |
| `bid_fok_engine_test.go` | 買入 FOK 策略（市價／限價） |

## 注意事項

- 目前程式碼未提供併發安全保證（非 thread-safe），若多 goroutine 同時操作，需自行加鎖。
- `OrderID` 在目前實作中應視為全域唯一，避免不同 side 或價位重複使用造成覆蓋風險。
- `ListOrderBook` 主要用於測試與偵錯，不建議作為正式交易 API 輸出格式。
