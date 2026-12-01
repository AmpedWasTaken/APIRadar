package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFixedProxyAndRateLimit(t *testing.T) {
	var requests atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Host != "example.test" {
			t.Errorf("unexpected proxy target %q", r.URL.Host)
		}
		w.WriteHeader(http.StatusTooManyRequests)
		w.Header().Set("Retry-After", "30")
	}))
	defer proxy.Close()
	r, err := Scan(context.Background(), Config{URL: "http://example.test", Authorized: true, Workers: 1, MaxPages: 10, MaxDepth: 3, Proxy: proxy.URL})
	if err != nil {
		t.Fatal(err)
	}
	if r.StopReason != "rate_limited" || !r.Truncated || requests.Load() != 1 {
		t.Fatalf("unexpected result %+v", r)
	}
}

func TestInvalidProxy(t *testing.T) {
	_, err := Scan(context.Background(), Config{URL: "https://example.test", Authorized: true, Workers: 1, MaxPages: 1, Proxy: "file:///tmp/proxy"})
	if err == nil {
		t.Fatal("invalid proxy accepted")
	}
}
