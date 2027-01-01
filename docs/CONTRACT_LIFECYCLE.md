# USDT-M contract lifecycle timestamps

`Market().GetFuturesSymbols()` uses public `GET /openApi/swap/v2/quote/contracts` and returns a map envelope with `data[]`. There is no exported SDK Contract response struct. For typed fields use the supported raw request and the [example-local ContractLifecycle DTO](../examples/documentation/contracts.go).

| JSON field | Official type / local Go type | Meaning |
| --- | --- | --- |
| launchTime | long / *int64 | listing time, Unix milliseconds |
| maintainTime | long / *int64 | starts opening restrictions; closing may still be permitted |
| offTime | long / *int64 | delisting timestamp, Unix milliseconds |
| status | integer / int | current returned trading state, not an inferred timestamp state |

Pointers distinguish an absent timestamp from an explicit zero. A zero offTime **does not prove there is no delisting plan**: the field may not reflect an announcement in advance. Use current status and official announcements. Do not subtract these values from now as though they were remaining durations or convert them through float64.

```go
response, err := example.ReadContractLifecycle(ctx, client)
if err != nil { return err }
for _, contract := range response.Data {
    if contract.Symbol == wantedSymbol && contract.LaunchTime != nil {
        launchedAt := time.UnixMilli(*contract.LaunchTime).UTC()
        useTimestamp(launchedAt) // no trading decision is implied
    }
}
```

The compiled example uses raw bytes and typed int64 decoding. Its tests include missing fields and zero values; no live timestamp capture is claimed.

Source: [contract information](https://developers.bingx.com/api-docs/?id=swap-v2-quote-contracts&view=docs). See [task index](CONTEXT7_DOCS.md).
