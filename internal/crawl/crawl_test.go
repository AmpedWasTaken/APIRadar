package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestScan(t *testing.T) {
	var external atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { external.Add(1) }))
	defer other.Close()
	var queries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			queries.Add(1)
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<a href='/api/items'>Items</a><script src='/app.js'></script><a href='" + other.URL + "'>external</a><a href='/ignored?q=1'>query</a>"))
		case "/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write([]byte("const route = '/api/profile';"))
		case "/api/items":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("{\"items\":[{\"id\":1}]}"))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	r, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, Workers: 2, MaxPages: 10, MaxDepth: 2})
	if err != nil {
		t.Fatal(err)
	}
	if r.Requests != 3 || len(r.Endpoints) != 3 || external.Load() != 0 || queries.Load() != 0 {
		t.Fatalf("unexpected result: %+v", r)
	}
	for _, e := range r.Endpoints {
		if e.Path == "/api/profile" && e.Method != "UNKNOWN" {
			t.Fatal("unobserved method was assumed")
		}
		if e.Path == "/api/items" && e.Method == "GET" && len(e.ResponseFields) == 0 {
			t.Fatal("missing response evidence")
		}
	}
}

func TestAuthorization(t *testing.T) {
	_, err := Scan(context.Background(), Config{URL: "https://example.test", Workers: 1, MaxPages: 1})
	if err == nil {
		t.Fatal("missing authorization accepted")
	}
}
