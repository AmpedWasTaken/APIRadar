//go:build !windows

package main

import "os"

func enableTerminal(_, _ *os.File) (func(), error) {
	return func() {}, nil
}
