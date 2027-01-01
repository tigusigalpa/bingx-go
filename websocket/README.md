# BingX WebSocket API

This package provides WebSocket streaming functionality for BingX API, supporting both public market data and private account data streams.

> ⚠️ **Migration for v2.4.x:** the direct client was renamed from `websocket.WebSocketClient` to `websocket.Client`. Replace `websocket.NewWebSocketClient(url)` with `websocket.NewClient(url)`. `bingx.Client.NewMarketDataStream()` and `bingx.Client.NewAccountDataStream()` are unchanged.

## Features

- **Market Data Stream**: Real-time public market data (trades, klines, depth, tickers)
- **Account Data Stream**: Real-time private account updates (balance, positions, orders)
- **Protocol-correct Ping/Pong**: Responds to literal (including GZIP-compressed) `Ping` with text `Pong`
- **GZIP Decompression**: Automatically decompresses gzipped messages
- **Thread-Safe**: Safe for concurrent use
- **Explicit lifecycle**: `Disconnect()` is idempotent and a client can be connected again after disconnecting

## Installation

```bash
go get github.com/tigusigalpa/bingx-go/v2
```

## Market Data Stream

### Basic Usage

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/tigusigalpa/bingx-go/v2"
)

func main() {
    client := bingx.NewClient("", "")
    stream := client.NewMarketDataStream()
    
    // Connect to WebSocket
    if err := stream.Connect(); err != nil {
        log.Fatal(err)
    }
    defer func() {
        if err := stream.Disconnect(); err != nil {
            log.Printf("disconnect: %v", err)
        }
    }()
    
    // Register message handler
    stream.OnMessage(func(data map[string]interface{}) {
        fmt.Printf("Received: %+v\n", data)
    })
    
    // Subscribe to trade updates
    if err := stream.SubscribeTrade("BTC-USDT"); err != nil {
        log.Fatal(err)
    }
    
    // Start listening
    if err := stream.Listen(); err != nil {
        log.Printf("stream stopped: %v", err)
    }
}
```

### Direct Client Usage

Use `websocket.Client` only when you need a custom endpoint or want to send raw subscription frames. For normal market and account streams, prefer the high-level helpers above.

```go
stream := websocket.NewClient("wss://open-api-swap.bingx.com/swap-market")
if err := stream.Connect(); err != nil {
    return err
}
defer func() { _ = stream.Disconnect() }()

stream.OnMessage(func(message map[string]interface{}) {
    // Process the decoded JSON message.
})
if err := stream.Subscribe("prices", "BTC-USDT@ticker"); err != nil {
    return err
}
return stream.Listen() // blocks until Disconnect, a read error, or a close frame
```

### Raw payloads and provenance

`OnRawMessage` receives a separate copy of every decompressed data or acknowledgement payload before JSON decoding, together with the local receipt time. Payloads are bounded to 16 MiB before callback delivery. It is intended for auditing or persistence; keep the callback short because it runs on the listener goroutine. Literal heartbeat frames are handled internally and are not delivered to this callback.

```go
stream.OnRawMessage(func(payload []byte, receivedAt time.Time) {
    persist(payload, receivedAt)
})
```

### Available Subscriptions

#### Trade Updates
```go
stream.SubscribeTrade("BTC-USDT")
stream.UnsubscribeTrade("BTC-USDT")
```

#### Kline/Candlestick Updates
```go
// Intervals: 1m, 3m, 5m, 15m, 30m, 1h, 2h, 4h, 6h, 12h, 1d, 3d, 1w, 1M
stream.SubscribeKline("BTC-USDT", "1m")
stream.UnsubscribeKline("BTC-USDT", "1m")
```

#### Depth/Orderbook Updates
```go
// Levels: 5, 10, 20, 50, 100
stream.SubscribeDepth("BTC-USDT", 20)
stream.UnsubscribeDepth("BTC-USDT", 20)

// Explicit intervals supported by the market protocol. 200ms is limited to BTC-USDT and ETH-USDT.
stream.SubscribeDepthAt("BTC-USDT", 20, 200*time.Millisecond)
stream.UnsubscribeDepthAt("BTC-USDT", 20, 200*time.Millisecond)

