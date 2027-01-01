# Context7 documentation tasks

Reviewed 2027-01-01 against the SDK and official BingX contracts. These guides are included in v2.7.1. At review time, Context7 served v2.6.1 documentation even when v2.7.0 was requested. Check the indexed version against the version in use; the GitHub release does not establish that Context7 has reindexed it or that owner-page issues have been resolved.

| Screenshot task | Documentation / example | Result |
| --- | --- | --- |
| maintMarginRatio parameters, response, errors | [Maintenance margin](MAINTENANCE_MARGIN.md) | Documented; compiled read example |
| FillHistory fields and AllFillOrders | [Swap history](SWAP_HISTORY.md) | Documented; distinct schemas and example-local Go DTOs |
| Reduce-only swap order, clientOrderId, rates, retention | [Swap orders](SWAP_ORDERS.md) | Documented; corrects the Spot-only two-hour assumption |
| maintainTime/offTime/launchTime | [Contract lifecycle](CONTRACT_LIFECYCLE.md) | Documented; missing and zero timestamps distinguished |
| Position history, nesting, field types | [Position history](POSITION_HISTORY.md) | Documented; v1 and v2 are not interchangeable |
| Voucher list/apply and positions REST path | [Voucher support boundary](VOUCHERS.md) | Positions documented; voucher contract remains unverified, not invented |
| Spot history and account-stream options | [Spot history and streams](SPOT_HISTORY_STREAMS.md) | Documented SDK options and limitations |
| CreateSubAccount JSON serialization and signature | [Sub-account signing](SUBACCOUNT_SIGNING.md) | Documented; route-specific JSON transport fix and regression tests in v2.7.1 |

## Evidence and executable examples

- [Official endpoint reference](https://developers.bingx.com/api-docs/) and [OpenAPI](https://developers.bingx.com/openapi.json), snapshot/digests in [Q4 audit](API_AUDIT_2026_Q4.md). OpenAPI's generic query parameter locations conflict with the explicit JSON-only CreateSubAccount endpoint body; that conflict is not hidden.
- [Pinned official JSON authentication rules](https://github.com/BingX-API/api-ai-skills/blob/373c1a71b7242a8df94e4e16fcdff747e14d2314/skills/references/authentication.md#json-request-body-example).
- [Compiled example-local types and functions](../examples/documentation/contracts.go). These are **not SDK-exported models**. Importing the example package performs no I/O. Tests use synthetic loopback responses, never live accounts/orders/sub-accounts.
- `go test ./examples/documentation` checks the examples; `go test . -run '^TestCreateSubAccount'` checks JSON request/signature behavior. Test data is synthetic, not a live capture.

Local verification: normal tests on Go 1.21.13 and 1.27.4, full race tests, vet, build, module verification, gofmt and golangci-lint 2.15.0 passed. New/changed Go coverage blocks reached 97.4% in a cross-package instrumented loopback run; this is a local metric, not a published Codecov or Context7 result. Real account writes were not exercised.

No documentation benchmark can prove a method or backend contract exists. Voucher API paths, unknown limits and swap order-retention guarantees are deliberately not inferred from task wording. Context7 indexing and issue statuses are separate from releasing the SDK.
