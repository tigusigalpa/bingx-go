package services

import (
	"io"
	stdhttp "net/http"
	"strings"

	bxhttp "github.com/tigusigalpa/bingx-go/v2/http"
)

type offlineServiceTransport struct{}

func (offlineServiceTransport) RoundTrip(req *stdhttp.Request) (*stdhttp.Response, error) {
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	return &stdhttp.Response{StatusCode: 200, ContentLength: -1, Header: make(stdhttp.Header), Body: io.NopCloser(strings.NewReader(`{"code":0,"data":{}}`)), Request: req}, nil
}

// Old validation tests must not resolve api.test.com or submit requests to it.
// Contract-specific tests separately inspect real loopback wire requests.
func newOfflineServiceClient() *bxhttp.BaseHTTPClient {
	return bxhttp.NewBaseHTTPClientWithOptions("key", "secret", "https://api.test.com", "", "base64", bxhttp.WithHTTPClient(&stdhttp.Client{Transport: offlineServiceTransport{}}))
}
