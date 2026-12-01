package crawl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProgressAndCoverage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<a href='/next'>next</a>"))
	}))
	defer server.Close()

	var updates []Progress
	result, err := Scan(context.Background(), Config{
		URL:        server.URL,
		Authorized: true,
		Workers:    1,
		MaxPages:   10,
		MaxDepth:   0,
		Progress: func(p Progress) {
			updates = append(updates, p)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 || updates[0].Requests != 1 || updates[0].Resources != 1 {
		t.Fatalf("unexpected progress: %+v", updates)
	}
	if !result.Truncated || result.Coverage.DepthLimited != 1 || result.Coverage.StatusCodes[200] != 1 {
		t.Fatalf("unexpected coverage: %+v", result)
	}
}

func TestCancelledCoverage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := Scan(ctx, Config{
		URL:        "https://example.test",
		Authorized: true,
		Workers:    1,
		MaxPages:   1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.StopReason != "cancelled" || !result.Truncated || result.Requests != 0 || result.Coverage.Unvisited != 1 {
		t.Fatalf("unexpected cancelled result: %+v", result)
	}
}
