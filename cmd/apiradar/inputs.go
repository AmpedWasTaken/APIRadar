package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// A leading positional input is shorthand for the existing named option.
// Options can follow that input; the older flag-only form still works.
func leadingInput(args []string, name string) ([]string, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return args, nil
	}
	for _, arg := range args[1:] {
		option := strings.TrimLeft(arg, "-")
		if strings.HasPrefix(arg, "-") && (option == name || strings.HasPrefix(option, name+"=")) {
			return nil, fmt.Errorf("provide the input once, not both a positional input and --%s", name)
		}
	}
	return append([]string{"--" + name, args[0]}, args[1:]...), nil
}

func saveReport(out io.Writer, path string, value any) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("save report %q: %w (choose a new filename)", path, err)
	}
	writeErr := writeJSON(file, value)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	fmt.Fprintf(out, "  Saved JSON report: %q\n", path)
	return nil
}
