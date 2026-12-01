package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecursiveResources(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<script src='/app.js'></script>"))
		case "/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write([]byte("import './chunk.mjs';"))
		case "/chunk.mjs":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write([]byte("import './app.js'; const manifest = '/manifest.json';"))
		case "/manifest.json":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("{\"route\":\"/api/items?limit=examplevalue\"}"))
		default:
			t.Errorf("unexpected request %q", r.URL.Path)
		}
	}))
	defer server.Close()
	r, err := Scan(context.Background(), Config{URL: server.URL, Authorized: true, Workers: 2, MaxPages: 10, MaxDepth: 5})
	if err != nil {
		t.Fatal(err)
	}
	if r.Requests != 4 || r.Resources != 4 || r.Errors != 0 {
		t.Fatalf("unexpected result %+v", r)
	}
	for _, e := range r.Endpoints {
		if e.Path == "/api/items" && e.Method == "UNKNOWN" && len(e.Sources) == 1 && e.Sources[0] == "/manifest.json" && len(e.Parameters) == 1 && e.Parameters[0].Name == "limit" {
			return
		}
	}
	t.Fatalf("missing candidate or provenance: %+v", r.Endpoints)
}
