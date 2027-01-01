package bingx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	bxhttp "github.com/tigusigalpa/bingx-go/v2/http"
)

func TestCreateSubAccountJSONContract(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/openApi/subAccount/v1/create" || r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("not a JSON-body-only create request")
		}
		if r.Header.Get("X-BX-APIKEY") != "synthetic-key" {
			t.Error("missing key header")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		var payload map[string]interface{}
		dec := json.NewDecoder(strings.NewReader(string(body)))
		dec.UseNumber()
		if err := dec.Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		stamp, ok := payload["timestamp"].(json.Number)
		if !ok {
			t.Error("timestamp must be numeric JSON")
			return
		}
		canonical := "subAccountString=ctx7demo001&timestamp=" + stamp.String()
		mac := hmac.New(sha256.New, []byte("synthetic-secret"))
		_, _ = mac.Write([]byte(canonical))
		if payload["signature"] != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("signature must cover raw canonical parameters, not JSON")
		}
		if len(payload) != 3 {
			t.Error("unexpected create fields")
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"subUid":"9007199254740993","subAccountString":"ctx7demo001"}}`))
	}))
	defer srv.Close()
	c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
	result, err := c.SubAccount().CreateSubAccount("ctx7demo001")
	if err != nil {
		t.Fatal(err)
	}
	if result["data"].(map[string]interface{})["subUid"] != "9007199254740993" || calls != 1 {
		t.Fatal("response changed or create retried")
	}
}

func TestCreateSubAccountFixedCanonicalAndErrorEvidence(t *testing.T) {
	calls := 0
	const stamp = int64(1702731500000)
	params := map[string]interface{}{"subAccountString": "ctx7demo001", "timestamp": stamp, "signature": "caller-supplied-is-ignored"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var p map[string]interface{}
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&p); err != nil {
			t.Error(err)
			return
		}
		canonical := "subAccountString=ctx7demo001&timestamp=" + strconv.FormatInt(stamp, 10)
		mac := hmac.New(sha256.New, []byte("synthetic-secret"))
		_, _ = mac.Write([]byte(canonical))
		if p["signature"] != hex.EncodeToString(mac.Sum(nil)) || r.URL.RawQuery != "" {
			t.Error("wrong fixed-vector signature/location")
		}
		w.Header().Set("Retry-After", "300")
		_, _ = w.Write([]byte(`{"code":100410,"msg":"synthetic cooldown"}`))
	}))
	defer srv.Close()
	c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
	receipt, err := c.GetHTTPClient().RequestRaw(context.Background(), "POST", "/openApi/subAccount/v1/create", params)
	var responseError *bxhttp.ResponseError
	if receipt == nil || !errors.As(err, &responseError) || receipt.Headers().Get("Retry-After") != "300" || calls != 1 {
		t.Fatal("write error lost/retried")
	}
	if params["signature"] != "caller-supplied-is-ignored" || params["timestamp"] != stamp {
		t.Fatal("caller parameters mutated")
	}
	params["invalid"] = math.NaN()
	if r, err := c.GetHTTPClient().RequestRaw(context.Background(), "POST", "/openApi/subAccount/v1/create", params); r != nil || err == nil || calls != 1 {
		t.Fatal("unserializable JSON sent")
	}
	params["invalid"] = make(chan int)
	if r, err := c.GetHTTPClient().RequestRaw(context.Background(), "POST", "/openApi/subAccount/v1/create", params); r != nil || err == nil || calls != 1 {
		t.Fatal("unsupported value silently omitted")
	}
}

func TestCreateSubAccountOptionalJSONFieldsAndPrecision(t *testing.T) {
	const stamp = int64(9007199254740993) // Synthetic, not a valid live clock.
	const note = "desk \"café\" + <label>"
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var payload map[string]interface{}
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		if payload["timestamp"].(json.Number).String() != "9007199254740993" || payload["recvWindow"].(json.Number).String() != "5000" || payload["note"] != note {
			t.Error("JSON field precision/escaping changed")
		}
		if _, present := payload["unset"]; present {
			t.Error("null optional field was sent/signed")
		}
		canonical := "note=" + note + "&recvWindow=5000&subAccountString=ctx7demo001&timestamp=9007199254740993"
		mac := hmac.New(sha256.New, []byte("synthetic-secret"))
		_, _ = mac.Write([]byte(canonical))
		if payload["signature"] != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("optional fields not signed exactly")
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
	}))
	defer srv.Close()
	c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
	for _, timestamp := range []interface{}{stamp, "09007199254740993"} {
		params := map[string]interface{}{"subAccountString": "ctx7demo001", "note": note, "recvWindow": int64(5000), "timestamp": timestamp, "unset": nil}
		if _, err := c.GetHTTPClient().RequestRaw(context.Background(), "POST", "/openApi/subAccount/v1/create", params); err != nil {
			t.Fatal(err)
		}
		if params["timestamp"] != timestamp {
			t.Fatal("normalization mutated caller timestamp")
		}
		if _, present := params["unset"]; !present {
			t.Fatal("optional field removed from caller parameters")
		}
	}
	if calls != 2 {
		t.Fatal("unexpected write attempts")
	}
}

func TestCreateSubAccountRawCancellationDoesNotWrite(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
	}))
	defer srv.Close()
	c := NewClient("synthetic-key", "synthetic-secret", WithBaseURI(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	raw, err := c.GetHTTPClient().RequestRaw(ctx, "POST", "/openApi/subAccount/v1/create", map[string]interface{}{"subAccountString": "ctx7demo001"})
	if raw != nil || !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal("canceled JSON request wrote or lost cancellation")
	}
}
