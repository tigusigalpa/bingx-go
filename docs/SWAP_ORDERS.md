# One-way reduce-only orders and clientOrderId reconciliation

This example submits a real write **only if your application explicitly calls it**. First establish the account's one-way mode and current position. Use SELL to reduce a long position or BUY to reduce a short position, with a permitted exact quantity and current precision/rules. Do not switch account modes or choose quantity implicitly.

The compiled [SubmitReduceOnly example](../examples/documentation/contracts.go) calls the existing SDK method once:

```go
result, err := client.Trade().CreateOrder(map[string]interface{}{
    "symbol": symbol,
    "side": side,                 // chosen from the actual position
    "type": "MARKET",
    "quantity": quantity,         // exact decimal string
    "positionSide": "BOTH",      // one-way mode only
    "reduceOnly": true,
    "clientOrderId": clientID,    // new unique ID, 1..40 characters
})
if err != nil {
    // Do not automatically replay the order. Reconcile uncertain outcomes.
    return err
}
// Persist the exchange orderId; API acceptance is not evidence of a fill.
```

Do not send reduceOnly in hedge mode. Do not combine reduceOnly with closePosition. Separate Isolated closing has an additional positionId requirement; this minimal regular one-way example is not a generic close-all recipe. Validate contract specs, tradingRules and account leverage/limits beforehand. A successful test order does not guarantee real-order acceptance.

## Query the same order, do not submit it again

`Trade().GetOrder(symbol, orderID)` takes an **exchange order ID**, not a clientOrderId. To query by custom ID use the SDK raw request, as in `example.QuerySwapOrderByClientID`:

```go
receipt, err := client.GetHTTPClient().RequestRaw(ctx, "GET",
    "/openApi/swap/v2/trade/order",
    map[string]interface{}{"symbol": symbol, "clientOrderId": clientID})
if err != nil { return err }
// Decode/archive receipt.BodyBytes(); do not print credentials or full payloads.
```

The server normalizes USDT-M client IDs to lowercase and compares them case-insensitively; the SDK preserves what the caller supplied. Use unique IDs and do not reuse them after fill/cancel/failure. Recovery by clientOrderId is documented for LIMIT/MARKET; persist the exchange orderId for conditional orders.

**The two-hour lookup limit belongs to Spot** query/cancel/cancelReplace by clientOrderId. Do not apply it to swap merely because a benchmark mentions it. The reviewed swap query page does not establish an equivalent universal two-hour guarantee; local archival and endpoint-specific historical queries are still required.

## Endpoint budgets and errors

| Operation | Current documented scope/rate |
| --- | --- |
| POST swap/v2/trade/order | 10/second/UID |
| GET swap/v2/trade/order | 30/second/UID |
| GET swap/v1/tradingRules | 5/10 seconds/IP, shared across symbols |

These are not interchangeable global limits. Cancellation-rate restrictions are a separate policy from request rates. For 100410 pause the affected endpoint using Retry-After (seconds) or X-RateLimit-Requests-Expire (epoch ms); for 109429 stop and fix the repeated-error loop. Never blindly replay a write on either code or after a network timeout. Distinguish acceptance, order status and individual fills; `TRADE_UPDATE.X=FILLED` does not complete the parent order.

Sources: [place order](https://developers.bingx.com/api-docs/?id=swap-v2-trade-order-post&view=docs), [query order](https://developers.bingx.com/api-docs/?id=swap-v2-trade-order&view=docs), [Spot query](https://developers.bingx.com/api-docs/?id=spot-v1-trade-query&view=docs). See [rate/retry boundaries](API_AUDIT_2026_Q4.md) and [task index](CONTEXT7_DOCS.md).
