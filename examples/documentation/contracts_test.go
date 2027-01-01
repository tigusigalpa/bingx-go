package docsexamples

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	bingx "github.com/tigusigalpa/bingx-go/v2"
	"github.com/tigusigalpa/bingx-go/v2/services"
)

// All payloads here are synthetic/source-shaped, not live API captures.
func TestDocumentationReadExamples(t *testing.T) {
	tests := []struct {
		name, path, body string
		check            func(*testing.T, *bingx.Client)
	}{
		{"maintenance", "/openApi/swap/v1/maintMarginRatio", `{"code":0,"data":[{"tier":"Tier 1","symbol":"BTC-USDT","minPositionVal":"0","maxPositionVal":"150000","maintMarginRatio":"0.003800","maintAmount":"0.000000"}]}`, func(t *testing.T, c *bingx.Client) {
			v, err := ReadMaintenanceTiers(context.Background(), c, "BTC-USDT")
			if err != nil {
				t.Fatal(err)
			}
			if len(v.Data) != 1 || v.Data[0].MaintMarginRatio != "0.003800" {
				t.Fatal("tier nesting/decimal lost")
			}
		}},
		{"fills", "/openApi/swap/v2/trade/fillHistory", `{"code":0,"data":{"fill_history_orders":[{"tradeId":9007199254740993,"orderId":"9223372036854775807","symbol":"BTC-USDT","side":"SELL","positionSide":"BOTH","qty":"0.001","quoteQty":"90.1234","commission":"-0.123456","commissionAsset":"USDT"}],"total":1}}`, func(t *testing.T, c *bingx.Client) {
			v, err := ReadFills(context.Background(), c, services.FillHistoryQuery{PageIndex: 1, PageSize: 100})
			if err != nil {
				t.Fatal(err)
			}
			if v.Data.Total != 1 || v.Data.Fills[0].TradeID != "9007199254740993" || v.Data.Fills[0].OrderID != "9223372036854775807" || v.Data.Fills[0].Commission != "-0.123456" || v.Data.Fills[0].PositionSide != "BOTH" {
				t.Fatal("fill schema/ID/fee lost")
			}
		}},
		{"all-fills", "/openApi/swap/v2/trade/allFillOrders", `{"code":0,"data":{"fill_orders":[{"orderId":"9223372036854775807","volume":"0.001","amount":"90.1234","commission":"-0.123456","currency":"USDT","side":"SELL","positionSide":"BOTH"}]}}`, func(t *testing.T, c *bingx.Client) {
			v, err := ReadFilledOrders(context.Background(), c, "BTC-USDT", "COIN", 1000, 2000)
			if err != nil {
				t.Fatal(err)
			}
			if len(v.Data.Orders) != 1 || v.Data.Orders[0].Volume != "0.001" || v.Data.Orders[0].OrderID != "9223372036854775807" {
				t.Fatal("fill_orders differs from fill_history_orders")
			}
		}},
		{"contracts", "/openApi/swap/v2/quote/contracts", `{"code":0,"data":[{"symbol":"BTC-USDT","status":1,"launchTime":1586275200000,"maintainTime":0,"offTime":0},{"symbol":"SYNTH-USDT","status":0}]}`, func(t *testing.T, c *bingx.Client) {
			v, err := ReadContractLifecycle(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}
			if v.Data[0].LaunchTime == nil || *v.Data[0].LaunchTime != 1586275200000 || v.Data[0].OffTime == nil || *v.Data[0].OffTime != 0 || v.Data[1].OffTime != nil {
				t.Fatal("timestamp absent/zero conflated")
			}
		}},
		{"positions", "/openApi/swap/v2/trade/positionHistory", `{"code":0,"data":[{"positionId":"9223372036854775807","symbol":"BTC-USDT","positionSide":"LONG","isolated":false,"closeAllPositions":true,"positionAmt":"0","closePositionAmt":"0.001","realizedProfit":"-0.04","netProfit":"-0.16","positionCommission":"-0.11669358690000001","totalFunding":"0.00000000000000001388","leverage":20,"openTime":1720062873000,"updateTime":1720062878000}]}`, func(t *testing.T, c *bingx.Client) {
			v, err := ReadPositions(context.Background(), c, "BTC-USDT", 1000, 2000, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(v.Data) != 1 || v.Data[0].PositionID != "9223372036854775807" || v.Data[0].TotalFunding != "0.00000000000000001388" || v.Data[0].RealizedProfit != "-0.04" {
				t.Fatal("v2 nesting/precision lost")
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "GET" || r.URL.Path != tt.path {
					t.Error("wrong example endpoint")
				}
				if tt.name == "positions" && (r.URL.Query().Get("pageIndex") != "0" || r.URL.Query().Has("startTs")) {
					t.Error("v2 parameters mixed with v1")
				}
				if tt.name == "all-fills" && (r.URL.Query().Get("endTs") != "2000" || r.URL.Query().Get("tradingUnit") != "COIN") {
					t.Error("allFillOrders selectors missing")
				}
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			tt.check(t, bingx.NewClient("synthetic-key", "synthetic-secret", bingx.WithBaseURI(srv.URL)))
			if calls != 1 {
				t.Fatal("read example repeated")
			}
		})
	}
}

func TestDocumentationWriteAndReconciliationAreSeparate(t *testing.T) {
	writes, reads := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openApi/swap/v2/trade/order" {
			t.Error("wrong route")
		}
		if r.Method == "POST" {
			writes++
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if r.Form.Get("reduceOnly") != "true" || r.Form.Get("positionSide") != "BOTH" || r.Form.Get("clientOrderId") != "doc-order-001" {
				t.Error("reduce-only example changed")
			}
		} else {
			reads++
			if r.URL.Query().Get("clientOrderId") != "doc-order-001" {
				t.Error("client ID query missing")
			}
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"order":{"orderId":"9223372036854775807"}}}`))
	}))
	defer srv.Close()
	c := bingx.NewClient("synthetic-key", "synthetic-secret", bingx.WithBaseURI(srv.URL))
	if _, err := SubmitReduceOnly(c, "BTC-USDT", "SELL", "0.001", "doc-order-001"); err != nil {
		t.Fatal(err)
	}
	if _, err := QuerySwapOrderByClientID(context.Background(), c, "BTC-USDT", "doc-order-001"); err != nil {
		t.Fatal(err)
	}
	if writes != 1 || reads != 1 {
		t.Fatal("write replayed or read skipped")
	}
}

func TestDocumentationErrorsAndIDs(t *testing.T) {
	for _, body := range []string{`true`, `null`, `1.5`, `-1`} {
		var id ID
		if err := json.Unmarshal([]byte(body), &id); err == nil {
			t.Fatalf("invalid numeric ID accepted: %s", body)
		}
	}
	var invalidStringID ID
	if err := invalidStringID.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("malformed string ID accepted")
	}
	if FailureClass(nil) != "success" || FailureClass(context.Canceled) != "canceled" || FailureClass(errors.New("synthetic")) != "other-error" {
		t.Fatal("error classification")
	}
	for _, code := range []string{"100410", "109429", "109400"} {
		t.Run(code, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"code":` + code + `,"msg":"synthetic failure"}`))
			}))
			defer srv.Close()
			_, err := ReadMaintenanceTiers(context.Background(), bingx.NewClient("", "", bingx.WithBaseURI(srv.URL)), "BTC-USDT")
			want := "cooldown"
			if code == "109429" {
				want = "stop-and-fix"
			}
			if code == "109400" {
				want = "complete-rejected-response"
			}
			if FailureClass(err) != want {
				t.Fatal("raw provider error not unwrapped")
			}
			if _, err := ReadFills(context.Background(), bingx.NewClient("", "", bingx.WithBaseURI(srv.URL)), services.FillHistoryQuery{PageIndex: 1, PageSize: 100}); err == nil {
				t.Fatal("rejected fill response accepted")
			}
		})
	}
}
