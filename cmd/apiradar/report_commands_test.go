package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportCommands(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "api.json")
	if err := os.WriteFile(file, []byte(`{"endpoints":[{"method":"GET","path":"/products","evidence":["har"]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := run([]string{"stats", file}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "HTTP methods") || json.Valid(out.Bytes()) {
		t.Fatal("expected readable statistics")
	}
	out.Reset()
	if err := run([]string{"stats", file, "--json"}, &out, &stderr); err != nil || !json.Valid(out.Bytes()) {
		t.Fatal("expected JSON statistics:", err)
	}
	out.Reset()
	if err := run([]string{"diff", file, file}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Changed: 0") {
		t.Fatal("unexpected comparison")
	}
	if err := run([]string{"export", file, "--out", filepath.Join(dir, "openapi.json")}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
}
