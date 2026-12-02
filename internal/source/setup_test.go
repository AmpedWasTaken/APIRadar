package source

import (
	"path/filepath"
	"testing"
)

func TestCompilerConfiguration(t *testing.T) {
	t.Setenv("APIRADAR_TS_COMPILER", "relative.js")
	if _, err := CompilerPath(""); err == nil {
		t.Fatal("relative compiler path accepted")
	}
	t.Setenv("APIRADAR_TS_COMPILER", "")
	expected := ""
	if bundledAvailable() {
		expected = BundledCompiler
	}
	if path, err := CompilerPath(""); err != nil || path != expected {
		t.Fatalf("unexpected default: %q %v", path, err)
	}
	missing := filepath.Join(t.TempDir(), "missing.js")
	if _, err := CompilerPath(missing); err == nil {
		t.Fatal("missing compiler accepted")
	}
}
