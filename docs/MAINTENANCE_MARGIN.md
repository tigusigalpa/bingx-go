# Position and maintenance margin ratio (maintMarginRatio)

`GET /openApi/swap/v1/maintMarginRatio` is a **signed read-only** request, despite resembling market metadata. The current reference lists 5 requests/second/UID. The SDK has no dedicated `GetMaintMarginRatio` method: use its supported `GetHTTPClient().RequestRaw` entry point.

| Parameter | Type | Required |
| --- | --- | --- |
| symbol | string, e.g. BTC-USDT | yes |
| timestamp | Unix milliseconds, int64 | yes; SDK generated |
| recvWindow | int64 milliseconds | optional |

`code/msg/timestamp/data` envelope; **data is an array** of tiers:

| JSON field | Example-local Go field/type | Meaning |
| --- | --- | --- |
| tier | Tier string | tier label |
| symbol | Symbol string | contract symbol |
| minPositionVal / maxPositionVal | string | notional bounds |
| maintMarginRatio | MaintMarginRatio string | decimal ratio, not percentage points |
| maintAmount | MaintAmount string | maintenance deduction, not an extra fee |

Keep decimal values as strings or use exact decimal arithmetic. The current rules describe maintenance as applicable notional × ratio − deduction after choosing the correct tier. They are **current** settings, not a historical rules ledger for old positions. Do not infer boundary inclusivity, liquidation price or final account liability from this response alone.

```go
// example is the repository's examples/documentation package, not the SDK.
tiers, err := example.ReadMaintenanceTiers(ctx, client, "BTC-USDT")
if err != nil {
    // errors.As with *http.ResponseError exposes complete bounded evidence.
    // Respect 100410 cooldown; stop/fix a 109429 loop. No blind retries.
    return err
}
for _, tier := range tiers.Data {
    // tier.MaintMarginRatio and tier.MaintAmount are exact strings.
    useTier(tier)
}
```

The compiled [ReadMaintenanceTiers implementation](../examples/documentation/contracts.go) shows the complete request and local DTO. Authentication, timestamp generation, response byte limits and business errors remain owned by the SDK. It returns an error for nonzero business codes even with HTTP 200; raw error receipts are evidence, not successful tier results.

Source: [official maintMarginRatio page](https://developers.bingx.com/api-docs/?id=swap-v1-maintMarginRatio&view=docs). See [bounded receipts](HTTP_RECEIPTS.md) and [documentation task index](CONTEXT7_DOCS.md).