// Incremental order-book, last-price, and mark-price streams.
stream.SubscribeIncrementalDepth("BTC-USDT")
stream.SubscribeLastPrice("BTC-USDT")
stream.SubscribeMarkPrice("BTC-USDT")
```

#### 24hr Ticker Updates
```go
stream.SubscribeTicker("BTC-USDT")
stream.UnsubscribeTicker("BTC-USDT")
```

#### Book Ticker Updates (Best Bid/Ask)
```go
stream.SubscribeBookTicker("BTC-USDT")
stream.UnsubscribeBookTicker("BTC-USDT")
```

## Account Data Stream

### Basic Usage

```go
package main

import (
    "fmt"
    "log"
    "os"
    
    "github.com/tigusigalpa/bingx-go/v2"
)

func main() {
    apiKey := os.Getenv("BINGX_API_KEY")
    apiSecret := os.Getenv("BINGX_API_SECRET")
    
    client := bingx.NewClient(apiKey, apiSecret)
    
    // Generate listen key
    resp, err := client.ListenKey().Generate()
    if err != nil {
        log.Fatal(err)
    }
    
    listenKey := resp["listenKey"].(string)
    
    // Create account data stream
    stream := client.NewAccountDataStream(listenKey)
    
    if err := stream.Connect(); err != nil {
        log.Fatal(err)
    }
    defer func() {
        if err := stream.Disconnect(); err != nil {
            log.Printf("disconnect: %v", err)
        }
    }()
    
    // Listen for all account updates
    stream.OnAccountUpdate(func(eventType string, data map[string]interface{}) {
        fmt.Printf("Event [%s]: %+v\n", eventType, data)
    })
    
    // Start listening
    stream.Listen()
}
```

### Available Event Handlers

#### All Account Updates
```go
stream.OnAccountUpdate(func(eventType string, data map[string]interface{}) {
    // eventType: "account", "order", or "unknown"
    fmt.Printf("Event [%s]: %+v\n", eventType, data)
})
```

#### Balance Updates Only
```go
stream.OnBalanceUpdate(func(balances interface{}) {
    fmt.Printf("Balance: %+v\n", balances)
})
```

#### Position Updates Only
```go
stream.OnPositionUpdate(func(positions interface{}) {
    fmt.Printf("Positions: %+v\n", positions)
})
```

#### Order Updates Only
```go
stream.OnOrderUpdate(func(order interface{}) {
    fmt.Printf("Order: %+v\n", order)
})
```

## Advanced Usage

### Multiple Subscriptions

```go
stream := client.NewMarketDataStream()
if err := stream.Connect(); err != nil {
    log.Fatal(err)
}
defer func() { _ = stream.Disconnect() }()

// Subscribe to multiple data types
if err := stream.SubscribeTrade("BTC-USDT"); err != nil { log.Fatal(err) }
if err := stream.SubscribeTrade("ETH-USDT"); err != nil { log.Fatal(err) }
if err := stream.SubscribeKline("BTC-USDT", "1m"); err != nil { log.Fatal(err) }
if err := stream.SubscribeDepth("BTC-USDT", 20); err != nil { log.Fatal(err) }

stream.Listen()
```

### Custom Request IDs

```go
// Provide custom request ID as second parameter
stream.SubscribeTrade("BTC-USDT", "my-custom-id")
```

### Graceful Shutdown

```go
import (
    "os"
    "os/signal"
    "syscall"
)

func main() {
    stream := client.NewMarketDataStream()
    if err := stream.Connect(); err != nil {
        log.Fatal(err)
    }
    
    // Handle Ctrl+C
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    go func() {
        <-sigChan
        // Disconnect closes the socket and unblocks a pending ReadMessage.
        if err := stream.Disconnect(); err != nil {
            log.Printf("disconnect: %v", err)
        }
    }()
    
    if err := stream.Listen(); err != nil {
        log.Printf("stream stopped: %v", err)
    }
}
```

### Listen Key Management

Listen keys expire after 60 minutes. You should extend them periodically:

```go
// Extend listen key every 30 minutes
ticker := time.NewTicker(30 * time.Minute)
go func() {
    for range ticker.C {
        if _, err := client.ListenKey().Extend(listenKey); err != nil {
            log.Printf("listen key extension failed: %v", err)
        }
    }
}()
```

## WebSocket Endpoints

- **Market Data**: `wss://open-api-swap.bingx.com/swap-market`
- **Account Data**: `wss://open-api-swap.bingx.com/swap-market?listenKey={listenKey}`
- **Demo/VST market and account**: `wss://vst-open-api-ws.bingx.com/swap-market`; root `NewDemoClient` selects it for both factories. `WithWebSocketURL` independently overrides the base URL; private streams safely add listenKey.

