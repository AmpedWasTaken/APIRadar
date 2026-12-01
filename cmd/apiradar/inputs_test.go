package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFriendlyCLI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inventory.json")
	var out, stderr bytes.Buffer
	if err := run([]string{"analyze", dir, "--out", path}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"inspect", path}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No matching records") {
		t.Fatal("empty inventory explanation missing")
	}
	if err := run([]string{"analyze", dir, "--out", path}, &out, &stderr); err == nil {
		t.Fatal("existing report overwritten")
	}
	if err := run([]string{"analyze", dir, "--dir", dir}, &out, &stderr); err == nil {
		t.Fatal("ambiguous input accepted")
	}
	if err := run([]string{"scan", "https://example.test"}, &out, &stderr); err == nil || !strings.Contains(err.Error(), "--authorized") {
		t.Fatal("authorization confirmation missing")
	}
	if err := run([]string{"analyze", "--dir", dir, "--json"}, &out, &stderr); err != nil {
		t.Fatal("legacy form failed:", err)
	}
}
