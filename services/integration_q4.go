package services

import (
	"context"
	"fmt"

	"github.com/tigusigalpa/bingx-go/v2/http"
)

// ActivityService queries private and public campaign cards.
type ActivityService struct{ client *http.BaseHTTPClient }

// GetAPIKeyPermissions returns the documented bare root object, not data.
// General permissions alone cannot prove all business-specific writes disabled.
func (s *AccountService) GetAPIKeyPermissions() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/v1/account/apiPermissions", nil)
}

// GetAPIRestrictions returns the documented bare root restrictions object.
func (s *AccountService) GetAPIRestrictions() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/v1/account/apiRestrictions", nil)
}

// NewActivityService binds the shared HTTP client.
func NewActivityService(client *http.BaseHTTPClient) *ActivityService {
	return &ActivityService{client}
}

// GetActivityList accepts activityName, status, tagUrlKey, pageIndex and pageSize.
func (s *ActivityService) GetActivityList(params map[string]interface{}) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/activity/v1/getActivityList", params)
}

// GetPublicActivityList queries without API key, signature or generated timestamp.
func (s *ActivityService) GetPublicActivityList(params map[string]interface{}) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/activity/v1/getPublicActivityList", params)
}

// GetActivityListRaw preserves numeric activity IDs and cancellable evidence.
func (s *ActivityService) GetActivityListRaw(ctx context.Context, params map[string]interface{}) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/activity/v1/getActivityList", params)
}

// GetPublicActivityListRaw preserves public activity bytes without authentication.
func (s *ActivityService) GetPublicActivityListRaw(ctx context.Context, params map[string]interface{}) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/activity/v1/getPublicActivityList", params)
}

// AgentService accesses signed main-account agent reports.
type AgentService struct{ client *http.BaseHTTPClient }

// NewAgentService binds the shared HTTP client.
func NewAgentService(client *http.BaseHTTPClient) *AgentService { return &AgentService{client} }

// GetChannelCommissionList requires startTime/endTime/pageIndex/pageSize and
// accepts uid/businessType/assetType. No automatic pagination or retries occur.
func (s *AgentService) GetChannelCommissionList(params map[string]interface{}) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/agent/v1/reward/channelCommissionList", params)
}

// GetChannelCommissionListRaw preserves numeric int64 UIDs exactly. Decode its
// bytes into typed int64 fields or with json.Decoder.UseNumber, not float64.
func (s *AgentService) GetChannelCommissionListRaw(ctx context.Context, params map[string]interface{}) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/agent/v1/reward/channelCommissionList", params)
}

// SignalService manages signed social signals.
type SignalService struct{ client *http.BaseHTTPClient }

// NewSignalService binds the shared HTTP client.
func NewSignalService(client *http.BaseHTTPClient) *SignalService { return &SignalService{client} }

// CreateSignal passes signalType (entry LIMIT/MARKET) and orderType (TP/SL
// LIMIT/MARKET) independently. This write is never automatically retried.
func (s *SignalService) CreateSignal(params map[string]interface{}) (map[string]interface{}, error) {
	return s.client.Request("POST", "/openApi/social/v1/swap/signal", params)
}

// FillHistoryQuery uses stable filters and pageIndex/pageSize, never lastFillId.
// IDs and decimal response fields should be consumed through raw/typed decoding.
type FillHistoryQuery struct {
	Symbol, Currency, OrderID *string
	StartTs, EndTs            *int64
	PageIndex, PageSize       int
}

func (q FillHistoryQuery) params() (map[string]interface{}, error) {
	if q.PageIndex < 0 || q.PageSize < 0 || q.PageSize > 1000 {
		return nil, fmt.Errorf("fill history requires pageIndex >= 1 when set and pageSize in 1..1000 when set")
	}
	p := map[string]interface{}{"symbol": q.Symbol, "currency": q.Currency, "orderId": q.OrderID, "startTs": q.StartTs, "endTs": q.EndTs}
	if q.PageIndex != 0 {
		p["pageIndex"] = q.PageIndex
	}
	if q.PageSize != 0 {
		p["pageSize"] = q.PageSize
	}
	return p, nil
}

// GetFillHistory queries (startTs,endTs], up to the documented seven-day window.
// Keep all filters unchanged between pages; the SDK does not claim completeness.
func (s *TradeService) GetFillHistory(query FillHistoryQuery) (map[string]interface{}, error) {
	p, err := query.params()
	if err != nil {
		return nil, err
	}
	return s.client.Request("GET", "/openApi/swap/v2/trade/fillHistory", p)
}

// GetFillHistoryRaw preserves exact ID/decimal bytes with cancellation support.
func (s *TradeService) GetFillHistoryRaw(ctx context.Context, query FillHistoryQuery) (*RawResponse, error) {
	p, err := query.params()
	if err != nil {
		return nil, err
	}
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/trade/fillHistory", p)
}

// GetBalanceWithCurrency optionally isolates USDT/USDC; nil queries all currencies.
func (s *AccountService) GetBalanceWithCurrency(currency *string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v3/user/balance", map[string]interface{}{"currency": currency})
}

// GetPositionsWithCurrency adds currency without changing GetPositions.
func (s *AccountService) GetPositionsWithCurrency(symbol, currency *string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/user/positions", map[string]interface{}{"symbol": symbol, "currency": currency})
}

// GetOpenOrdersWithCurrency adds currency without changing GetOpenOrders.
func (s *TradeService) GetOpenOrdersWithCurrency(symbol, currency *string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/trade/openOrders", map[string]interface{}{"symbol": symbol, "currency": currency})
}

// GetOpenOCOOrders preserves data as either an array or an empty object, without
// inventing a pagination wrapper. It performs exactly one request.
func (s *SpotTradeService) GetOpenOCOOrders(pageIndex, pageSize int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/oco/openOrderList", map[string]interface{}{"pageIndex": pageIndex, "pageSize": pageSize})
}