## Q4 2026 events, precision and recovery

`OnTradeUpdate` handles per-fill `TRADE_UPDATE` separately from cumulative/status `OnOrderUpdate` (`ORDER_TRADE_UPDATE`). A per-fill `o.X=FILLED` does not mean the parent order has completed. `OnAccountUpdate` uses the label `trade` for per-fill frames. Public trade `data[].t` and optional private `o.li` are string IDs; preserve them verbatim. ACCOUNT_UPDATE `pa` is base quantity for USDT-M (including FUNDING_FEE), but contracts for Coin-M; zero quantities and `iw` are meaningful and are not filtered.

Legacy `OnMessage` decodes JSON numbers as float64. For exact numeric `lastUpdateId` greater than 2^53 use `OnRawMessage` and typed int64 decoding or `json.Decoder.UseNumber`; do not compare rounded map values as a sequence.

The SDK has no order-book reducer or automatic recovery. Per the 2026-12-29 contract, the application must discard updates before an actual `action=all` on the active connection. Each snapshot replaces the book (up to 1024 aggregated levels per side); update quantities are replacements, with zero deleting a level. Steady-state IDs normally advance N→N+1, but startup duplicates and reconnect resets exist. There is no predecessor/range/checksum; increasing IDs alone cannot prove completeness. Swap REST depth lacks lastUpdateId and cannot seed that WS sequence. On a gap, rollback, dropped or malformed frame, reconnect/resubscribe and wait for a real snapshot; a three-frame buffer is not recovery proof.

Kline open time is `data[].T`; rollover updates the previous candle, not a separate boolean close flag. Quiet markets may not send a new frame immediately: do not infer guaranteed finality solely from elapsed time. The documented intervals include `8h`; calendar `1M` is not a fixed-duration month. See the [dated audit](../docs/API_AUDIT_2026_Q4.md) for source snapshots and limitations.

## Error Handling

```go
if err := stream.Connect(); err != nil {
    log.Printf("Connection error: %v", err)
    return
}

if err := stream.Listen(); err != nil {
    log.Printf("Listen error: %v", err)
}
```

`Listen()` is blocking. A server close, read error, malformed GZIP payload, or failed pong response is returned to the caller. Calling `Listen()` concurrently on the same client returns an error. The package does not reconnect automatically; create your own retry/backoff loop if the application requires persistent connectivity.

## Message and Subscription Protocol

`Subscribe` and `Unsubscribe` send BingX frames in the following form:

```json
{"id":"request-id","reqType":"sub","dataType":"BTC-USDT@trade"}
```

The typed market helpers construct `dataType` values such as `BTC-USDT@trade`, `BTC-USDT@kline_1m`, `BTC-USDT@depth20`, `BTC-USDT@ticker`, and `BTC-USDT@bookTicker`. Each helper accepts an optional request ID; otherwise the SDK creates one.

## Thread Safety

All WebSocket client methods are thread-safe and can be called from multiple goroutines. Writes are serialized so concurrent subscribe/unsubscribe calls do not violate Gorilla WebSocket's single-writer requirement. Register callbacks before calling `Listen()` when possible; callbacks run synchronously on the listener goroutine, so long-running work should be handed off to another goroutine or channel.

## Examples

See the `examples/` directory for complete working examples:
- `examples/websocket_market_data/main.go` - Market data streaming example
- `examples/websocket_account_data/main.go` - Account data streaming example

## Notes

- Messages are automatically decompressed if gzipped
- Ping/pong messages are handled automatically
- `Stop()` changes the listener state but does not interrupt an already-blocked network read; use `Disconnect()` for shutdown from another goroutine
- The client will continue listening until it is disconnected or a read error occurs
- Multiple message handlers can be registered using `OnMessage()`
