package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnalyze(t *testing.T) {
	root := t.TempDir()
	data := []byte(`package app
import web "net/http"
func init() {
	web.HandleFunc("GET /items/{id}", handler)
	web.HandleFunc("/health", handler)
	other.HandleFunc("POST /ignored", handler)
}
`)
	if err := os.WriteFile(filepath.Join(root, "routes.go"), data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Analyze(root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 1 || len(result.Endpoints) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, e := range result.Endpoints {
		if e.Path == "/items/{id}" {
			if e.Method != "GET" || len(e.Parameters) != 1 || len(e.Sources) != 1 {
				t.Fatalf("missing declaration metadata: %+v", e)
			}
		}
	}
}
