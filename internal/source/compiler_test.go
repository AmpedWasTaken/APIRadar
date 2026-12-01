package source

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeScriptCompiler(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	root := t.TempDir()
	data := []byte("import client from \"axios\";\nconst jsx = <div>hello</div>;\nclient.post('/orders', { name: 'test', details: { count: 2 } });\nfetch('/products?limit=10', { method: 'PATCH', headers: { Authorization: 'secret' }, body: JSON.stringify({ active: true }) });\nclient.request({ url: '/items', method: 'GET', params: { page: 1 } });\nfetch('/dynamic' + id);\nconst text = \"fetch('/fake')\";\n")
	if err := os.WriteFile(filepath.Join(root, "client.tsx"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "broken.ts"), []byte("const = ;"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := AnalyzeWithCompiler(root, compiler)
	if err != nil {
		t.Fatal(err)
	}
	if result.ScriptParser != "typescript-ast" || result.Files != 1 || result.Skipped != 1 ||
		result.ParseDiagnostics == 0 || !result.Truncated || len(result.Endpoints) != 3 {
		t.Fatalf("unexpected AST result: %+v", result)
	}
	for _, endpoint := range result.Endpoints {
		if endpoint.Path == "/products" && (endpoint.Method != "PATCH" || len(endpoint.Parameters) != 3) {
			t.Fatalf("incorrect fetch metadata: %+v", endpoint)
		}
		if endpoint.Path == "/orders" && (endpoint.Method != "POST" || len(endpoint.Parameters) != 3) {
			t.Fatalf("incorrect body metadata: %+v", endpoint)
		}
	}
	raw, err := json.Marshal(result)
	if err != nil || strings.Contains(string(raw), "secret") {
		t.Fatal("unexpected credential data")
	}
}
