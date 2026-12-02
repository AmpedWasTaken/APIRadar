package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNextRouteInventory(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.json":                            `{"dependencies":{"next":"15.0.0"}}`,
		"src/app/(group)/api/items/[id]/route.ts": "export function GET() {}",
		"src/app/api/files/[[...parts]]/route.ts": "export const POST = () => {}",
		"src/app/_private/route.ts":               "export function GET() {}",
		"src/app/@slot/route.ts":                  "export function GET() {}",
		"src/app/(.)intercept/route.ts":           "export function GET() {}",
		"src/pages/api/status/index.ts":           "export default function handler() {}",
		".next/server/app/route.js":               "fetch('/generated')",
		"src/app/page.tsx":                        "export default function Page() {}",
	}
	for name, content := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := Analyze(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Endpoints) != 3 {
		t.Fatalf("unexpected routes: %+v", result.Endpoints)
	}
	for _, endpoint := range result.Endpoints {
		if endpoint.Method != "UNKNOWN" || endpoint.Origin != "" || endpoint.EvidenceClass != "inferred" {
			t.Fatalf("unexpected evidence: %+v", endpoint)
		}
		switch endpoint.Path {
		case "/api/items/{id}":
			if len(endpoint.Parameters) != 1 || !endpoint.Parameters[0].Required {
				t.Fatalf("missing required path parameter: %+v", endpoint)
			}
		case "/api/files/{parts...}":
			if len(endpoint.Parameters) != 1 || endpoint.Parameters[0].Required {
				t.Fatalf("missing optional path parameter: %+v", endpoint)
			}
		case "/api/status":
		default:
			t.Fatalf("unexpected route: %+v", endpoint)
		}
	}
}

func TestTypeScriptNextRouteExports(t *testing.T) {
	compiler := os.Getenv("APIRADAR_TS_COMPILER")
	if compiler == "" {
		t.Skip("set APIRADAR_TS_COMPILER to a trusted compiler")
	}
	results, err := analyzeScripts(compiler, []scriptInput{
		{File: "app/api/items/route.ts", RouteExports: true, Source: "export async function GET() {}; export const POST = () => {}; function PATCH() {}; export type DELETE = string"},
		{File: "app/api/other/route.ts", Source: "export function GET() {}"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || len(results[0].RouteMethods) != 2 || results[0].RouteMethods[0] != "GET" || results[0].RouteMethods[1] != "POST" || len(results[1].RouteMethods) != 0 {
		t.Fatalf("unexpected route exports: %+v", results)
	}
}
