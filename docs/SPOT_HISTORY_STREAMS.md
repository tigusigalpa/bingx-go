# Spot order/trade history and account-stream options

## History methods on SpotTradeService

| SDK method | Signed GET route | Contract / limits |
| --- | --- | --- |
| GetOrderHistory(symbol, limit, startTime, endTime) | /openApi/spot/v1/trade/historyOrders | limit is mapped to pageSize (max 100); current reference 10/second/UID |
| GetTrades(symbol, limit, startTime, endTime) | /openApi/spot/v1/trade/myTrades | SDK requires nonempty symbol; limit max 500, last seven days, ascending time; reference 5/second/UID |

`symbol` is `*string`; timestamps are `*int64` Unix milliseconds. Nil optional selectors are omitted. These return provider envelopes as maps and do not aggregate rows, fetch every page or cast fees to floats.

```go
symbol := "BTC-USDT"
orders, err := client.SpotTrade().GetOrderHistory(&symbol, 100, &start, &end)
if err != nil { return err }
fills, err := client.SpotTrade().GetTrades(&symbol, 100, &start, &end)
if err != nil { return err }
consumeHistory(orders, fills)
```

GetOrderHistory exposes no pageIndex selector. For further pages use the supported raw HTTP entry point with the documented pageIndex/pageSize and **fixed** time filters; do not keep changing now between pages. GetTrades does not expose every provider filter (e.g. fromId/orderId). Use the endpoint-specific raw method when needed, and do not assume swap's unsupported lastFillId is a Spot cursor. Raw + typed/UseNumber decoding is necessary for exact numeric IDs; the legacy map decoder uses float64 for JSON numbers.

Spot queries/cancel/cancelReplace by clientOrderId are limited to two hours. Persist the exchange orderId and use it or history beyond that window. Do not retry expired-ID validation errors unchanged.

## Account streams are separate from SpotTradeService

SpotTradeService has no stream constructor or hidden streaming option. The SDK's root `NewAccountDataStream` and its specialized account/order callbacks target the **Swap** stream; they are not a documented Spot-specific subscription adapter. Do not claim Spot event schemas are supported merely because a generic WebSocket can connect to a URL.

Existing supported configuration:

- `NewDemoClient` selects the dedicated VST Swap WebSocket host; live defaults are unchanged.
- `WithWebSocketURL(baseURL)` overrides market/account stream URL independently of HTTP `WithBaseURI`.
- `websocket.NewAccountDataStreamWithURL(baseURL, listenKey)` appends an escaped listenKey while preserving existing query parameters.
- `WithHTTPClient` and `WithMaxResponseBytes` configure REST, not the WebSocket dialer's timeout/message limit.
- Register callbacks before Listen. `OnTradeUpdate` is per-fill; `OnOrderUpdate` is cumulative. OnRawMessage preserves decompressed bytes before map decoding.

The existing `ListenKey().Generate/Extend/Delete` methods map to POST/PUT/DELETE `/openApi/user/auth/userDataStream`. Generate returns a bare root listenKey, not data.listenKey. The official stream-key reference requires API-key authentication without HMAC; the shared v2.7.0 SDK transport still adds legacy timestamp/signature on these routes. This guide does not claim header-only wire behavior or live acceptance of every extra parameter. Listen keys require renewal; the SDK does not auto-renew, auto-reconnect or auto-resubscribe. Keep renewal within its documented 60-minute lifetime, stop the renewal task on shutdown and never log the key. A returned key is not proof of account ownership across products/environments.

See the [existing compiled account-stream example](../examples/websocket_account_data/main.go) and [WebSocket lifecycle/recovery guide](../websocket/README.md). Their main programs must not be run with real credentials as part of tests. Sources: [Spot history](https://developers.bingx.com/api-docs/?id=spot-v1-trade-historyOrders&view=docs), [Spot fills](https://developers.bingx.com/api-docs/?id=spot-v1-trade-myTrades&view=docs), [task index](CONTEXT7_DOCS.md).
