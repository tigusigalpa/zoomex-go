# Zoomex Golang Client/SDK/Library

![Zoomex Golang Client SDK](https://i.postimg.cc/YqDcCHvh/zoomex-golang-hero-banner.jpg)

[![CI](https://github.com/tigusigalpa/zoomex-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/zoomex-go/actions/workflows/ci.yml)
[![Tests](https://github.com/tigusigalpa/zoomex-go/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/zoomex-go/actions/workflows/test.yml)
[![CodeQL](https://github.com/tigusigalpa/zoomex-go/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/zoomex-go/actions/workflows/codeql.yml)
[![Codecov](https://codecov.io/gh/tigusigalpa/zoomex-go/graph/badge.svg)](https://codecov.io/gh/tigusigalpa/zoomex-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/tigusigalpa/zoomex-go.svg)](https://pkg.go.dev/github.com/tigusigalpa/zoomex-go)
[![Go version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)](LICENSE)

Go client for the verified [Zoomex](https://www.zoomex.com) V3 REST endpoints and V3/V5 WebSocket endpoints.

If you're building a trading bot, market data collector, or portfolio tracker in Go and need to interact with Zoomex —
this package wraps the whole v3 API so you don't have to deal with raw HTTP requests, signature generation, or WebSocket
connection management yourself.

Works with both testnet and mainnet. Supports spot, linear, and inverse markets.

## Install

```bash
go get github.com/tigusigalpa/zoomex-go
```

Requires Go 1.21+.

## Usage

### REST

```go
client := zoomex.NewClient(
    zoomex.WithTestnet(true),
    zoomex.WithAPIKey("your-api-key"),
    zoomex.WithSecretKey("your-secret-key"),
)

serverTime, err := client.Market.GetServerTime(context.Background())
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Server time: %s\n", serverTime.TimeNano)

tickers, err := client.Market.GetTickers(context.Background(), &zoomex.GetTickersRequest{
    Category: zoomex.CategoryLinear,
    Symbol:   "BTCUSDT",
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Last price: %s\n", tickers.List[0].LastPrice)
```

### WebSocket

```go
ws := zoomex.NewWebSocket(
    zoomex.WithTestnet(true),
    zoomex.WithAPIKey("your-api-key"),
    zoomex.WithSecretKey("your-secret-key"),
)
defer ws.Close()

err := ws.SubscribeOrderbookWithCategory(zoomex.CategoryLinear, "BTCUSDT", func(data *zoomex.OrderbookData) {
    log.Printf("Orderbook: %+v\n", data)
})
if err != nil {
    log.Fatal(err)
}

select {} // block
```

More examples in [examples/](examples).

## Supported endpoints

### Market (public)

- Server Time, Kline, Mark Price Kline, Index Price Kline, Premium Index Price Kline
- Instruments Info, Orderbook, Tickers
- Funding Rate History, Public Trading History, Risk Limit

### Trade

- Place / Amend / Cancel Order
- Get Open Orders, Cancel All Orders
- Order History, Trade History

### Position

- Position Info, Set Leverage
- Switch Isolated/Cross Margin
- Set Trading Stop, Set Risk Limit

### Account

- Wallet Balance (`UNIFIED` account)

### Asset

The legacy `AssetService` is retained for source compatibility but is not part of the verified V3 surface. Current asset endpoints use the separate V1 signing scheme and several payloads differ from the previous implementation. Do not use these methods for new integrations until that migration is complete.

### WebSocket

- **Public V5:** Orderbook (linear by default; spot/inverse via `SubscribeOrderbookWithCategory`)
- **Private:** Order, Position, Execution, Wallet

## Configuration

The client is configured through functional options:

```go
client := zoomex.NewClient(
    zoomex.WithTestnet(true),              // use testnet (default: mainnet)
    zoomex.WithAPIKey("..."),              // API key for private endpoints
    zoomex.WithSecretKey("..."),           // secret for HMAC signing
    zoomex.WithRecvWindow(10000),          // request validity window in ms (default: 5000)
    zoomex.WithHTTPClient(customClient),   // bring your own http.Client
)
```

For WebSocket, the same options apply:

```go
ws := zoomex.NewWebSocket(
    zoomex.WithTestnet(true),
    zoomex.WithAPIKey("..."),
    zoomex.WithSecretKey("..."),
)
```

Base URLs used under the hood:

|             | REST                                 | Private WebSocket                     | Public WebSocket                                |
|-------------|--------------------------------------|--------------------------------------|-------------------------------------------------|
| **Mainnet** | `https://openapi.zoomex.com`         | `wss://stream.zoomex.com/v3/private` | `wss://stream.zoomex.com/v5/public/{category}` |
| **Testnet** | `https://openapi-testnet.zoomex.com` | `wss://stream-testnet.zoomex.com/v3/private` | `wss://stream-testnet.zoomex.com/v5/public/{category}` |

## Authentication

Private endpoints are signed with HMAC_SHA256. Pass your API key and secret via `WithAPIKey` / `WithSecretKey` — the
client builds the signature and sets `X-BAPI-*` headers on each request automatically. You don't need to calculate
timestamps or sign anything manually.

Public endpoints (market data) don't require credentials.

Testnet and mainnet are toggled with `WithTestnet(true|false)`. Get your testnet keys
at [testnet.zoomex.com](https://testnet.zoomex.com).

## Docs

- [Zoomex API v3 docs](https://zoomexglobal.github.io/docs/v3/intro)
- [API Reference](API_REFERENCE.md)

## License

MIT

## Author

Igor Sazonov — sovletig@gmail.com

## Contributing

PRs welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).
