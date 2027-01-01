package http

import (
	"context"
	"errors"
	"fmt"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	bxerrors "github.com/tigusigalpa/bingx-go/v2/errors"
)

func TestQ4PublicPolicyAllRoutes(t *testing.T) {
	for path, stamp := range publicGETRoutes {
		t.Run(path, func(t *testing.T) {
			srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
				if r.Header.Get("X-BX-APIKEY") != "" || r.Header.Get("X-SOURCE-KEY") != "" || r.URL.Query().Has("signature") {
					t.Error("public credentials leaked")
				}
				if r.URL.Query().Has("timestamp") != stamp {
					t.Error("incorrect unsigned timestamp policy")
				}
				_, _ = w.Write([]byte(`{"code":0,"data":[]}`))
			}))
			defer srv.Close()
			client := NewBaseHTTPClient("test-key", "test-secret", srv.URL, "source", "hex")
			params := map[string]interface{}{"signature": "not-to-be-sent"}
			if _, err := client.RequestRaw(context.Background(), "GET", path, params); err != nil {
				t.Fatal(err)
			}
			if params["signature"] != "not-to-be-sent" {
				t.Fatal("caller parameters mutated")
			}
		})
	}
}

func TestQ4BusinessErrorsNeverRetryWrite(t *testing.T) {
	for _, code := range []int{100400, 109400, 100410, 109429, 100421, 109415, 109418, 109425, 109500, 104103, 104414} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			calls := 0
			srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
				calls++
				if r.Method != "POST" || r.Header.Get("X-BX-APIKEY") != "synthetic-key" {
					t.Error("write auth policy changed")
				}
				w.Header().Set("Retry-After", "300")
				w.Header().Set("X-RateLimit-Requests-Remain", "0")
				w.Header().Set("X-RateLimit-Requests-Expire", "1790000300000")
				_, _ = fmt.Fprintf(w, `{"code":%d,"msg":"synthetic failure; serverTime=1790000000000","data":{}}`, code)
			}))
			defer srv.Close()
			client := NewBaseHTTPClient("synthetic-key", "synthetic-secret", srv.URL, "", "hex")
			raw, err := client.RequestRaw(context.Background(), "POST", "/openApi/swap/v2/trade/order", nil)
			if err == nil || raw == nil || calls != 1 {
				t.Fatalf("business error lost or retried: %v", err)
			}
			var responseError *ResponseError
			if !errors.As(err, &responseError) || responseError.Receipt().Headers().Get("X-RateLimit-Requests-Expire") != "1790000300000" {
				t.Fatal("rate limit evidence lost")
			}
			if code == 100410 || code == 109429 {
				var rate *bxerrors.RateLimitException
				if !errors.As(err, &rate) || rate.Code != code {
					t.Fatal("rate classification/code lost")
				}
			}
			if code == 100421 {
				var auth *bxerrors.AuthenticationException
				if !errors.As(err, &auth) || auth.Code != code {
					t.Fatal("timestamp classification/code lost")
				}
			}
		})
	}
}

func TestQ4BarePermissionsFailClosed(t *testing.T) {
	for _, path := range []string{"/openApi/v1/account/apiPermissions", "/openApi/v1/account/apiRestrictions"} {
		for _, body := range []string{`{}`, `null`, `{"code":0,"data":{}}`, `{"permissions":null}`, `{"code":100413,"msg":"synthetic auth failure"}`} {
			t.Run(path+body, func(t *testing.T) {
				srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) { _, _ = w.Write([]byte(body)) }))
				defer srv.Close()
				client := NewBaseHTTPClient("", "", srv.URL, "", "hex")
				receipt, err := client.RequestRaw(context.Background(), "GET", path, nil)
				if err == nil || receipt == nil || string(receipt.BodyBytes()) != body {
					t.Fatal("invalid permission success or evidence loss")
				}
			})
		}
	}
}

func TestQ4RateHeadersRejectInvalidValues(t *testing.T) {
	h := safeHeaders(stdhttp.Header{"X-Ratelimit-Requests-Remain": []string{"secret"}, "X-Ratelimit-Requests-Expire": []string{"-1"}})
	if len(h) != 0 {
		t.Fatal("invalid rate metadata retained")
	}
}
