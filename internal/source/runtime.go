package source

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

var embeddedNode, embeddedCompiler []byte

func bundledAvailable() bool {
	return len(embeddedNode) != 0 && len(embeddedCompiler) != 0
}

func unpackRuntime() (string, string, func(), error) {
	if !bundledAvailable() {
		return "", "", nil, errors.New("bundled AST runtime unavailable")
	}
	dir, err := os.MkdirTemp("", "apiradar-ast-")
	if err != nil {
		return "", "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	name := "node"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	node := filepath.Join(dir, name)
	compiler := filepath.Join(dir, "typescript.js")
	if err := unpackAsset(node, embeddedNode, 0700); err != nil {
		cleanup()
		return "", "", nil, err
	}
	if err := unpackAsset(compiler, embeddedCompiler, 0600); err != nil {
		cleanup()
		return "", "", nil, err
	}
	return node, compiler, cleanup, nil
}

func unpackAsset(name string, data []byte, mode os.FileMode) error {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer reader.Close()
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	return errors.Join(copyErr, closeErr)
}
