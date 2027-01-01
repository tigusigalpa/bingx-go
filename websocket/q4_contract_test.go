package websocket

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Source-shaped synthetic frames, not live captures. Listener entry point is
// exercised so wrappers cannot silently discard new event types or zero values.
func TestQ4WireEventsAndPrecision(t *testing.T) {
	frames := []string{
		`{"e":"TRADE_UPDATE","o":{"X":"FILLED","td":"9007199254740993123","li":"9007199254740993999","z":"0.001","ap":"0.1234567890123456789","n":"0.000001"}}`,
		`{"e":"ORDER_TRADE_UPDATE","o":{"X":"PARTIALLY_FILLED","td":0,"z":"0.001","ap":"0.1234567890123456789","n":"0.000001"}}`,
		`{"e":"ACCOUNT_UPDATE","a":{"m":"FUNDING_FEE","P":[{"s":"BTC-USDT","pa":"0.00100000","iw":"0.00000000"}]}}`,
		`{"e":"ACCOUNT_UPDATE","a":{"m":"ORDER","P":[{"s":"BTC-USD","pa":"0.00000000","iw":"0.00000000"}]}}`,
		`{"dataType":"BTC-USDT@trade","data":[{"t":"9007199254740993123","q":"0.00000001"}]}`,
		`{"dataType":"BTC-USDT@incrDepth","data":{"action":"all","lastUpdateId":9007199254740992,"asks":{"1":"2"},"bids":{}}}`,
		`{"dataType":"BTC-USDT@incrDepth","data":{"action":"update","lastUpdateId":9007199254740993,"asks":{"1":"0"},"bids":{}}}`,
		`{"dataType":"BTC-USDT@incrDepth","data":{"action":"all","lastUpdateId":1,"asks":{},"bids":{}}}`,
		`{"dataType":"BTC-USDT@kline_1m","data":[{"T":1790000000000,"c":"1"}]}`,
		`{"dataType":"BTC-USDT@kline_1m","data":[{"T":1790000060000,"c":"2"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.Close() }()
		for _, frame := range frames {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer srv.Close()
	stream := NewAccountDataStreamWithURL("ws"+strings.TrimPrefix(srv.URL, "http"), "synthetic-key")
	var trades, orders, positions, labels int
	stream.OnTradeUpdate(func(v interface{}) {
		trades++
		m := v.(map[string]interface{})
		if m["li"] != "9007199254740993999" || m["ap"] != "0.1234567890123456789" {
			t.Error("fill ID or decimal lost")
		}
	})
	stream.OnOrderUpdate(func(v interface{}) {
		orders++
		if v.(map[string]interface{})["X"] != "PARTIALLY_FILLED" {
			t.Error("per-fill status leaked into order callback")
		}
	})
	stream.OnAccountUpdate(func(kind string, _ map[string]interface{}) {
		if kind == "trade" || kind == "order" || kind == "account" {
			labels++
		}
	})
	stream.OnPositionUpdate(func(v interface{}) {
		positions++
		p := v.([]interface{})[0].(map[string]interface{})
		if _, ok := p["iw"].(string); !ok {
			t.Error("margin precision lost")
		}
		if positions == 2 && p["pa"] != "0.00000000" {
			t.Error("zero position filtered")
		}
	})
	var ids []string
	var rawCount, publicTrades, klines int
	stream.OnRawMessage(func(body []byte, _ time.Time) {
		rawCount++
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.UseNumber()
		var m map[string]interface{}
		if err := decoder.Decode(&m); err != nil {
			t.Error(err)
			return
		}
		if m["dataType"] == "BTC-USDT@incrDepth" {
			ids = append(ids, m["data"].(map[string]interface{})["lastUpdateId"].(json.Number).String())
		}
	})
	stream.OnMessage(func(m map[string]interface{}) {
		if m["dataType"] == "BTC-USDT@trade" {
			publicTrades++
			if m["data"].([]interface{})[0].(map[string]interface{})["t"] != "9007199254740993123" {
				t.Error("matching ID rounded")
			}
		}
		if m["dataType"] == "BTC-USDT@kline_1m" {
			klines++
			if _, ok := m["data"].([]interface{})[0].(map[string]interface{})["closeFlag"]; ok {
				t.Error("invented candle finality")
			}
		}
	})
	if err := stream.Connect(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Disconnect() }()
	_ = stream.Listen()
	if trades != 1 || orders != 1 || positions != 2 || labels != 4 || rawCount != len(frames) || publicTrades != 1 || klines != 2 {
		t.Fatalf("events dropped: trade=%d order=%d position=%d labels=%d raw=%d", trades, orders, positions, labels, rawCount)
	}
	if strings.Join(ids, ",") != "9007199254740992,9007199254740993,1" {
		t.Fatal("raw sequence precision or reset lost")
	}
}

func TestQ4StreamEndpointConstruction(t *testing.T) {
	stream := NewAccountDataStreamWithURL(DemoStreamURL+"?mode=demo", "key+&=1")
	u, err := url.Parse(stream.url)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "vst-open-api-ws.bingx.com" || u.Query().Get("listenKey") != "key+&=1" || u.Query().Get("mode") != "demo" {
		t.Fatal("demo URL or query not preserved")
	}
	if NewMarketDataStreamWithURL(DemoStreamURL).url != DemoStreamURL {
		t.Fatal("demo stream not selected")
	}
}
