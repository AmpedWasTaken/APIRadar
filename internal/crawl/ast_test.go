package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestCrawlAST(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<script src='/app.js'></script>"))
		case "/app.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write([]byte("fetch('/products', {method: 'POST', body: JSON.stringify({name: 'sample'})});"))
		default:
			t.Errorf("unexpected request %q", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	result, err := Scan(context.Background(), Config{
		URL: server.URL, Authorized: true, Workers: 1, MaxPages: 5, MaxDepth: 2, Compiler: compiler,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Requests != 2 || result.AST.Analyzed != 1 || result.AST.Failed {
		t.Fatalf("unexpected AST coverage: %+v", result)
	}
	for _, endpoint := range result.Endpoints {
		if endpoint.Path == "/products" && endpoint.Method == "POST" && endpoint.Origin == "" && len(endpoint.Parameters) == 1 {
			return
		}
	}
	t.Fatalf("missing source reference: %+v", result.Endpoints)
}
