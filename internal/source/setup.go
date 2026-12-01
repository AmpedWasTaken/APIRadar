package source

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// CompilerPath uses only explicit user configuration. It never searches the
// application being analyzed or loads its dependencies.
func CompilerPath(explicit string) (string, error) {
	path := explicit
	if path == "" {
		path = os.Getenv("APIRADAR_TS_COMPILER")
	}
	if path == "" {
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
