package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestLocalLabFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<h1>Home</h1>"))
		case "/api/ads":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"manifest":"/manifest.json"}`))
		case "/manifest.json":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"reference":"/api/items"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	result, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, LabFallback: true, Workers: 1, MaxPages: 40, MaxDepth: 3})
	if err != nil || result.Coverage.FallbackReason != "match" || result.Coverage.FallbackRequests < 2 || result.Requests > 40 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
	found := map[string]bool{}
	for _, e := range result.Endpoints {
		found[e.Path] = true
	}
	if !found["/api/ads"] || !found["/manifest.json"] || !found["/api/items"] {
		t.Fatalf("missing linked discovery evidence: %+v", result.Endpoints)
	}
}

func TestLocalLabFallbackSkipsExistingAndWildcard(t *testing.T) {
	for _, existing := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" && !existing {
				w.Header().Set("Content-Type", "text/html")
				w.Write([]byte("<h1>Home</h1>"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"generic":true}`))
		}))
		result, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, LabFallback: true, Workers: 1, MaxPages: 5, MaxDepth: 2})
		server.Close()
		if err != nil {
			t.Fatal(err)
		}
		if existing {
			if result.Requests != 1 || result.Coverage.FallbackRequests != 0 {
				t.Fatalf("fallback ran for existing entries: %+v", result)
			}
		} else if result.Requests != 2 || len(result.Endpoints) != 0 || result.Coverage.FallbackReason != "inconclusive_control" {
			t.Fatalf("wildcard incorrectly accepted: %+v", result)
		}
	}
}

func TestLocalLabFallbackScope(t *testing.T) {
	for _, target := range []string{"https://example.test/", "http://localhost/", "http://192.168.1.1/", "http://127.0.0.1/path"} {
		u, err := url.Parse(target)
		if err != nil || localLabFallback(u, Config{MaxDepth: 3}) {
			t.Fatalf("unexpected eligible target %s", target)
		}
	}
	u, _ := url.Parse("http://127.0.0.1/")
	if !localLabFallback(u, Config{MaxDepth: 3}) || localLabFallback(u, Config{MaxDepth: 3, Proxy: "http://127.0.0.1:8080"}) {
		t.Fatal("invalid loopback scope")
	}
}
