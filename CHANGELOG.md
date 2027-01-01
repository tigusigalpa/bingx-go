# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [2.7.1] - 2027-01-01

### Fixed

- Corrected CreateSubAccount to use its required JSON-body contract, signing canonical parameters rather than JSON bytes. Preserved numeric precision and caller inputs; JSON serialization failures stop before any write, without retries.

### Documentation

- Added eight Context7 topic guides and a task/evidence index, including maintenance tiers, fill/order/position history, contract lifecycle, Spot stream boundaries and sub-account signing. Kept voucher APIs explicitly unverified rather than inventing a contract.
- Added compiled, synthetic-tested Go examples with example-local DTOs; clarified Spot-only two-hour client-ID lookup limits and retained existing SDK signatures. Updated local context/continuity references.

## [2.7.0] - 2027-01-01

### Added

- Q4 2026 chart/statistics APIs, public trading schedules, Activity/Agent/Signal services and root accessors; raw report/card access for exact numeric IDs.
- Backward-compatible currency and candle timezone helpers, page-based fill history and polymorphic open OCO queries; current bare-root API permission/restriction queries with fail-closed validation.
- Dated 87-entry API audit, source digests and explicitly synthetic contract fixtures.

### Fixed

- Verified public GET routes no longer send SDK credentials/signatures or unnecessary generated timestamps; signed charts and unknown routes remain signed. GET/DELETE values are wire-escaped without changing raw HMAC canonical input. New Signal POST follows documented query placement.
- Demo client WebSocket factories select the dedicated VST host; custom stream queries retain escaped listenKey. Added separate per-fill TRADE_UPDATE callback without conflating parent order completion.
- Accepted supported SEPARATE_ISOLATED, normalized legacy spot account-type spelling on the wire, and emitted canonical Spot custom-ID parameter names without changing ID values or response aliases.
- Classified 100410/109429 throttling and current authentication codes, preserving codes and validated rate-limit headers without automatic write retries.
- Isolated old Account/Trade/Contract validation tests from external api.test.com requests and resolved current linter findings in existing tests.

### Documentation

- Updated README, SDK reference, WebSocket recovery/precision guidance and HTTP receipt metadata. Removed unsafe generic retry/position-close examples and documented historical source admission limits.
- Synchronized local project context, continuity skill and architecture decision for the verified route/auth policy; no module dependency upgrade.

## [2.6.1] - 2026-10-07

### Fixed

- Rewrote the safe-selector character predicate without changing its accepted values, satisfying the CI staticcheck quick-fix rule.
- Preserved cancellation/deadline and I/O error identity when a body reader returns bytes and an error together at the configured size boundary; added regression tests.

## [2.6.0] - 2026-10-07

### Added

- Supported HTTP-client injection and positive configurable response limits (16 MiB default), propagated through every shared service client.
- Immutable raw receipt accessors for exact bytes, completion time, HTTP status, safe response headers, request route and safe selectors.
- Stable oversized/incomplete response errors; complete bounded response evidence retained on raw errors, with cancellation/deadline identity preserved.
- Synthetic boundary tests and pinned documentation fixtures: the full official reference confirms completed funding settlements, while historical trade pagination/quantity units and funding pagination completeness remain unproven.

### Fixed

- Replaced unbounded response reads with `limit+1` reads for success, HTTP-error and provider-error bodies.
- Removed signed request URLs from HTTP transport diagnostics.

### Documentation

- Documented retry ownership, transport isolation, receipt compatibility and historical admission limits; preserved the unverified legacy aggregate-trades route without substitution.
- Synchronized local project context and continuity instructions with the bounded receipt contract.

## [2.5.0]

### Added

- Context-aware market `...Raw` methods returning exact response bytes with their retrieval time for klines, trades, open interest, premium-index snapshots, funding rates, and mark-price candles.
- WebSocket `OnRawMessage` callback for copied, decompressed data and acknowledgement frames before JSON decoding.
- Validated market-stream helpers for depth intervals, incremental depth, last price, and mark price.

### Fixed

