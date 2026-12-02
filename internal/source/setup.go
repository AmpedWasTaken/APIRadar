package source

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const BundledCompiler = "bundled"

// CompilerPath prefers explicit configuration, then the release's embedded
// compiler. It never searches the application being analyzed.
func CompilerPath(explicit string) (string, error) {
	path := explicit
	if path == "" {
		path = os.Getenv("APIRADAR_TS_COMPILER")
	}
	if path == "" {
		if bundledAvailable() {
			return BundledCompiler, nil
		}
		return "", nil
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("TypeScript compiler path must be absolute")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("TypeScript compiler file unavailable")
	}
	if _, err := exec.LookPath("node"); err != nil {
		return "", fmt.Errorf("Node.js is required for TypeScript AST analysis")
	}
	return path, nil
}
