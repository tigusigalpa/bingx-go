package bingx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gorilla/websocket"
	bxhttp "github.com/tigusigalpa/bingx-go/v2/http"
	"github.com/tigusigalpa/bingx-go/v2/services"
)

func TestQ4ContractsThroughClient(t *testing.T) {
	symbol, currency, ratio, id := "BTC-USDT", "USDC", "POSITION", "9007199254740993123"
	start, end, zone := int64(1790000000000), int64(1790000010000), int64(8)
	tests := []struct {
		name, path, method, response string
		public, timestamp            bool
		want                         map[string]string
		call                         func(*Client) (map[string]interface{}, error)
	}{
		{"chart-symbols", "/openApi/swap/v1/quote/chartSymbols", "GET", `{"code":0,"data":[]}`, false, true, map[string]string{"symbol": symbol}, func(c *Client) (map[string]interface{}, error) { return c.Market().GetChartSymbols(&symbol) }},
		{"heatmap", "/openApi/swap/v1/liquidation/heatmap", "GET", `{"code":0,"data":{"points":[[0,0,"0.1234567890123456789"]],"intensityUnit":"modelIntensity"}}`, false, true, map[string]string{"symbol": symbol, "interval": "1d"}, func(c *Client) (map[string]interface{}, error) { return c.Market().GetLiquidationHeatmap(symbol, "1d") }},
		{"levels", "/openApi/swap/v1/liquidation/levels", "GET", `{"code":0,"data":{"points":[{"cumulativeLong":null,"cumulativeShort":"0"}]}}`, false, true, map[string]string{"symbol": symbol}, func(c *Client) (map[string]interface{}, error) { return c.Market().GetLiquidationLevels(symbol) }},
		{"oi-history", "/openApi/swap/v1/openInterest/history", "GET", `{"code":0,"data":{"openInterest":"1.1234567890123456789","openInterestValue":"111111.123456789","points":[]}}`, false, true, map[string]string{"symbol": symbol, "interval": "1d"}, func(c *Client) (map[string]interface{}, error) {
			return c.Market().GetOpenInterestHistoryChart(symbol, "1d")
		}},
		{"liquidation-stats", "/openApi/swap/v1/liquidation/statistics", "GET", `{"code":0,"data":{"points":[],"overview":[]}}`, false, true, map[string]string{"interval": "1h"}, func(c *Client) (map[string]interface{}, error) {
			return c.Market().GetLiquidationStatistics(symbol, "1h")
		}},
		{"long-short", "/openApi/swap/v1/longShortRatio/history", "GET", `{"code":0,"data":{"series":[]}}`, false, true, map[string]string{"ratioType": ratio}, func(c *Client) (map[string]interface{}, error) {
			return c.Market().GetLongShortRatioHistory(symbol, "1d", &ratio)
		}},
		{"schedule", "/openApi/swap/v1/quote/tradingSchedule", "GET", `{"code":0,"data":[{"timeZone":"UTC+08:00","sessions":[]}]}`, true, false, nil, func(c *Client) (map[string]interface{}, error) { return c.Market().GetTradingSchedule(nil) }},
		{"public-activity", "/openApi/activity/v1/getPublicActivityList", "GET", `{"code":0,"data":{"activityCenterInfoVos":[],"total":0}}`, true, false, map[string]string{"activityName": "A & B=1 + бонус"}, func(c *Client) (map[string]interface{}, error) {
			return c.Activity().GetPublicActivityList(map[string]interface{}{"activityName": "A & B=1 + бонус"})
		}},
		{"activity", "/openApi/activity/v1/getActivityList", "GET", `{"code":0,"data":{"activityCenterInfoVos":[],"total":0}}`, false, true, map[string]string{"status": "2", "activityName": "A & B=1 + бонус"}, func(c *Client) (map[string]interface{}, error) {
			return c.Activity().GetActivityList(map[string]interface{}{"status": 2, "activityName": "A & B=1 + бонус"})
		}},
		{"agent", "/openApi/agent/v1/reward/channelCommissionList", "GET", `{"code":0,"data":{"list":[],"total":17}}`, false, true, map[string]string{"uid": id, "pageIndex": "2", "pageSize": "50"}, func(c *Client) (map[string]interface{}, error) {
			return c.Agent().GetChannelCommissionList(map[string]interface{}{"uid": id, "startTime": start, "endTime": end, "pageIndex": 2, "pageSize": 50})
		}},
		{"signal", "/openApi/social/v1/swap/signal", "POST", `{"code":0,"data":{"signalId":"9007199254740993123"}}`, false, true, map[string]string{"signalType": "MARKET", "orderType": "LIMIT", "entryPrice": "0.1234567890123456789"}, func(c *Client) (map[string]interface{}, error) {
			return c.Signal().CreateSignal(map[string]interface{}{"symbol": symbol, "side": "BUY", "entryPrice": "0.1234567890123456789", "signalType": "MARKET", "orderType": "LIMIT"})
		}},
		{"balance-currency", "/openApi/swap/v3/user/balance", "GET", `{"code":0,"data":[]}`, false, true, map[string]string{"currency": currency}, func(c *Client) (map[string]interface{}, error) { return c.Account().GetBalanceWithCurrency(&currency) }},
		{"positions-currency", "/openApi/swap/v2/user/positions", "GET", `{"code":0,"data":[]}`, false, true, map[string]string{"currency": currency}, func(c *Client) (map[string]interface{}, error) {
			return c.Account().GetPositionsWithCurrency(nil, &currency)
		}},
		{"open-orders-currency", "/openApi/swap/v2/trade/openOrders", "GET", `{"code":0,"data":{"orders":[{"positionID":"9007199254740993123","closePosition":true,"reduceOnly":false,"positionSide":"BOTH","status":"NEW"}]}}`, false, true, map[string]string{"currency": currency}, func(c *Client) (map[string]interface{}, error) {
			return c.Trade().GetOpenOrdersWithCurrency(nil, &currency)
		}},
		{"fill-history", "/openApi/swap/v2/trade/fillHistory", "GET", `{"code":0,"data":{"fill_history_orders":[{"orderId":"9007199254740993123","quoteQty":"0.0001"}],"total":1}}`, false, true, map[string]string{"orderId": id, "pageIndex": "2", "pageSize": "10", "startTs": "1790000000000", "endTs": "1790000010000"}, func(c *Client) (map[string]interface{}, error) {
			return c.Trade().GetFillHistory(services.FillHistoryQuery{OrderID: &id, StartTs: &start, EndTs: &end, PageIndex: 2, PageSize: 10})
		}},
		{"mark-candles", "/openApi/swap/v1/market/markPriceKlines", "GET", `{"code":0,"data":[{"open":"0.1234567890123456789","high":"1","low":"0.1","close":"1","volume":"2","time":1790000000000}]}`, true, false, map[string]string{"timeZone": "8", "startTime": "1790000000000", "endTime": "1790000010000"}, func(c *Client) (map[string]interface{}, error) {
			return c.Market().GetMarkPriceKlinesWithTimeZone(symbol, "1M", 10, &start, &end, &zone)
		}},
		{"candles", "/openApi/swap/v3/quote/klines", "GET", `{"code":0,"data":[]}`, true, false, map[string]string{"timeZone": "8"}, func(c *Client) (map[string]interface{}, error) {
			return c.Market().GetKlinesWithTimeZone(symbol, "1m", 10, nil, nil, &zone)
		}},
		{"coin-candles", "/openApi/cswap/v1/market/klines", "GET", `{"code":0,"data":[]}`, true, false, map[string]string{"timeZone": "8"}, func(c *Client) (map[string]interface{}, error) {
			return c.CoinM().Market().GetKlinesWithTimeZone("BTC-USD", "1m", 10, nil, nil, &zone)
		}},
		{"oco-list", "/openApi/spot/v1/oco/openOrderList", "GET", `{"code":0,"data":[{"orderListId":"9007199254740993123"}]}`, false, true, map[string]string{"pageIndex": "1", "pageSize": "100"}, func(c *Client) (map[string]interface{}, error) { return c.SpotTrade().GetOpenOCOOrders(1, 100) }},
		{"oco-empty", "/openApi/spot/v1/oco/openOrderList", "GET", `{"code":0,"data":{}}`, false, true, nil, func(c *Client) (map[string]interface{}, error) { return c.SpotTrade().GetOpenOCOOrders(1, 100) }},
		{"permissions", "/openApi/v1/account/apiPermissions", "GET", `{"apiKey":"synthetic-key","permissions":[2],"ipAddresses":[],"note":"test"}`, false, true, nil, func(c *Client) (map[string]interface{}, error) { return c.Account().GetAPIKeyPermissions() }},
		{"restrictions", "/openApi/v1/account/apiRestrictions", "GET", `{"enableReading":true,"ipRestrict":false}`, false, true, nil, func(c *Client) (map[string]interface{}, error) { return c.Account().GetAPIRestrictions() }},
		{"margin-separate", "/openApi/swap/v2/trade/marginType", "POST", `{"code":0,"data":{}}`, false, true, map[string]string{"marginType": "SEPARATE_ISOLATED"}, func(c *Client) (map[string]interface{}, error) {
			return c.Trade().ChangeMarginType(symbol, "SEPARATE_ISOLATED", nil, nil)
		}},
		{"spot-legacy-account-type", "/openApi/account/v1/allAccountBalance", "GET", `{"code":0,"data":[]}`, false, true, map[string]string{"accountType": "spot"}, func(c *Client) (map[string]interface{}, error) {
			legacy := services.AccountTypeSpotFund
			return c.SpotAccount().GetAccountOverview(&legacy)
		}},
		{"spot-cancel-id", "/openApi/spot/v1/trade/cancel", "POST", `{"code":0,"data":{"clientOrderID":"Mixed-ID","clientOrderId":"Mixed-ID"}}`, false, true, map[string]string{"clientOrderId": "Mixed-ID"}, func(c *Client) (map[string]interface{}, error) {
			clientID := "Mixed-ID"
			return c.SpotTrade().CancelOrder(symbol, nil, &clientID)
		}},
		{"spot-query-id", "/openApi/spot/v1/trade/query", "GET", `{"code":0,"data":{"clientOrderID":"Mixed-ID","clientOrderId":"Mixed-ID"}}`, false, true, map[string]string{"clientOrderId": "Mixed-ID"}, func(c *Client) (map[string]interface{}, error) {
			clientID := "Mixed-ID"
			return c.SpotTrade().GetOrder(symbol, nil, &clientID)
		}},
		{"spot-batch-id", "/openApi/spot/v1/trade/cancelOrders", "POST", `{"code":0,"data":[]}`, false, true, map[string]string{"clientOrderIds": "Mixed-ID,Other-ID"}, func(c *Client) (map[string]interface{}, error) {
			return c.SpotTrade().CancelBatchOrders(symbol, nil, []string{"Mixed-ID", "Other-ID"})
		}},
		{"spot-amend-id", "/openApi/spot/v1/trade/order/cancelReplace", "POST", `{"code":0,"data":{"cancelResult":"SUCCESS","newOrderResult":"SUCCESS"}}`, false, true, map[string]string{"cancelClientOrderId": "Mixed-ID"}, func(c *Client) (map[string]interface{}, error) {
			clientID, price := "Mixed-ID", "100.123456789"
			return c.SpotTrade().AmendOrder(symbol, nil, &clientID, services.SpotCancelReplaceStopOnFailure, services.SpotOrderRequest{Side: services.SpotSideBuy, Type: services.SpotOrderTypeLimit, Price: &price, Quantity: "0.00001"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Path != tt.path || r.Method != tt.method {
					t.Errorf("route/method: %s %s", r.Method, r.URL.Path)
				}
				if tt.name == "signal" && !r.URL.Query().Has("signalType") {
					t.Error("Signal POST must use query parameters")
				}
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					return
				}
				for k, v := range tt.want {
					if r.Form.Get(k) != v {
						t.Errorf("%s=%q want %q", k, r.Form.Get(k), v)
					}
				}
				if _, ok := r.Form["lastFillId"]; ok {
					t.Error("unsupported lastFillId sent")
				}
				if tt.name == "open-orders-currency" && r.Form.Has("limit") {
					t.Error("undocumented openOrders limit sent")
				}
				if tt.timestamp && r.Form.Get("timestamp") == "" {
					t.Error("missing timestamp")
				}
				if tt.public {
					if r.Header.Get("X-BX-APIKEY") != "" || r.Header.Get("X-SOURCE-KEY") != "" || r.Form.Has("signature") || (!tt.timestamp && r.Form.Has("timestamp")) {
						t.Error("public request sent credentials or generated timestamp")
					}
				} else {
					if r.Header.Get("X-BX-APIKEY") != "synthetic-key" {
						t.Error("missing private key header")
					}
					verifyQ4Signature(t, r.Form)
				}
				_, _ = w.Write([]byte(tt.response))
			}))
			defer srv.Close()
			c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL), WithSourceKey("synthetic-source"))
			got, err := tt.call(c)
			if err != nil {
				t.Fatal(err)
			}
			var want map[string]interface{}
			if err := json.Unmarshal([]byte(tt.response), &want); err != nil {
				t.Fatal(err)
			}
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(want)
			if string(gotJSON) != string(wantJSON) {
				t.Fatalf("response normalized/lost: %s", gotJSON)
			}
			if calls.Load() != 1 {
				t.Fatal("automatic retries detected")
			}
		})
	}
}