- WebSocket literal `Ping` heartbeats, including GZIP-compressed frames, now receive a text `Pong`; malformed GZIP frames are returned from `Listen()` instead of being silently discarded.
- Funding-rate requests now use `/openApi/swap/v2/quote/fundingRate`; mark-price candles use `/openApi/swap/v1/market/markPriceKlines`.

### Documentation

- Updated the SDK skill reference with v2.5.0 raw REST, WebSocket provenance, heartbeat, lifecycle, and validated subscription APIs.

## [2.3.6] - 2026-08-09

### Added

#### Typed Book Tickers
- Added `Market().GetBookTickerData(*string) (*BookTicker, error)` for the current futures response nested at `data.book_ticker`.
- Prices and quantities are preserved as decimal strings, including JSON number tokens and string numeric fields.
- Added `Market().GetSpotBookTickerData(*string) (*SpotBookTicker, error)` for the verified spot `data` array payload with `bidVolume` and `askVolume` fields.
- The existing `GetBookTicker()` and `GetSpotBookTicker()` raw methods are unchanged.

### Documentation
- Updated README, wiki, migration guide, skill reference, and v3 example to recommend the typed futures helper and document the raw envelope.

### Tests
- Added fixture-based coverage for futures payload decoding, exact decimal preservation, malformed envelopes, API errors, the spot payload, and legacy raw response behavior.

## [2.3.5] - 2026-08-08

### Fixed

#### Spot Account Wallet Overview
- Removed the retired BingX endpoint `/openApi/wallets/v1/capital/fundBalance` from `GetFundBalance()`.
- `GetFundBalance()` is now marked `Deprecated` and returns a local error: `GetFundBalance is retired; use GetAccountOverview instead`.
- Added `SpotAccountService.GetAccountOverview(accountType *string)` calling the active read-only endpoint `GET /openApi/account/v1/allAccountBalance`.
- `accountType` is optional; when `nil` the API returns all wallet types.
- Added `AccountType*` string constants for the supported account types: `AccountTypeSpotFund`, `AccountTypeStdFutures`, `AccountTypeCoinMPerp`, `AccountTypeUSDTMPerp`, `AccountTypeCopyTrading`, `AccountTypeGrid`, `AccountTypeWealth`, `AccountTypeC2C`.

### Added

#### Regression Tests
- `services/spotaccount_test.go` with `httptest.Server` tests:
  - `GetAccountOverview(nil)` calls `/openApi/account/v1/allAccountBalance` with signature computed from the raw canonical query string and placed last.
  - `GetAccountOverview(&AccountTypeUSDTMPerp)` passes `accountType=USDTMPerp` and verifies the signature.
  - `GetFundBalance()` returns a retirement error without making an HTTP call.

### Documentation
- Updated `README.md` Spot Account Service section to recommend `GetAccountOverview` and document `AccountType*` constants.
- Updated `examples/basic/main.go` and `examples/v3_features/main.go` to demonstrate `GetAccountOverview` for all wallets and a specific wallet type.

## [2.3.4] - 2026-08-07

### Fixed

#### BingX Signed REST Request Algorithm
- Separated the **canonical signing string** from the **HTTP query/form string**.
- Canonical signing string is now built from sorted business parameters + timestamp as raw `key=value&key=value`, never URL-encoded, and never includes `signature`.
- `BaseHTTPClient.Request()` computes `HMAC-SHA256(apiSecret, canonicalString)` and appends `signature=<hex>` as the **last** query/body parameter.
- GET and DELETE final URLs now have the form `?canonicalString&signature=<hex>` instead of sorting `signature` with the other parameters.
- POST/PUT bodies are `canonicalString&signature=<hex>` with `Content-Type: application/x-www-form-urlencoded`.
- Values that contain `[` or `{` are URL-escaped only in the actual GET/DELETE query string; the canonical signing string stays raw so the server can verify the same payload.
- Base64 signatures remain available only through explicit `WithSignatureEncoding("base64")`.

### Added

#### Regression Tests
- `http/client_signature_test.go` with `httptest.Server` tests:
  - GET `/openApi/swap/v3/user/balance` produces `timestamp=<fixed>&signature=<hex>`.
  - GET with `symbol=BTC-USDT` produces `symbol=BTC-USDT&timestamp=<fixed>&signature=<hex>`.
  - POST body is `canonicalString&signature=<hex>`.
  - Batch `orders=[...]` value is URL-encoded in the query but raw in the canonical signature.
