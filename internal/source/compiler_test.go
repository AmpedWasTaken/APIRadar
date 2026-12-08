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
	if len(result.Issues) == 0 || result.Issues[0].File != "broken.ts" || result.Issues[0].Code == 0 || result.Issues[0].Line != 1 {
		t.Fatalf("missing parse issue location: %+v", result.Issues)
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

func TestTypeScriptBindings(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	results, err := analyzeScripts(compiler, []scriptInput{{File: "client.ts", Source: "import api from \"axios\";\ninterface Payload { title: string; quantity: number }\nconst payload: Payload = { title: \"example\", quantity: 2 };\napi.post('/items', payload);\nfunction mock(fetch: (path: string) => void) { fetch('/not-a-request'); }\nfunction mock2(api: { get: (path: string) => void }) { api.get('/not-a-client'); }\n"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || len(results[0].Endpoints) != 1 {
		t.Fatalf("unexpected binding results: %+v", results)
	}
	e := results[0].Endpoints[0]
	if e.Path != "/items" || len(e.Parameters) != 2 {
		t.Fatalf("missing typed request fields: %+v", e)
	}
	for _, field := range e.Parameters {
		if field.Source != "script-type-reference" || field.Type == "" {
			t.Fatalf("unexpected field: %+v", field)
		}
	}
}

func TestTypeScriptNestedTypes(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	results, err := analyzeScripts(compiler, []scriptInput{{File: "client.ts", Source: "import api from \"axios\";\ninterface Item { label: string; note?: string; nested: { count: number }; parent: Item; variant: \"red\" | \"blue\" }\nconst item: Item = {} as Item;\napi.post('/items', item);"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || len(results[0].Endpoints) != 1 {
		t.Fatalf("unexpected result: %+v", results)
	}
	fields := results[0].Endpoints[0].Parameters
	if len(fields) != 6 {
		t.Fatalf("unexpected field count: %+v", fields)
	}
	for _, field := range fields {
		switch field.Name {
		case "note":
			if field.Required || field.Type != "string|undefined" {
				t.Fatalf("unexpected optional field: %+v", field)
			}
		case "nested.count":
			if !field.Required || field.Type != "number" {
				t.Fatalf("unexpected nested field: %+v", field)
			}
		case "variant":
			if field.Type != "string" {
				t.Fatalf("literal values should not be exported: %+v", field)
			}
		}
	}
}

func TestTypeScriptCrossFileTypes(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	results, err := analyzeScripts(compiler, []scriptInput{
		{File: "types.ts", Source: "export interface Payload { title: string; count: number }"},
		{File: "client.ts", Source: "import type { Payload } from './types'; import api from 'axios'; const payload: Payload = {} as Payload; api.post('/items', payload);"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || len(results[1].Endpoints) != 1 || len(results[1].Endpoints[0].Parameters) != 2 {
		t.Fatalf("cross-file types not resolved: %+v", results)
	}
}

func TestTypeScriptShorthandParameters(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	results, err := analyzeScripts(compiler, []scriptInput{{File: "client.ts", Source: "import api from 'axios'; const page = 1; const limit = 20; const title = 'privatevalue'; api.get('/items', {params: {page, limit, ...other, [dynamic]: 1}}); api.post('/items', {title, nested: {count: 2}});"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || len(results[0].Endpoints) != 2 {
		t.Fatalf("unexpected result: %+v", results)
	}
	want := map[string]string{"GET:page": "query", "GET:limit": "query", "POST:title": "body", "POST:nested": "body", "POST:nested.count": "body"}
	for _, endpoint := range results[0].Endpoints {
		for _, field := range endpoint.Parameters {
			key := endpoint.Method + ":" + field.Name
			if want[key] != field.In || field.Source != "script-source-reference" {
				t.Fatalf("unexpected field: %+v", field)
			}
			delete(want, key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing fields: %+v", want)
	}
	raw, err := json.Marshal(results)
	if err != nil || strings.Contains(string(raw), "privatevalue") {
		t.Fatal("source values leaked")
	}
}
