# Zoomex Go Client - API Reference

## Compatibility status

The Market, Trade, Position, and Wallet Balance methods use the currently documented Zoomex V3 routes. Public orderbook subscriptions use Zoomex V5 WebSocket endpoints because the V3 public channel is retired. The exported `AssetService` remains a legacy surface and is not verified against the current API: asset operations now use a separate V1 signing scheme and changed request/response contracts.

## Table of Contents

- [Client Configuration](#client-configuration)
- [Market Service](#market-service)
- [Trade Service](#trade-service)
- [Position Service](#position-service)
- [Account Service](#account-service)
- [Asset Service](#asset-service)
- [WebSocket Client](#websocket-client)
- [Types and Constants](#types-and-constants)

## Client Configuration

### Creating a Client

```go
import "github.com/tigusigalpa/zoomex-go"

// Basic client (mainnet, no authentication)
client := zoomex.NewClient()

// Testnet client with authentication
client := zoomex.NewClient(
    zoomex.WithTestnet(true),
    zoomex.WithAPIKey("your-api-key"),
    zoomex.WithSecretKey("your-secret-key"),
)

// Custom configuration
client := zoomex.NewClient(
    zoomex.WithBaseURL("https://custom-url.com"),
    zoomex.WithRecvWindow(10000),
    zoomex.WithHTTPClient(customHTTPClient),
)
```

### Client Options

- `WithTestnet(bool)` - Use testnet endpoints
- `WithAPIKey(string)` - Set API key for authentication
- `WithSecretKey(string)` - Set secret key for authentication
- `WithBaseURL(string)` - Set custom base URL
- `WithRecvWindow(int64)` - Set receive window (default: 5000ms)
- `WithHTTPClient(*http.Client)` - Use custom HTTP client

## Market Service

### GetServerTime

Get Zoomex server time.

```go
serverTime, err := client.Market.GetServerTime(ctx)
```

**Response:**
```go
type ServerTimeResponse struct {
    TimeSecond string
    TimeNano   string
}
```

### GetKline

Get candlestick data.

```go
klines, err := client.Market.GetKline(ctx, &zoomex.GetKlineRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    Interval: zoomex.Interval1h,
    Limit:    100,
})
```

**Request:**
```go
type GetKlineRequest struct {
    Category Category
    Symbol   string
    Interval Interval
    Start    int64  // Optional
    End      int64  // Optional
    Limit    int    // Optional
}
```

### GetTickers

Get ticker information.

```go
tickers, err := client.Market.GetTickers(ctx, &zoomex.GetTickersRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
})
```

### GetInstrumentsInfo

Get instrument specifications.

```go
instruments, err := client.Market.GetInstrumentsInfo(ctx, &zoomex.GetInstrumentsInfoRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
})
```

### GetOrderbook

Get orderbook data.

```go
orderbook, err := client.Market.GetOrderbook(ctx, &zoomex.GetOrderbookRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    Limit:    50,
})
```

## Trade Service

### PlaceOrder

Place a new order.

```go
order, err := client.Trade.PlaceOrder(ctx, &zoomex.PlaceOrderRequest{
    Category:    zoomex.CategoryLinear,
    Symbol:      "BTCUSDT",
    Side:        zoomex.OrderSideBuy,
    OrderType:   zoomex.OrderTypeLimit,
    Qty:         "0.001",
    Price:       "30000",
    TimeInForce: zoomex.TimeInForceGTC,
})
```

**Request:**
```go
type PlaceOrderRequest struct {
    Category       Category
    Symbol         string
    Side           OrderSide
    OrderType      OrderType
    Qty            string
    Price          string      // Optional for market orders
    TimeInForce    TimeInForce // Optional
    OrderLinkID    string      // Optional
    ReduceOnly     bool        // Optional
    CloseOnTrigger bool        // Optional
    TakeProfit     string      // Optional
    StopLoss       string      // Optional
    TpTriggerBy    string      // Optional
    SlTriggerBy    string      // Optional
    PositionIdx    int         // Optional
}
```

### AmendOrder

Modify an existing order.

```go
amended, err := client.Trade.AmendOrder(ctx, &zoomex.AmendOrderRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    OrderID:  "order-id",
    Price:    "31000",
    Qty:      "0.002",
})
```

### CancelOrder

Cancel an order.

```go
cancelled, err := client.Trade.CancelOrder(ctx, &zoomex.CancelOrderRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    OrderID:  "order-id",
})
```

### GetOpenOrders

Get all open orders.

```go
orders, err := client.Trade.GetOpenOrders(ctx, &zoomex.GetOpenOrdersRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    Limit:    50,
})
```

### GetOrderHistory

Get historical orders.

```go
history, err := client.Trade.GetOrderHistory(ctx, &zoomex.GetOrderHistoryRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    Limit:    50,
})
```

### GetTradeHistory

Get execution history.

```go
trades, err := client.Trade.GetTradeHistory(ctx, &zoomex.GetTradeHistoryRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
    Limit:    50,
})
```

## Position Service

### GetPositionInfo

Get position information.

```go
positions, err := client.Position.GetPositionInfo(ctx, &zoomex.GetPositionInfoRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
})
```

### SetLeverage

Set position leverage.

```go
leverage, err := client.Position.SetLeverage(ctx, &zoomex.SetLeverageRequest{
    Category:     zoomex.CategoryLinear,
    Symbol:       "BTCUSDT",
    BuyLeverage:  "10",
    SellLeverage: "10",
})
```

### SetMarginMode

Set the account-wide isolated or cross margin mode.

```go
result, err := client.Position.SetMarginMode(ctx, &zoomex.SetMarginModeRequest{
    SetMarginMode: zoomex.MarginModeIsolated,
})
```

`SwitchIsolated` remains as a source-compatible wrapper. `SetRiskLimit` is retired by Zoomex; call `ConfirmNewRiskLimit` after the exchange has marked a position reduce-only.

### SetTradingStop

Set take profit and stop loss.

```go
tpsl, err := client.Position.SetTradingStop(ctx, &zoomex.SetTradingStopRequest{
    Category:   zoomex.CategoryLinear,
    Symbol:     "BTCUSDT",
    TakeProfit: "50000",
    StopLoss:   "25000",
    TpSlMode:   zoomex.TpSlModeFull,
})
```

## Account Service

### GetWalletBalance

Get wallet balance.

```go
balance, err := client.Account.GetWalletBalance(ctx, &zoomex.GetWalletBalanceRequest{
    AccountType: zoomex.AccountTypeUnified,
    Coin:        "USDT", // Optional
})
```

## Asset Service

### GetCoinInfo

Get coin information.

```go
coinInfo, err := client.Asset.GetCoinInfo(ctx, &zoomex.GetCoinInfoRequest{
    Coin: "USDT",
})
```

### GetAllCoinsBalance

Get balance for all coins.

```go
balance, err := client.Asset.GetAllCoinsBalance(ctx, &zoomex.GetAllCoinsBalanceRequest{
    AccountType: zoomex.AccountTypeContract,
})
```

### GetDepositRecords

Get deposit history.

```go
deposits, err := client.Asset.GetDepositRecords(ctx, &zoomex.GetDepositRecordsRequest{
    Coin:  "USDT",
    Limit: 50,
})
```

### GetWithdrawalRecords

Get withdrawal history.

```go
withdrawals, err := client.Asset.GetWithdrawalRecords(ctx, &zoomex.GetWithdrawalRecordsRequest{
    Coin:  "USDT",
    Limit: 50,
})
```

### Withdraw

Create a withdrawal.

```go
withdrawal, err := client.Asset.Withdraw(ctx, &zoomex.WithdrawRequest{
    Coin:      "USDT",
    Chain:     "ETH",
    Address:   "0x...",
    Amount:    "100",
    Timestamp: time.Now().UnixMilli(),
})
```

## WebSocket Client

### Creating a WebSocket Client

```go
// Public WebSocket
ws := zoomex.NewWebSocket(zoomex.WithTestnet(true))

// Private WebSocket
ws := zoomex.NewWebSocket(
    zoomex.WithTestnet(true),
    zoomex.WithAPIKey("your-api-key"),
    zoomex.WithSecretKey("your-secret-key"),
)
```

### SubscribeOrderbook

Subscribe to orderbook updates (public).

```go
err := ws.SubscribeOrderbookWithCategory(zoomex.CategoryLinear, "BTCUSDT", func(data *zoomex.OrderbookData) {
    fmt.Printf("Orderbook: %+v\n", data)
})
```

### SubscribeOrder

Subscribe to order updates (private).

```go
err := ws.SubscribeOrder(func(data *zoomex.OrderUpdateData) {
    fmt.Printf("Order: %+v\n", data)
})
```

### SubscribePosition

Subscribe to position updates (private).

```go
err := ws.SubscribePosition(func(data *zoomex.PositionUpdateData) {
    fmt.Printf("Position: %+v\n", data)
})
```

### SubscribeExecution

Subscribe to execution updates (private).

```go
err := ws.SubscribeExecution(func(data *zoomex.ExecutionUpdateData) {
    fmt.Printf("Execution: %+v\n", data)
})
```

### SubscribeWallet

Subscribe to wallet updates (private).

```go
err := ws.SubscribeWallet(func(data *zoomex.WalletUpdateData) {
    fmt.Printf("Wallet: %+v\n", data)
})
```

### Close WebSocket

```go
err := ws.Close()
```

## Types and Constants

### Category

```go
const (
    CategoryLinear  Category = "linear"
    CategoryInverse Category = "inverse"
    CategorySpot    Category = "spot"
    CategoryOption  Category = "option"
)
```

### OrderSide

```go
const (
    OrderSideBuy  OrderSide = "Buy"
    OrderSideSell OrderSide = "Sell"
)
```

### OrderType

```go
const (
    OrderTypeLimit  OrderType = "Limit"
    OrderTypeMarket OrderType = "Market"
)
```

### TimeInForce

```go
const (
    TimeInForceGTC TimeInForce = "GTC"  // Good Till Cancel
    TimeInForceIOC TimeInForce = "IOC"  // Immediate or Cancel
    TimeInForceFOK TimeInForce = "FOK"  // Fill or Kill
    TimeInForcePostOnly TimeInForce = "PostOnly"
)
```

### OrderStatus

```go
const (
    OrderStatusNew             OrderStatus = "New"
    OrderStatusPartiallyFilled OrderStatus = "PartiallyFilled"
    OrderStatusFilled          OrderStatus = "Filled"
    OrderStatusCancelled       OrderStatus = "Cancelled"
    OrderStatusRejected        OrderStatus = "Rejected"
)
```

### MarginMode

```go
const (
    MarginModeIsolated MarginMode = "ISOLATED_MARGIN"
    MarginModeCross    MarginMode = "REGULAR_MARGIN"
)
```

### AccountType

```go
const (
    AccountTypeContract AccountType = "CONTRACT"
    AccountTypeSpot     AccountType = "SPOT"
    AccountTypeFund     AccountType = "FUND"
)
```

### Interval (Kline)

```go
const (
    Interval1m   Interval = "1"    // 1 minute
    Interval3m   Interval = "3"    // 3 minutes
    Interval5m   Interval = "5"    // 5 minutes
    Interval15m  Interval = "15"   // 15 minutes
    Interval30m  Interval = "30"   // 30 minutes
    Interval1h   Interval = "60"   // 1 hour
    Interval2h   Interval = "120"  // 2 hours
    Interval4h   Interval = "240"  // 4 hours
    Interval6h   Interval = "360"  // 6 hours
    Interval12h  Interval = "720"  // 12 hours
    Interval1d   Interval = "D"    // 1 day
    Interval1w   Interval = "W"    // 1 week
    Interval1M   Interval = "M"    // 1 month
)
```

## Error Handling

All methods return an error as the second return value. Always check for errors:

```go
result, err := client.Market.GetTickers(ctx, req)
if err != nil {
    // Handle error
    log.Printf("Error: %v", err)
    return
}
// Use result
```

API errors include the error code and message from Zoomex:

```go
var apiErr *zoomex.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.RetCode, apiErr.RetMsg)
}
```

## Context Support

All REST API methods accept a `context.Context` parameter for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

result, err := client.Market.GetTickers(ctx, req)
```

## Best Practices

1. **Always check errors**: Never ignore error return values
2. **Use contexts**: Implement timeouts and cancellation
3. **Secure credentials**: Use environment variables for API keys
4. **Test on testnet**: Always test on testnet before mainnet
5. **Handle rate limits**: Implement appropriate delays between requests
6. **Close WebSocket**: Always close WebSocket connections when done
7. **Validate inputs**: Ensure request parameters are valid before sending

## Additional Resources

- [Zoomex API Documentation](https://zoomexglobal.github.io/docs/v3/intro)
- [GitHub Repository](https://github.com/tigusigalpa/zoomex-go)
- [Examples Directory](./examples)
