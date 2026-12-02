package source

import (
	"context"
	"testing"
)

func TestBundledCompiler(t *testing.T) {
	if !bundledAvailable() {
		t.Skip("release runtime not embedded")
	}
	t.Setenv("APIRADAR_TS_COMPILER", "")
	t.Setenv("PATH", t.TempDir())
	selected, err := CompilerPath("")
	if err != nil || selected != BundledCompiler {
		t.Fatalf("bundled compiler not selected: %q %v", selected, err)
	}
	results, err := AnalyzeScriptBatch(context.Background(), selected, []ScriptInput{
		{File: "app.ts", Source: "fetch('/items', {method: 'POST'})"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || len(results[0].Endpoints) != 1 || results[0].Endpoints[0].Method != "POST" {
		t.Fatalf("unexpected AST output: %+v", results)
	}
}
