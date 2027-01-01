# Position history: v1 versus v2

There is no dedicated SDK position-history method or exported response DTO in the reviewed tree. Use `GetHTTPClient().RequestRaw` and the [compiled ReadPositions / PositionRecord example](../examples/documentation/contracts.go). It selects **v2**, not a guessed alias.

| Contract | v1 | v2 (example) |
| --- | --- | --- |
| Signed GET route | /openApi/swap/v1/trade/positionHistory | /openApi/swap/v2/trade/positionHistory |
| Time selectors | startTs / endTs | startTime / endTime |
| Page origin | 1 | 0, default 0 |
| Response nesting | data.positionHistory[] | data[] directly |
| Realized PnL JSON name | realisedProfit | realizedProfit |

Do not share one decoder or pagination origin between these contracts. V2 requires symbol, startTime, endTime and generated timestamp; currency/positionId/pageIndex/pageSize/recvWindow are optional. The documented query span is at most 90 days. V2 pageSize defaults to 100 and maxes at 1000. The reference lists 5 requests/second/UID.

```go
// start/end are fixed Unix-millisecond bounds; page starts at zero for v2.
response, err := example.ReadPositions(ctx, client, symbol, start, end, 0)
if err != nil { return err }
for _, position := range response.Data {
    consumePosition(position.PositionID, position.PositionSide,
        position.PositionCommission, position.TotalFunding)
}
```

The compiled example defines and populates an `Envelope[[]PositionRecord]`:

| Local field | JSON / Go type |
| --- | --- |
| PositionID | positionId / exact example-local ID (string or integer token) |
| Symbol, PositionSide | symbol, positionSide / string |
| Isolated, CloseAllPositions | isolated, closeAllPositions / bool |
| PositionAmt, ClosePositionAmt | positionAmt, closePositionAmt / decimal string |
| RealizedProfit, NetProfit | realizedProfit, netProfit / decimal string |
| PositionCommission, TotalFunding | positionCommission, totalFunding / decimal string |
| AvgPrice, AvgClosePrice | avgPrice, avgClosePrice / decimal string |
| Leverage | leverage / int64 |
| OpenTime, UpdateTime | openTime, updateTime / int64 Unix milliseconds |

Historical positionId can differ from a live positionId in one-way mode. There is no documented public identity mapping that permits replacing one with the other. Symbol and side alone do not identify a unique historical record. Commission/funding/PnL are cumulative values: replace a stored aggregate or apply only the difference on refresh, rather than repeatedly adding the whole total. `closeAllPositions=true` and `totalFunding=0` do not establish final accounting; later fund-flow bookings are possible.

Sources: [v1 history](https://developers.bingx.com/api-docs/?id=swap-v1-trade-positionHistory&view=docs), [v2 history](https://developers.bingx.com/api-docs/?id=swap-v2-trade-positionHistory&view=docs). For current positions instead use signed `GET /openApi/swap/v2/user/positions` via `Account().GetPositions` or `GetPositionsWithCurrency`. See [task index](CONTEXT7_DOCS.md).