- `http/client_test.go` unit tests for `buildCanonicalString` and `buildSignedString` verifying sorting, raw canonical, conditional URL-encoding, and signature-last ordering.

### Documentation
- `README.md`, `skill.md`, and `wiki/Getting-Started.md` examples already use hex signatures and the corrected query ordering.

## [2.3.3] - 2026-08-07

### Fixed

#### Default HMAC Signature Encoding
- Changed `NewClient()` and `NewDemoClient()` default `SignatureEncoding` from `"base64"` to `"hex"`.
- BingX authenticates requests with lowercase hex HMAC-SHA256 digests; the previous base64 default caused `Signature verification failed due to signature mismatch` on authenticated endpoints.
- `BaseHTTPClient.signString()` now defaults to hex and only produces base64 when explicitly requested, preventing silent fallback to base64 for empty or unrecognized encodings.

#### Affected Authenticated Calls
- Spot balance: `SpotAccount().GetBalance()`, `SpotAccount().GetFundBalance()`
- Futures balance: `Account().GetBalance()`
- All other signed endpoints share the same shared HTTP client and now send hex signatures by default.

### Added

#### Regression Tests
- Deterministic HMAC-SHA256 hex test vector in `http/client_test.go`.
- `httptest.Server` tests verifying GET, POST, and DELETE signatures match the received query/form payload.
- Tests confirming `NewClient()` and `NewDemoClient()` use hex by default, `WithSignatureEncoding("hex")` works, and `WithSignatureEncoding("base64")` remains supported.

### Documentation
- Updated `README.md`, `skill.md`, `wiki/Getting-Started.md`, `examples/basic/main.go`, and `examples/trading/main.go` to remove base64 recommendations and document hex as the default.

## [2.2.3] - 2026-08-03

### Added

#### Spot Trading Support (`SpotTradeService`)
- **New Service**: `client.SpotTrade()` for placing, cancelling, amending, and querying spot orders
- **Order Placement**: `CreateOrder(params)` (raw) and `CreateOrderRequest(SpotOrderRequest)` (typed, validated)
- **Cancellation**: `CancelOrder()`, `CancelAllOrders()`, `CancelBatchOrders()`
- **Amendment**: `AmendOrder()` using BingX's native cancel-and-replace endpoint (`/openApi/spot/v1/trade/order/cancelReplace`)
- **Queries**: `GetOrder()`, `GetOpenOrders()`, `GetOrderHistory()`, `GetTrades()`
- **New Types**: `SpotOrderRequest` (decimal fields as strings, never `float64`)
- **New Constants**: `SpotOrderTypeLimit/Market`, `SpotSideBuy/Sell`, `SpotTimeInForceGTC/IOC/FOK/PostOnly`, `SpotCancelReplaceStopOnFailure/AllowFailure`
- **Demo/VST Support**: `NewDemoClient()` automatically wires `SpotTradeService` to the demo base URL via the shared HTTP client

#### Not Implemented
- `CreateTestOrder` intentionally omitted for spot: the BingX Spot API has no dry-run order-validation endpoint (unlike Futures `/openApi/swap/v2/trade/order/test`). Validate client-side via `CreateOrderRequest` instead.

### Documentation
- Added "Spot Trading - Spot Order Management" section to README.md with usage examples and a spot-vs-futures explanation

### Technical Details
- **Zero Breaking Changes**: 100% backward compatible with existing Futures, Coin-M, TradFi, Copy Trading, and Spot Account functionality
- **New Files**: `services/spottrade.go`, `services/spottrade_test.go`

## [2.1.4] - 2026-04-23

### Added

#### Demo Trading Support (VST Environment)
- **New Client Constructor**: `NewDemoClient()` for easy demo trading setup
- **Configuration Option**: `WithDemoEnvironment()` to configure VST endpoint
- **VST API Method**: `GetVst()` in TradeService for demo trading information
- **Demo Examples**: Complete demo trading example in `examples/demo_trading/`
- **Documentation**: Comprehensive demo trading guide and README updates

