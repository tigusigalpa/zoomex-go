# Zoomex Go Client Examples

This directory contains comprehensive examples demonstrating how to use the Zoomex Go client library.

## Prerequisites

Before running the examples, you need to:

1. Install Go 1.21 or later
2. Set up your API credentials (for private endpoints)

## Setting Up API Credentials

For examples that require authentication, set the following environment variables:

```bash
# Windows PowerShell
$env:ZOOMEX_API_KEY="your-api-key"
$env:ZOOMEX_SECRET_KEY="your-secret-key"

# Linux/macOS
export ZOOMEX_API_KEY="your-api-key"
export ZOOMEX_SECRET_KEY="your-secret-key"
```

## Running Examples

### REST API Examples

#### 1. Market Data (`rest_market`)

Demonstrates public market data endpoints (no authentication required):
- Get server time
- Get tickers
- Get klines (candlestick data)
- Get instruments info
- Get orderbook

```bash
cd examples/rest_market
go run main.go
```

#### 2. Trading (`rest_trading`)

Demonstrates trading operations (requires authentication):
- Place limit order
- Amend order
- Cancel order
- Get open orders
- Get order history
- Get trade history

```bash
cd examples/rest_trading
go run main.go
```

#### 3. Position Management (`rest_position`)

Demonstrates position management (requires authentication):
- Get position info
- Set leverage
- Set trading stop (TP/SL)
- Switch between isolated and cross margin

```bash
cd examples/rest_position
go run main.go
```

#### 4. Account Information (`rest_account`)

Demonstrates account-related operations (requires authentication):
- Get wallet balance
- Get upgrade status

```bash
cd examples/rest_account
go run main.go
```

#### 5. Asset Management (`rest_asset`)

Demonstrates asset-related operations (requires authentication):
- Get coin info
- Get all coins balance
- Get deposit records
- Get withdrawal records
- Get internal transfer records

```bash
cd examples/rest_asset
go run main.go
```

### WebSocket Examples

#### 6. Public WebSocket (`websocket_public`)

Demonstrates public WebSocket subscriptions (no authentication required):
- Subscribe to orderbook updates

```bash
cd examples/websocket_public
go run main.go
```

Press `Ctrl+C` to stop the WebSocket connection.

#### 7. Private WebSocket (`websocket_private`)

Demonstrates private WebSocket subscriptions (requires authentication):
- Subscribe to order updates
- Subscribe to position updates
- Subscribe to execution updates
- Subscribe to wallet updates

```bash
cd examples/websocket_private
go run main.go
```

Press `Ctrl+C` to stop the WebSocket connection.

## Example Structure

Each example is a standalone Go program that demonstrates specific functionality:

```
examples/
├── rest_market/        # Public market data
├── rest_trading/       # Order management
├── rest_position/      # Position management
├── rest_account/       # Account information
├── rest_asset/         # Asset management
├── websocket_public/   # Public WebSocket streams
└── websocket_private/  # Private WebSocket streams
```

## Important Notes

1. **Testnet vs Mainnet**: All examples use testnet by default. To use mainnet, change `WithTestnet(true)` to `WithTestnet(false)`.

2. **Error Handling**: Examples include basic error handling. In production, implement more robust error handling and retry logic.

3. **Rate Limits**: Be aware of API rate limits. The client doesn't implement automatic rate limiting.

4. **WebSocket Reconnection**: The examples don't include automatic reconnection logic. Implement this in production applications.

5. **Security**: Never hardcode API keys in your code. Always use environment variables or secure configuration management.

## Testing on Testnet

1. Create a testnet account at [Zoomex Testnet](https://testnet.zoomex.com)
2. Generate API keys from your testnet account
3. Use testnet API keys with the examples

## Support

For issues or questions:
- GitHub Issues: https://github.com/tigusigalpa/zoomex-go/issues
- Email: sovletig@gmail.com
- Documentation: https://zoomexglobal.github.io/docs/v3/intro
