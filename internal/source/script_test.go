package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScriptReferences(t *testing.T) {
	root := t.TempDir()
	data := []byte("// fetch('/comment')\nconst example = \"fetch('/string')\";\nfetch('/products?limit=10');\naxios.post('/orders', { name: 'test' });\nfetch('/profile', options);\nfetch('/dynamic' + id);\nfetch('https://example.test/other');\n")
	if err := os.WriteFile(filepath.Join(root, "client.ts"), data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Analyze(root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 1 || len(result.Endpoints) != 3 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, e := range result.Endpoints {
		if e.Path == "/products" && (e.Method != "GET" || len(e.Parameters) != 1 || e.Parameters[0].Name != "limit") {
			t.Fatalf("missing query metadata: %+v", e)
		}
		if e.Path == "/profile" && e.Method != "UNKNOWN" {
			t.Fatalf("unexpected method: %+v", e)
		}
	}
}
