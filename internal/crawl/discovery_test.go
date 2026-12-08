package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDiscoverUnlinkedAPIRoot(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<h1>Home</h1>"))
		case "/api":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"version":1}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	result, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, DiscoverBase: true, Workers: 1, MaxPages: 2, MaxDepth: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.Requests != 2 || len(result.Endpoints) != 1 || result.Endpoints[0].Path != "/api" || result.Endpoints[0].Method != "GET" {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, cfg := range []Config{
		{MaxPages: 1, MaxDepth: 1, DiscoverBase: true},
		{MaxPages: 2, MaxDepth: 0, DiscoverBase: true},
		{MaxPages: 2, MaxDepth: 1, DiscoverBase: false},
	} {
		cfg.URL, cfg.Authorized, cfg.Workers = server.URL, true, 1
		result, err := Scan(context.Background(), cfg)
		if err != nil || result.Requests != 1 || len(result.Endpoints) != 0 {
			t.Fatalf("unexpected bounded result: %+v, %v", result, err)
		}
	}
}

func TestBaseDiscoveryRejectsNonAPIResponses(t *testing.T) {
	for _, tc := range []struct {
		name, media, body string
		status            int
	}{
		{"json404", "application/json", `{"error":"missing"}`, 404},
		{"htmlFallback", "text/html", "<h1>Home</h1>", 200},
		{"invalidJSON", "application/json", "<h1>Home</h1>", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/" {
					w.Header().Set("Content-Type", "text/html")
					w.Write([]byte("<h1>Home</h1>"))
					return
				}
				w.Header().Set("Content-Type", tc.media)
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer server.Close()
			result, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, DiscoverBase: true, Workers: 1, MaxPages: 2, MaxDepth: 1})
			if err != nil || result.Requests != 2 || len(result.Endpoints) != 0 || result.Coverage.StatusCodes[tc.status] == 0 {
				t.Fatalf("unexpected result: %+v, %v", result, err)
			}
		})
	}
}

func TestRedirectScopeAndBudget(t *testing.T) {
	var external atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		external.Add(1)
	}))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/api", http.StatusFound)
		case "/api":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"ok":true}`))
		case "/external":
			http.Redirect(w, r, other.URL, http.StatusFound)
		case "/query":
			http.Redirect(w, r, "/api?token=sample", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()
	for _, tc := range []struct {
		path                             string
		budget, depth, requests, entries int
	}{
		{"/", 2, 1, 2, 1},
		{"/", 1, 1, 1, 0},
		{"/", 2, 0, 1, 0},
		{"/external", 2, 1, 1, 0},
		{"/query", 2, 1, 1, 0},
		{"/loop", 2, 1, 1, 0},
	} {
		t.Run(tc.path, func(t *testing.T) {
			result, err := Scan(context.Background(), Config{URL: server.URL + tc.path, Authorized: true, Workers: 1, MaxPages: tc.budget, MaxDepth: tc.depth})
			if err != nil || result.Requests != tc.requests || len(result.Endpoints) != tc.entries || external.Load() != 0 {
				t.Fatalf("unexpected result: %+v, %v", result, err)
			}
		})
	}
}
