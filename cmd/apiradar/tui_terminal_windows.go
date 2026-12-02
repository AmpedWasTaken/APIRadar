package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func enableTerminal(in, out *os.File) (func(), error) {
	input, output := windows.Handle(in.Fd()), windows.Handle(out.Fd())
	var inMode, outMode uint32
	if err := windows.GetConsoleMode(input, &inMode); err != nil {
		return nil, err
	}
	if err := windows.GetConsoleMode(output, &outMode); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(input, inMode|0x0200); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(output, outMode|0x0001|0x0004); err != nil {
		_ = windows.SetConsoleMode(input, inMode)
		return nil, err
	}
	return func() {
		_ = windows.SetConsoleMode(input, inMode)
		_ = windows.SetConsoleMode(output, outMode)
	}, nil
}
