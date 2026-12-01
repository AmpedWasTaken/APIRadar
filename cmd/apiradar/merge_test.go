package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMergeCommand(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.json")
	second := filepath.Join(dir, "second.json")
	if err := os.WriteFile(first, []byte(`{"endpoints":[{"origin":"https://example.test","method":"GET","path":"/items","evidence":["har"]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte(`{"endpoints":[{"origin":"https://example.test","method":"GET","path":"/items","evidence":["openapi"]},{"method":"GET","path":"/items","evidence":["go-source"]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := run([]string{"merge", first, second}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	var result mergedReport
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Inputs != 2 || len(result.Endpoints) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, endpoint := range result.Endpoints {
		if endpoint.Origin != "" && len(endpoint.Evidence) != 2 {
			t.Fatalf("lost evidence: %+v", endpoint)
		}
	}
}
