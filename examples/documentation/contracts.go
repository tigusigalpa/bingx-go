// Package docsexamples contains compiled examples for docs, not additional SDK
// models. Nothing runs on import; tests use synthetic loopback responses only.
package docsexamples

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	bingx "github.com/tigusigalpa/bingx-go/v2"
	bxerrors "github.com/tigusigalpa/bingx-go/v2/errors"
	bxhttp "github.com/tigusigalpa/bingx-go/v2/http"
	"github.com/tigusigalpa/bingx-go/v2/services"
)

// ID accepts quoted IDs and integer JSON tokens without a float64 round-trip.
// It is an example-local type, NOT a type exported by the SDK.
type ID string

// UnmarshalJSON preserves exact integer/string IDs.
func (id *ID) UnmarshalJSON(body []byte) error {
	if len(body) > 0 && body[0] == '"' {
		var s string
		if err := json.Unmarshal(body, &s); err != nil {
			return err
		}
		*id = ID(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(body, &n); err != nil {
		return err
	}
	if _, err := strconv.ParseUint(n.String(), 10, 64); err != nil {
		return fmt.Errorf("invalid integer ID")
	}
	*id = ID(n.String())
	return nil
}

// Envelope describes only the fields used in these examples.
type Envelope[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

// DecodeReceipt should only be called after checking the raw request's error.
func DecodeReceipt[T any](receipt *bxhttp.RawResponse) (T, error) {
	var result T
	decoder := json.NewDecoder(bytes.NewReader(receipt.BodyBytes()))
	decoder.UseNumber()
	err := decoder.Decode(&result)
	return result, err
}

func get[T any](ctx context.Context, c *bingx.Client, path string, params map[string]interface{}) (T, error) {
	var empty T
	receipt, err := c.GetHTTPClient().RequestRaw(ctx, "GET", path, params)
	if err != nil {
		return empty, err
	}
	return DecodeReceipt[T](receipt)
}

// MaintenanceTier keeps all monetary/ratio values as exact decimal strings.
type MaintenanceTier struct {
	Tier             string `json:"tier"`
	Symbol           string `json:"symbol"`
	MinPositionVal   string `json:"minPositionVal"`
	MaxPositionVal   string `json:"maxPositionVal"`
	MaintMarginRatio string `json:"maintMarginRatio"`
	MaintAmount      string `json:"maintAmount"`
}

// ReadMaintenanceTiers uses a documented signed GET through the existing SDK.
func ReadMaintenanceTiers(ctx context.Context, c *bingx.Client, symbol string) (Envelope[[]MaintenanceTier], error) {
	return get[Envelope[[]MaintenanceTier]](ctx, c, "/openApi/swap/v1/maintMarginRatio", map[string]interface{}{"symbol": symbol})
}

// Fill models per-execution fields from fillHistory, not an aggregated order.
type Fill struct {
	TradeID         ID     `json:"tradeId"`
	OrderID         ID     `json:"orderId"`
	Symbol          string `json:"symbol"`
	Side            string `json:"side"`
	PositionSide    string `json:"positionSide"`
	Qty             string `json:"qty"`
	QuoteQty        string `json:"quoteQty"`
	Price           string `json:"price"`
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	FilledTime      string `json:"filledTime"`
	ClientOrderID   string `json:"clientOrderId"`
}

// FillHistoryData corresponds to data.fill_history_orders, not data.orders.
type FillHistoryData struct {
	Fills []Fill `json:"fill_history_orders"`
	Total int64  `json:"total"`
}

// ReadFills uses the actual SDK helper (available since v2.7.0).
func ReadFills(ctx context.Context, c *bingx.Client, q services.FillHistoryQuery) (Envelope[FillHistoryData], error) {
	var empty Envelope[FillHistoryData]
	raw, err := c.Trade().GetFillHistoryRaw(ctx, q)
	if err != nil {
		return empty, err
	}
	return DecodeReceipt[Envelope[FillHistoryData]](raw)
}

// FilledOrder has a different schema and no documented per-execution TradeID.
type FilledOrder struct {
	OrderID      ID     `json:"orderId"`
	Symbol       string `json:"symbol"`
	Side         string `json:"side"`
	PositionSide string `json:"positionSide"`
	Volume       string `json:"volume"`
	Amount       string `json:"amount"`
	Price        string `json:"price"`
	Commission   string `json:"commission"`
	Currency     string `json:"currency"`
	FilledTime   string `json:"filledTime"`
}

// AllFillOrders is this example's name for data.fill_orders, not an SDK type.
type AllFillOrders struct {
	Orders []FilledOrder `json:"fill_orders"`
}

// ReadFilledOrders requires a frozen time window and explicit COIN or CONT.
func ReadFilledOrders(ctx context.Context, c *bingx.Client, symbol, unit string, startTs, endTs int64) (Envelope[AllFillOrders], error) {
	return get[Envelope[AllFillOrders]](ctx, c, "/openApi/swap/v2/trade/allFillOrders", map[string]interface{}{"symbol": symbol, "tradingUnit": unit, "startTs": startTs, "endTs": endTs})
}

// ContractLifecycle uses pointers to distinguish missing fields from zero.
type ContractLifecycle struct {
	Symbol       string `json:"symbol"`
	Status       int    `json:"status"`
	MaintainTime *int64 `json:"maintainTime"`
	OffTime      *int64 `json:"offTime"`
	LaunchTime   *int64 `json:"launchTime"`
}

// ReadContractLifecycle preserves epoch-millisecond timestamps as int64.
func ReadContractLifecycle(ctx context.Context, c *bingx.Client) (Envelope[[]ContractLifecycle], error) {
	return get[Envelope[[]ContractLifecycle]](ctx, c, "/openApi/swap/v2/quote/contracts", nil)
}

// PositionRecord models v2 position history; v1 uses a different envelope/name.
type PositionRecord struct {
	PositionID         ID     `json:"positionId"`
	Symbol             string `json:"symbol"`
	PositionSide       string `json:"positionSide"`
	Isolated           bool   `json:"isolated"`
	CloseAllPositions  bool   `json:"closeAllPositions"`
	PositionAmt        string `json:"positionAmt"`
	ClosePositionAmt   string `json:"closePositionAmt"`
	RealizedProfit     string `json:"realizedProfit"`
	NetProfit          string `json:"netProfit"`
	PositionCommission string `json:"positionCommission"`
	TotalFunding       string `json:"totalFunding"`
	AvgPrice           string `json:"avgPrice"`
	AvgClosePrice      string `json:"avgClosePrice"`
	Leverage           int64  `json:"leverage"`
	OpenTime           int64  `json:"openTime"`
	UpdateTime         int64  `json:"updateTime"`
}

// ReadPositions uses zero-based v2 pages with startTime/endTime (not v1 startTs).
func ReadPositions(ctx context.Context, c *bingx.Client, symbol string, startTime, endTime int64, page int) (Envelope[[]PositionRecord], error) {
	return get[Envelope[[]PositionRecord]](ctx, c, "/openApi/swap/v2/trade/positionHistory", map[string]interface{}{"symbol": symbol, "startTime": startTime, "endTime": endTime, "pageIndex": page, "pageSize": 100})
}

// SubmitReduceOnly performs ONE mutating call. The caller must explicitly
// authorize it and establish one-way mode, correct side, size and trading rules.
// Never invoke this automatically after a timeout or failed write.
func SubmitReduceOnly(c *bingx.Client, symbol, side, quantity, clientID string) (map[string]interface{}, error) {
	return c.Trade().CreateOrder(map[string]interface{}{"symbol": symbol, "side": side, "type": "MARKET", "positionSide": "BOTH", "reduceOnly": true, "quantity": quantity, "clientOrderId": clientID})
}

// QuerySwapOrderByClientID performs a read, not a resubmission. Use only for
// LIMIT/MARKET; persist the exchange orderId for conditional orders and archives.
func QuerySwapOrderByClientID(ctx context.Context, c *bingx.Client, symbol, clientID string) (*bxhttp.RawResponse, error) {
	return c.GetHTTPClient().RequestRaw(ctx, "GET", "/openApi/swap/v2/trade/order", map[string]interface{}{"symbol": symbol, "clientOrderId": clientID})
}

// FailureClass illustrates classification, not a retry loop or log of payloads.
func FailureClass(err error) string {
	if err == nil {
		return "success"
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "canceled"
	}
	var rate *bxerrors.RateLimitException
	if errors.As(err, &rate) {
		if rate.Code == 109429 {
			return "stop-and-fix"
		}
		return "cooldown"
	}
	var response *bxhttp.ResponseError
	if errors.As(err, &response) {
		return "complete-rejected-response"
	}
	return "other-error"
}
