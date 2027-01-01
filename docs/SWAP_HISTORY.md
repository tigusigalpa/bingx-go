# Swap FillHistory and AllFillOrders

This SDK returns maps or raw receipts, **not an exported GetFillHistory response struct**. The DTOs below live only in the [compiled documentation examples](../examples/documentation/contracts.go).

## Per-execution fill history

Since v2.7.0:

```go
q := services.FillHistoryQuery{
    Symbol: &symbol, Currency: &currency,
    StartTs: &start, EndTs: &end, PageIndex: 1, PageSize: 100,
}
response, err := example.ReadFills(ctx, client, q)
if err != nil { return err }
for _, fill := range response.Data.Fills {
    consume(fill.TradeID, fill.OrderID, fill.Side, fill.PositionSide,
        fill.Commission, fill.CommissionAsset)
}
```

The SDK helper sends signed `GET /openApi/swap/v2/trade/fillHistory`. `symbol/currency/orderId/startTs/endTs/pageIndex/pageSize` are supported by the query type; timestamp is generated. PageIndex starts at **1**, pageSize defaults to 100 and maxes at 1000. Keep the time bounds and filters fixed between pages. **lastFillId is unsupported**, including empty/zero. No SDK pagination loop exists. The reference lists 5 requests/second/UID.

Envelope nesting is `data.fill_history_orders[]` plus `data.total`:

| JSON | Local Go | Meaning |
| --- | --- | --- |
| tradeId | TradeID ID | individual execution ID |
| orderId | OrderID ID | parent exchange order ID |
| side / positionSide | string | BUY/SELL and LONG/SHORT/BOTH as returned |
| qty / quoteQty / price | string | independently formatted execution values |
| commission / commissionAsset | string | signed fee amount and actual fee asset |
| filledTime | string | provider datetime, not the receipt clock |
| clientOrderId | string | custom order ID |

The example-local ID decoder accepts quoted IDs and integer tokens without float64 conversion. Legacy map decoding does not offer that guarantee. `tradeId` must not be joined blindly to income.tradeId or income.tranId. QuoteQty may differ from multiplying the displayed qty and price because formatting/rounding happens independently. Preserve commission signs and precision; do not infer the fee asset from the symbol, especially on VST.

Retention is seven days, with up to 1000 records documented. The provider may clamp startTs silently. Bounds are `(startTs,endTs]`; an empty result is not proof of no earlier activity.

## Longer filled-order window: allFillOrders

`GET /openApi/swap/v2/trade/allFillOrders` is a different signed endpoint (5 requests/second/UID). It supports the last 30 days, not unlimited history. The existing legacy `GetFilledOrders` calls another route and is **not** a substitute. Use the supported raw entry point, shown by `example.ReadFilledOrders`:

```go
response, err := example.ReadFilledOrders(ctx, client, symbol, "COIN", start, end)
if err != nil { return err }
for _, order := range response.Data.Orders {
    consumeOrder(order.OrderID, order.Volume, order.Commission, order.Currency)
}
```

`tradingUnit=COIN|CONT` and endTs are required; symbol/currency/orderId/startTs are optional. Without endTs the documented result is empty, even when orderId is supplied. Use a fixed `(startTs,endTs]` window and archive locally beyond retention. Do not invent a cursor, pageIndex or completeness guarantee for this endpoint.

Nesting is `data.fill_orders[]`. The example-local container is named **AllFillOrders** and has `Orders []FilledOrder`; it is not an SDK type or JSON field. Rows use `volume/amount/commission/currency/orderId/side/positionSide/filledTime`, not the FillHistory names `qty/quoteQty/commissionAsset/tradeId`. No per-execution TradeID is documented here. CONT/COIN units must not be silently mixed or multiplied again.

Sources: [fillHistory](https://developers.bingx.com/api-docs/?id=swap-v2-trade-fillHistory&view=docs), [allFillOrders](https://developers.bingx.com/api-docs/?id=swap-v2-trade-allFillOrders&view=docs). See [receipt errors](HTTP_RECEIPTS.md) and the [task index](CONTEXT7_DOCS.md).
