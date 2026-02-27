# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-02-27

### Added
- Initial release of Zoomex Go client
- REST API support for all v3 endpoints:
  - Market Data (server time, klines, instruments, orderbook, tickers, funding rate, trading history, risk limit)
  - Trading (place order, amend order, cancel order, get orders, order history, trade history)
  - Position (get positions, set leverage, switch margin mode, set trading stop, set risk limit)
  - Account (wallet balance, upgrade status)
  - Asset (coin exchange, delivery records, settlement records, asset info, balances, transfers, deposits, withdrawals, coin info)
- WebSocket API support:
  - Public topics (orderbook)
  - Private topics (order, position, execution, wallet)
- HMAC_SHA256 authentication
- Testnet and Mainnet support
- Comprehensive examples for all features
- Full documentation

### Features
- Type-safe request/response structures
- Automatic signature generation
- Configurable HTTP client
- Configurable receive window
- WebSocket auto-ping
- Concurrent WebSocket connections (public and private)

[1.0.0]: https://github.com/tigusigalpa/zoomex-go/releases/tag/v1.0.0