func verifyQ4Signature(t *testing.T, values url.Values) {
	t.Helper()
	keys := make([]string, 0, len(values))
	for k := range values {
		if k != "signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+values.Get(k))
	}
	mac := hmac.New(sha256.New, []byte("synthetic-secret"))
	_, _ = mac.Write([]byte(strings.Join(parts, "&")))
	if values.Get("signature") != hex.EncodeToString(mac.Sum(nil)) {
		t.Error("private HMAC mismatch")
	}
}

func TestQ4RawMethodsCancellationAndValidation(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"code":0,"data":{"id":"9007199254740993123"}}`))
	}))
	defer srv.Close()
	c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if raw, err := c.Market().GetOpenInterestHistoryChartRaw(ctx, "BTC-USDT", "1d"); raw != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("context lost: %v", err)
	}
	if raw, err := c.Trade().GetFillHistoryRaw(ctx, services.FillHistoryQuery{}); raw != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("context lost: %v", err)
	}
	if _, err := c.Trade().GetFillHistory(services.FillHistoryQuery{PageSize: 1001}); err == nil {
		t.Fatal("invalid page accepted")
	}
	if raw, err := c.Trade().GetFillHistoryRaw(context.Background(), services.FillHistoryQuery{PageIndex: -1}); raw != nil || err == nil {
		t.Fatal("invalid raw page accepted")
	}
	if _, err := c.Trade().ChangeMarginType("BTC-USDT", "SEPARATE_CROSSED", nil, nil); err == nil {
		t.Fatal("unsupported Separate Cross accepted")
	}
	if calls.Load() != 0 {
		t.Fatal("invalid/canceled request sent")
	}
	for _, call := range []func() (*bxhttp.RawResponse, error){func() (*bxhttp.RawResponse, error) {
		return c.Trade().GetFillHistoryRaw(context.Background(), services.FillHistoryQuery{})
	}, func() (*bxhttp.RawResponse, error) {
		return c.Market().GetOpenInterestHistoryChartRaw(context.Background(), "BTC-USDT", "1d")
	}} {
		raw, err := call()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw.BodyBytes()), `"9007199254740993123"`) {
			t.Fatal("raw ID lost")
		}
	}
}

func TestQ4NumericReportIDsUseRawEvidence(t *testing.T) {
	fixture, err := os.ReadFile("services/testdata/contracts/q4-2026.synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var payloads map[string]json.RawMessage
	if err := json.Unmarshal(fixture, &payloads); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"agent", "activity", "public_activity"} {
		t.Run(kind, func(t *testing.T) {
			body := payloads[kind]
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
			defer srv.Close()
			c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
			var receipt *bxhttp.RawResponse
			var err error
			switch kind {
			case "agent":
				receipt, err = c.Agent().GetChannelCommissionListRaw(context.Background(), nil)
			case "activity":
				receipt, err = c.Activity().GetActivityListRaw(context.Background(), nil)
			default:
				receipt, err = c.Activity().GetPublicActivityListRaw(context.Background(), nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(receipt.BodyBytes()) != string(body) {
				t.Fatal("raw payload changed")
			}
			dec := json.NewDecoder(strings.NewReader(string(receipt.BodyBytes())))
			dec.UseNumber()
			var result map[string]interface{}
			if err := dec.Decode(&result); err != nil {
				t.Fatal(err)
			}
			data := result["data"].(map[string]interface{})
			if kind == "agent" {
				if data["currentAgentUid"].(json.Number).String() != "9007199254740993" || data["list"].([]interface{})[0].(map[string]interface{})["uid"].(json.Number).String() != "9223372036854775807" {
					t.Fatal("numeric UID precision lost")
				}
			} else if data["activityCenterInfoVos"].([]interface{})[0].(map[string]interface{})["activityId"].(json.Number).String() != "9007199254740993" {
				t.Fatal("activity ID precision lost")
			}
		})
	}
}

func TestQ4MarkCandleQueryModes(t *testing.T) {
	start, end, zone := int64(0), int64(1790000010000), int64(8)
	for _, bounds := range [][2]*int64{{nil, nil}, {&start, nil}, {nil, &end}, {&start, &end}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Has("startTime") != (bounds[0] != nil) || q.Has("endTime") != (bounds[1] != nil) || q.Get("timeZone") != "8" {
				t.Error("query mode changed")
			}
			if bounds[0] != nil && q.Get("startTime") != "0" {
				t.Error("explicit zero start omitted")
			}
			_, _ = w.Write([]byte(`{"code":0,"data":[]}`))
		}))
		c := NewClient("", "", WithBaseURI(srv.URL))
		_, err := c.Market().GetMarkPriceKlinesWithTimeZone("BTC-USDT", "1M", 10, bounds[0], bounds[1], &zone)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestQ4DemoStreamFactories(t *testing.T) {
	if got := NewDemoClient("", "").webSocketURL; got != "wss://vst-open-api-ws.bingx.com/swap-market" {
		t.Fatal("demo uses live websocket")
	}
	if got := NewClient("", "").webSocketURL; got != "wss://open-api-swap.bingx.com/swap-market" {
		t.Fatal("live default changed")
	}
	if got := NewDemoClient("", "", WithBaseURI("http://localhost")).webSocketURL; got != "wss://vst-open-api-ws.bingx.com/swap-market" {
		t.Fatal("HTTP override changed websocket environment")
	}
	const listenKey = "synthetic+key&x=1"
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 2 && r.URL.Query().Get("listenKey") != listenKey {
			t.Error("listenKey was not escaped")
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.Close() }()
		_, _, _ = conn.ReadMessage()
	}))
	defer srv.Close()
	c := NewDemoClient("", "", WithWebSocketURL("ws"+strings.TrimPrefix(srv.URL, "http")))
	m := c.NewMarketDataStream()
	if err := m.Connect(); err != nil {
		t.Fatal(err)
	}
	_ = m.Disconnect()
	a := c.NewAccountDataStream(listenKey)
	if err := a.Connect(); err != nil {
		t.Fatal(err)
	}
	_ = a.Disconnect()
	if calls.Load() != 2 {
		t.Fatal("factories did not use configured endpoint")
	}
}
