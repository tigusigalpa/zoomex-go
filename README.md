# Zoomex Go

![Zoomex Go](https://i.postimg.cc/YqDcCHvh/zoomex-golang-hero-banner.jpg)

[![CI](https://github.com/tigusigalpa/zoomex-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/zoomex-go/actions/workflows/ci.yml)
[![Tests](https://github.com/tigusigalpa/zoomex-go/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/zoomex-go/actions/workflows/test.yml)
[![Codecov](https://codecov.io/gh/tigusigalpa/zoomex-go/graph/badge.svg)](https://codecov.io/gh/tigusigalpa/zoomex-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/tigusigalpa/zoomex-go.svg)](https://pkg.go.dev/github.com/tigusigalpa/zoomex-go)
[![Go version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)](LICENSE)

`zoomex-go` is a typed Go client for the Zoomex trading API. It handles request signing, authentication headers, JSON decoding, and WebSocket connection management, leaving your application to focus on trading logic or market data.

It is designed for trading bots, market-data collectors, portfolio dashboards, and applications that react to real-time orderbook or account events. Mainnet and testnet are supported, as are spot, linear, and inverse market categories where Zoomex exposes them.

> [!WARNING]
> Examples that create or cancel orders make real API calls when supplied with valid credentials. Start on testnet, use a dedicated API key with minimal permissions, and validate every symbol, size, price, and leverage setting before trading.

> [!IMPORTANT]
> `Market`, `Trade`, `Position`, and wallet-balance methods target verified Zoomex V3 REST routes. Public orderbook streams use Zoomex V5 WebSocket routes because V3 public WebSocket channels are retired. `AssetService` remains for source compatibility, but its V1 migration has not been verified; do not use it for new integrations yet.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Connect safely](#connect-safely)
- [REST examples](#rest-examples)
- [WebSocket examples](#websocket-examples)
- [Errors, timeouts, and retries](#errors-timeouts-and-retries)
- [API coverage](#api-coverage)
- [Configuration](#configuration)
- [Examples and documentation](#examples-and-documentation)

## Install

Requires Go 1.21 or newer.

```bash
go get github.com/tigusigalpa/zoomex-go
```

```go
import zoomex "github.com/tigusigalpa/zoomex-go"
```

## Quick start

Public market-data methods require no credentials. This complete program reads the latest linear BTCUSDT price.

```go
package main

import (
	"context"
	"fmt"
	"log"

	zoomex "github.com/tigusigalpa/zoomex-go"
)

func main() {
	client := zoomex.NewClient()
	tickers, err := client.Market.GetTickers(context.Background(), &zoomex.GetTickersRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
	})
	if err != nil {
		log.Fatal(err)
	}
	if len(tickers.List) == 0 {
		log.Fatal("no ticker was returned")
	}

	ticker := tickers.List[0]
	fmt.Printf("%s last price: %s\n", ticker.Symbol, ticker.LastPrice)
}
```

Prices and quantities are represented as strings. Keep them as decimal strings, or use a decimal package, rather than converting them to `float64` and introducing rounding errors.

## Connect safely

Develop against testnet first. Read keys from the environment or a secrets manager; never commit them to source control.

```bash
export ZOOMEX_API_KEY="your-testnet-key"
export ZOOMEX_SECRET_KEY="your-testnet-secret"
```

```go
apiKey := os.Getenv("ZOOMEX_API_KEY")
secretKey := os.Getenv("ZOOMEX_SECRET_KEY")
if apiKey == "" || secretKey == "" {
	log.Fatal("ZOOMEX_API_KEY and ZOOMEX_SECRET_KEY must be set")
}

client := zoomex.NewClient(
	zoomex.WithTestnet(true),
	zoomex.WithAPIKey(apiKey),
	zoomex.WithSecretKey(secretKey),
)
```

The client signs private REST requests and creates the required `X-BAPI-*` headers automatically.

| Environment | REST | Private WebSocket | Public WebSocket |
|---|---|---|---|
| Mainnet | `https://openapi.zoomex.com` | `wss://stream.zoomex.com/v3/private` | `wss://stream.zoomex.com/v5/public/{category}` |
| Testnet | `https://openapi-testnet.zoomex.com` | `wss://stream-testnet.zoomex.com/v3/private` | `wss://stream-testnet.zoomex.com/v5/public/{category}` |

## REST examples

Every REST method accepts a `context.Context`. Use a deadline in production; see [Errors, timeouts, and retries](#errors-timeouts-and-retries).

### Inspect an instrument before trading

Fetch the instrument metadata before calculating an order. It contains the tick size, quantity step, and leverage limits that your order should obey.

```go
instruments, err := client.Market.GetInstrumentsInfo(ctx, &zoomex.GetInstrumentsInfoRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
})
if err != nil {
	return err
}
if len(instruments.List) == 0 {
	return fmt.Errorf("BTCUSDT was not found")
}

instrument := instruments.List[0]
fmt.Printf("price step: %s, quantity step: %s, max leverage: %s\n",
	instrument.PriceFilter.TickSize,
	instrument.LotSizeFilter.QtyStep,
	instrument.LeverageFilter.MaxLeverage,
)
```

### Fetch candles and an orderbook snapshot

```go
klines, err := client.Market.GetKline(ctx, &zoomex.GetKlineRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
	Interval: zoomex.Interval1h,
	Limit:    24,
})
if err != nil {
	return err
}
fmt.Printf("received %d one-hour candles\n", len(klines.List))

book, err := client.Market.GetOrderbook(ctx, &zoomex.GetOrderbookRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
	Limit:    50,
})
if err != nil {
	return err
}
if len(book.Bids) > 0 && len(book.Bids[0]) >= 2 {
	fmt.Printf("best bid: %s for %s\n", book.Bids[0][0], book.Bids[0][1])
}
```

For continuously changing prices, use the public WebSocket stream instead of polling this endpoint.

### Read a unified wallet balance

This is a private endpoint and therefore needs the authenticated client created above.

```go
wallets, err := client.Account.GetWalletBalance(ctx, &zoomex.GetWalletBalanceRequest{
	AccountType: zoomex.AccountTypeUnified,
	Coin:        "USDT", // omit to receive all available coins
})
if err != nil {
	return err
}
if len(wallets.List) == 0 {
	return fmt.Errorf("no wallet balances returned")
}

for _, coin := range wallets.List[0].Coin {
	fmt.Printf("%s: wallet=%s, available=%s\n",
		coin.Coin, coin.WalletBalance, coin.AvailableToWithdraw)
}
```

### Place, inspect, and cancel a testnet order

This example creates a real order. Use testnet credentials until your risk controls are ready.

```go
created, err := client.Trade.PlaceOrder(ctx, &zoomex.PlaceOrderRequest{
	Category:    zoomex.CategoryLinear,
	Symbol:      "BTCUSDT",
	Side:        zoomex.OrderSideBuy,
	OrderType:   zoomex.OrderTypeLimit,
	Qty:         "0.001",
	Price:       "30000",
	TimeInForce: zoomex.TimeInForcePostOnly,
	OrderLinkID: "example-order-001", // useful for reconciliation
})
if err != nil {
	return err
}
fmt.Println("created order:", created.OrderID)

openOrders, err := client.Trade.GetOpenOrders(ctx, &zoomex.GetOpenOrdersRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
	OrderID:  created.OrderID,
})
if err != nil {
	return err
}
fmt.Printf("matching open orders: %d\n", len(openOrders.List))

_, err = client.Trade.CancelOrder(ctx, &zoomex.CancelOrderRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
	OrderID:  created.OrderID,
})
if err != nil {
	return err
}
```

### Set margin mode, leverage, and a trading stop

Margin mode is account-wide. Leverage and take-profit/stop-loss settings are symbol-specific.

```go
_, err := client.Position.SetMarginMode(ctx, &zoomex.SetMarginModeRequest{
	SetMarginMode: zoomex.MarginModeIsolated,
})
if err != nil {
	return err
}

_, err = client.Position.SetLeverage(ctx, &zoomex.SetLeverageRequest{
	Category:     zoomex.CategoryLinear,
	Symbol:       "BTCUSDT",
	BuyLeverage:  "3",
	SellLeverage: "3",
})
if err != nil {
	return err
}

_, err = client.Position.SetTradingStop(ctx, &zoomex.SetTradingStopRequest{
	Category:    zoomex.CategoryLinear,
	Symbol:      "BTCUSDT",
	TakeProfit:  "50000",
	StopLoss:    "25000",
	TpSlMode:    zoomex.TpSlModeFull,
	PositionIdx: 0,
})
if err != nil {
	return err
}
```

## WebSocket examples

Callbacks execute on the connection's read goroutine. Keep them short: send updates to a channel or queue if processing may block.

### Stream a public orderbook

Public streams need no credentials. `SubscribeOrderbook` remains available for linear markets; use `SubscribeOrderbookWithCategory` when the category matters.

```go
ws := zoomex.NewWebSocket(zoomex.WithTestnet(true))
defer ws.Close()

err := ws.SubscribeOrderbookWithCategory(
	zoomex.CategoryLinear,
	"BTCUSDT",
	func(update *zoomex.OrderbookData) {
		if len(update.Bids) > 0 && len(update.Bids[0]) >= 2 {
			log.Printf("%s best bid: %s for %s", update.Symbol, update.Bids[0][0], update.Bids[0][1])
		}
	},
)
if err != nil {
	log.Fatal(err)
}

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
defer stop()
<-ctx.Done()
```

Valid public categories are `zoomex.CategorySpot`, `zoomex.CategoryLinear`, and `zoomex.CategoryInverse`.

### Subscribe to private account updates

Private streams authenticate with the same API key and secret as REST. Authentication is confirmed before the subscription method returns.

```go
ws := zoomex.NewWebSocket(
	zoomex.WithTestnet(true),
	zoomex.WithAPIKey(os.Getenv("ZOOMEX_API_KEY")),
	zoomex.WithSecretKey(os.Getenv("ZOOMEX_SECRET_KEY")),
)
defer ws.Close()

if err := ws.SubscribeOrder(func(update *zoomex.OrderUpdateData) {
	log.Printf("order %s is now %s", update.OrderID, update.OrderStatus)
}); err != nil {
	log.Fatal(err)
}

if err := ws.SubscribeWallet(func(update *zoomex.WalletUpdateData) {
	log.Printf("%s wallet equity: %s", update.AccountType, update.TotalEquity)
}); err != nil {
	log.Fatal(err)
}

// SubscribePosition and SubscribeExecution work in the same way.
```

Call `Close` during graceful shutdown. If a connection drops, call the appropriate subscription method again to establish a new connection and restore the registered topics.

## Errors, timeouts, and retries

Use a context deadline for each logical operation. You can also supply an `http.Client` with a transport-level timeout.

```go
httpClient := &http.Client{Timeout: 10 * time.Second}
client := zoomex.NewClient(
	zoomex.WithTestnet(true),
	zoomex.WithHTTPClient(httpClient),
)

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

tickers, err := client.Market.GetTickers(ctx, &zoomex.GetTickersRequest{
	Category: zoomex.CategoryLinear,
	Symbol:   "BTCUSDT",
})
if err != nil {
	var apiErr *zoomex.APIError
	if errors.As(err, &apiErr) {
		log.Printf("Zoomex rejected the request: HTTP=%d code=%d message=%s",
			apiErr.StatusCode, apiErr.RetCode, apiErr.RetMsg)
		return
	}
	return // timeout, connection, or JSON-decoding error
}

fmt.Println(tickers.List)
```

`APIError` is returned when Zoomex responds with a non-zero `retCode` or a non-success HTTP status. The client does not retry requests automatically; choose retry and backoff behaviour that is safe for your workflow, especially for order creation.

## API coverage

| Area | Authentication | Status | Typical entry point |
|---|---|---|---|
| Market data | No | Verified V3 REST | `client.Market.GetTickers` |
| Orders and executions | Yes | Verified V3 REST | `client.Trade.PlaceOrder` |
| Positions and margin | Yes | Verified V3 REST | `client.Position.GetPositionInfo` |
| Unified wallet balance | Yes | Verified V3 REST | `client.Account.GetWalletBalance` |
| Public orderbook | No | V5 WebSocket | `ws.SubscribeOrderbookWithCategory` |
| Private order, position, execution, and wallet streams | Yes | V3 WebSocket | `ws.SubscribeOrder` |
| Asset and transfer operations | Yes | Legacy; not verified for new integrations | `client.Asset` |

`SwitchIsolated` is preserved for source compatibility and delegates to `SetMarginMode`. Zoomex has retired `SetRiskLimit`; use `ConfirmNewRiskLimit` after Zoomex marks a position reduce-only.

## Configuration

REST and WebSocket clients accept the same functional options.

```go
client := zoomex.NewClient(
	zoomex.WithTestnet(true),                 // testnet; mainnet is the default
	zoomex.WithAPIKey("your-api-key"),        // required for private endpoints
	zoomex.WithSecretKey("your-secret-key"),  // required for private endpoints
	zoomex.WithRecvWindow(10_000),            // milliseconds; default is 5,000
	zoomex.WithHTTPClient(customHTTPClient),
)
```

| Option | Purpose |
|---|---|
| `WithTestnet(bool)` | Switch between testnet and mainnet. |
| `WithAPIKey(string)` | Set the API key for private REST or WebSocket calls. |
| `WithSecretKey(string)` | Set the secret used to sign private requests. |
| `WithRecvWindow(int64)` | Set the allowed clock drift in milliseconds for signed REST requests. |
| `WithHTTPClient(*http.Client)` | Provide a client with your timeout, proxy, or transport settings. |
| `WithBaseURL(string)` | Override the REST URL, mainly for testing or a compatible gateway. |

## Examples and documentation

Runnable programs live in [`examples/`](examples):

| Example | What it demonstrates |
|---|---|
| [`rest_market`](examples/rest_market) | Time, tickers, candles, instruments, and REST orderbook snapshots. |
| [`rest_account`](examples/rest_account) | Unified wallet balance. |
| [`rest_position`](examples/rest_position) | Position lookup, margin mode, leverage, and trading stops. |
| [`rest_trading`](examples/rest_trading) | Create, inspect, amend, cancel, and review orders. Uses credentials. |
| [`websocket_public`](examples/websocket_public) | Public linear orderbook updates. |
| [`websocket_private`](examples/websocket_private) | Private order, position, execution, and wallet updates. Uses credentials. |

For the full method and type list, see [API Reference](API_REFERENCE.md). For request fields, market-specific limits, and exchange behaviour, consult the official [Zoomex V3 documentation](https://zoomexglobal.github.io/docs/v3/intro).

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
golint ./...
```

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## License

[MIT](LICENSE)