#### Features
- **Risk-Free Trading**: Test strategies without real money using BingX VST environment
- **Full API Compatibility**: All 240+ API methods work in demo mode
- **Real Market Data**: Uses live market prices for realistic simulation
- **Easy Environment Switching**: Seamless transition between demo and live environments

#### Technical Details
- **VST Endpoint**: `https://open-api-vst.bingx.com` (Virtual Simulation Trading)
- **Backward Compatibility**: 100% compatible with existing code
- **Zero Breaking Changes**: All existing functionality unchanged

### Fixed
- Removed unused import in demo trading example (lint error)

### Documentation
- Added demo trading configuration section to main README
- Updated API reference with new demo trading methods
- Created comprehensive demo trading guide

## [2.1.3] - 2026-04-19

### Fixed

#### Coin-M Futures Service - Critical API Endpoint Fixes
- **Market Service**: Fixed all endpoints to use correct `/openApi/cswap/v1/market/` path instead of `/openApi/swap/v1/market/`
  - `GetContracts()` → `/openApi/cswap/v1/market/contracts`
  - `GetTicker()` → `/openApi/cswap/v1/market/ticker`
  - `GetDepth()` → `/openApi/cswap/v1/market/depth`
  - `GetKlines()` → `/openApi/cswap/v1/market/klines`
  - `GetOpenInterest()` → `/openApi/cswap/v1/market/openInterest`
  - `GetFundingRate()` → `/openApi/cswap/v1/market/premiumIndex`
  - `GetMarkPrice()` → `/openApi/cswap/v1/market/premiumIndex`
  - `GetIndexPrice()` → `/openApi/cswap/v1/market/premiumIndex`
  - `GetRecentTrades()` → `/openApi/cswap/v1/market/trades`

- **Trade Service**: Fixed all endpoints to use correct `/openApi/cswap/v1/` path
  - `CreateOrder()` → `/openApi/cswap/v1/trade/order`
  - `CancelOrder()` → `/openApi/cswap/v1/trade/cancelOrder`
  - `CancelAllOrders()` → `/openApi/cswap/v1/trade/allOpenOrders`
  - `GetOrder()` → `/openApi/cswap/v1/trade/orderDetail`
  - `GetOpenOrders()` → `/openApi/cswap/v1/trade/openOrders`
  - `GetPositions()` → `/openApi/cswap/v1/user/positions`
  - `GetBalance()` → `/openApi/cswap/v1/user/balance`
  - `GetLeverage()` / `SetLeverage()` → `/openApi/cswap/v1/trade/leverage`
  - `GetMarginType()` / `SetMarginType()` → `/openApi/cswap/v1/trade/marginType`
  - `SetPositionMargin()` → `/openApi/cswap/v1/trade/positionMargin`
  - `GetOrderHistory()` → `/openApi/cswap/v1/trade/orderHistory`
  - `GetUserTrades()` → `/openApi/cswap/v1/trade/allFillOrders`

- **ListenKey Service**: Fixed endpoints to use correct `/openApi/user/auth/userDataStream` path

#### Account Service
- `GetBalance()` → Updated to use v3 API `/openApi/swap/v3/user/balance` (was v2)

#### Market Service - Endpoint Path Fixes
- `GetKlines()` → `/openApi/swap/v3/quote/klines` (was v2/market/kline)
- `GetDepth()` → `/openApi/swap/v2/quote/depth` (was v2/market/depth)
- `GetRecentTrades()` → `/openApi/swap/v2/quote/trades` (was v2/market/trades)
- `GetMarkPrice()` → `/openApi/swap/v2/quote/premiumIndex` (was v2/market/markPrice)
- `Get24hrTicker()` → `/openApi/swap/v2/quote/ticker` (was v2/market/ticker24hr)
- `GetOpenInterest()` → `/openApi/swap/v2/quote/openInterest` (was v2/market/openInterest)
- `GetFundingRateInfo()` → `/openApi/swap/v2/quote/fundingRate` (was v2/market/fundingRate)
- `GetBookTicker()` → `/openApi/swap/v2/quote/bookTicker` (was v2/market/bookTicker)

## [1.4.0] - 2026-04-05

