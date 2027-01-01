# Voucher-list / apply-voucher: unverified API boundary

The Context7 task asks for voucher-list and apply-voucher paths, request/response fields and error handling. **No such methods exist in this SDK**, and no voucher operation was found in the reviewed official endpoint bundle or OpenAPI snapshot. A Context7 lookup also returned no matching documentation. This establishes a documentation gap, not proof that BingX has never offered an internal or retired voucher feature.

Accordingly this repository does **not** invent a voucher path, payload, Go model, permission, retry policy or runnable redemption example. Applying a voucher would be a mutating account operation; it must not be approximated using asset transfers, VST credit or another endpoint.

To implement/document it, obtain an official endpoint-specific contract covering method/path, environment, auth, parameters, response, business codes and whether retry is safe. Until then this task is **unverified / blocked**, not resolved by a fabricated example. See the [source snapshot and digests](API_AUDIT_2026_Q4.md) and [documentation task index](CONTEXT7_DOCS.md).

## The separate positions API is documented

Current positions are signed `GET /openApi/swap/v2/user/positions`:

```go
symbol := "BTC-USDT"
positions, err := client.Account().GetPositions(&symbol)
if err != nil { return err }
// Read the actual data envelope; do not treat the whole response map as a slice.
```

For optional USDT/USDC filtering use `GetPositionsWithCurrency`. Position history uses other routes and pagination; see [position history](POSITION_HISTORY.md). None of these calls lists or redeems vouchers.