### 🎉 BingX API v3 Support

This major release brings full compatibility with BingX API v3, adding 20+ new methods and enhanced functionality across all services.

### Added

#### Trade Service - New Order Types & Methods
- **Order Type Constants**: Added support for new order types
  - `OrderTypeTriggerLimit` - TRIGGER_LIMIT orders
  - `OrderTypeTrailingStopMarket` - TRAILING_STOP_MARKET orders
  - `OrderTypeTrailingTPSL` - TRAILING_TP_SL orders
  
- **One-Click Reverse Position**: `OneClickReversePosition(symbol, recvWindow)` - Instantly reverse position direction
- **Auto Margin Addition**: `SetAutoAddMargin(symbol, positionSide, autoAddMargin, recvWindow)` - Hedge mode automatic margin addition
- **Multi-Assets Mode**: 
  - `SwitchMultiAssetsMode(multiAssetsMargin, recvWindow)` - Enable/disable multi-assets margin mode
  - `GetMultiAssetsMode(recvWindow)` - Query current multi-assets mode status
  - `GetMultiAssetsRules(recvWindow)` - Get multi-assets trading rules
  - `GetMultiAssetsMargin(recvWindow)` - Query multi-assets margin details
  
- **TWAP Orders** (Time-Weighted Average Price):
  - `PlaceTWAPOrder(params)` - Create TWAP order for large position building
  - `CancelTWAPOrder(orderId, recvWindow)` - Cancel active TWAP order
  - `GetTWAPOrder(orderId, recvWindow)` - Query specific TWAP order
  - `GetTWAPOrders(symbol, status, startTime, endTime, limit, recvWindow)` - List TWAP orders with filters

#### Market Service - Enhanced Market Data
- `GetOpenInterest(symbol)` - Get current open interest for symbol
- `GetOpenInterestHistory(symbol, period, limit, startTime, endTime)` - Historical open interest data
- `GetFundingRateInfo(symbol)` - Current funding rate information
- `GetBookTicker(symbol)` - Best bid/ask prices (futures)
- `GetSpotBookTicker(symbol)` - Best bid/ask prices (spot)
- `GetIndexPrice(symbol)` - Current index price
- `GetTickerPrice(symbol)` - Latest ticker price data

#### Account Service - Advanced Account Management
- `GetPositionRisk(symbol, recvWindow)` - Detailed position risk metrics
- `GetIncomeHistory(symbol, incomeType, startTime, endTime, limit, recvWindow)` - Income/PnL history with filtering
- `GetCommissionHistory(symbol, startTime, endTime, limit, recvWindow)` - Trading commission history
- `GetForceOrders(symbol, autoCloseType, startTime, endTime, limit, recvWindow)` - Liquidation/force close orders
- `GetPositionMode(recvWindow)` - Query hedge/one-way position mode
- `SetPositionMode(dualSidePosition, recvWindow)` - Switch between hedge and one-way mode

#### Coin-M Futures Service
- `GetPositionRisk(symbol, recvWindow)` - Position risk for Coin-M contracts
- `GetIncomeHistory(...)` - Income history for Coin-M
- `GetFundingRateHistory(symbol, limit)` - Historical funding rates
- `GetMarkPrice(symbol)` - Mark price for Coin-M
- `GetIndexPrice(symbol)` - Index price for Coin-M
- `GetRecentTrades(symbol, limit)` - Recent trades data

### Changed

#### HTTP Client
- Enhanced error handling with additional v3 error codes:
  - Added `100412` for authentication errors
  - Added `100429` for rate limit errors
  - Added `200002` for insufficient balance scenarios
  - Added explicit handling for success code `0`

#### Coin-M Trade Service
- Updated `CreateOrder` endpoint from v1 to v2: `/openApi/swap/v2/trade/order`

#### WebSocket
- Confirmed v3 compatibility for WebSocket URLs
- Added documentation comments for endpoint URLs

### Documentation

- Updated README.md with v3 API reference
- Increased method counts: 240+ total API methods
- Updated order types documentation
- Changed API documentation link to v3: https://bingx-api.github.io/docs-v3/
- Enhanced service descriptions with new capabilities

### API Compatibility

**Breaking Changes**: None - All changes are backward compatible additions

**New Capabilities**:
- TWAP order execution for institutional-grade trading
- Multi-assets margin mode for portfolio margin
- One-click position reversal for quick strategy changes
- Enhanced risk management with position risk metrics
- Comprehensive income and commission tracking

**Tested Against**: BingX API v3 (April 2026)

---

## [Unreleased] - 2026-03-15

### Added

#### Market Service
- **Spot Symbols Endpoint Update**: Updated `GetSpotSymbols()` to use `/openApi/spot/v1/common/symbols` endpoint
  - Added support for `maxMarketNotional` field (maximum notional amount for single market order)
  - Added new symbol status value `29 = Pre-Delisted`
  - Full status values: 0=Offline, 1=Online, 5=Pre-open, 10=Accessed, 25=Suspended, 29=Pre-Delisted, 30=Delisted

- **Spot Klines v2 Endpoint**: Updated `GetSpotKlines()` to use `/openApi/spot/v2/market/kline`
  - Added optional `timeZone` parameter (0=UTC (default), 8=UTC+8)
  - Updated max limit from 1000 to 1440 records

#### Spot Account Service
- **Wallet Type Constants**: Added constants for wallet types
  ```go
  WalletTypeFund             = 1  // Fund Account
  WalletTypeStandardFutures  = 2  // Standard Futures Account
  WalletTypePerpetualFutures = 3  // Perpetual Futures Account
  WalletTypeSpot             = 4  // Spot Account (NEW)
  ```

- **Internal Transfer Update**: Updated `InternalTransfer()` method signature
  - Changed `walletType` parameter to `int` (use constants above)
  - Added `userAccountType` parameter (1=UID, 2=Phone number, 3=Email)
  - Added `userAccount` parameter
  - Added optional `callingCode` parameter (required when userAccountType=2)
  - Added optional `transferClientID` parameter (custom ID, max 100 chars)
  - Added optional `recvWindow` parameter

#### Sub-Account Service
- **Sub-Account Wallet Type Constants**: Added constants for sub-account wallet types
  ```go
  SubAccountWalletTypeFund             = 1  // Fund Account
  SubAccountWalletTypeStandardFutures  = 2  // Standard Futures Account
  SubAccountWalletTypePerpetualFutures = 3  // Perpetual Futures Account
  SubAccountWalletTypeSpot             = 15 // Spot Account (NEW)
  ```

- **Sub-Account Internal Transfer Update**: Updated `SubAccountInternalTransfer()` method
  - Changed `walletType` parameter to `int` (use constants above)
  - Added `userAccountType` parameter (1=UID, 2=Phone number, 3=Email)
  - Added `userAccount` parameter
  - Added optional `callingCode` parameter
  - Added optional `transferClientID` parameter
  - Added optional `recvWindow` parameter

- **New Method**: `SubMotherAccountAssetTransfer()` - Sub-Mother Account Asset Transfer Interface
  - Flexible asset transfer between parent and sub-accounts
  - Supports account types: 1=Funding, 2=Standard futures, 3=Perpetual U-based, 15=Spot
  - Only available to master account
  - Returns `tranId` (transfer record ID)

- **New Method**: `GetSubMotherAccountTransferableAmount()` - Query Sub-Mother Account Transferable Amount
  - Query supported coins and available transferable amounts
  - Only available to master account
  - Returns coins array with id, name, and availableAmount

- **New Method**: `GetSubMotherAccountTransferHistory()` - Query Sub-Mother Account Transfer History
  - Query transfer history between sub-accounts and parent account
  - Supports filtering by type, tranId, time range
  - Pagination support (pageID, pagingSize)
  - Only available to master account

### Changed
- Updated BingX API integration to support changes from December 2025 through February 2026
- Improved type safety with dedicated constants for wallet types
- Enhanced parameter validation across all updated methods

### API Compatibility
- Breaking changes in method signatures for `InternalTransfer()` and `SubAccountInternalTransfer()`
- New constants provide better type safety and code clarity
- All new parameters are optional with sensible defaults where applicable

---

## API Reference
For detailed API documentation, see: https://bingx-api.github.io/docs-v3/
