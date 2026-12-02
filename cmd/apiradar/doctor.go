package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/source"
)

func doctorCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	flags.SetOutput(stderr)
	compiler := flags.String("ts-compiler", "", "Trusted compiler path (or APIRADAR_TS_COMPILER)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("use apiradar doctor")
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintf(out, "\n  Version: %s\n", version)
	path, err := source.CompilerPath(*compiler)
	if err != nil {
		return err
	}
	if path == source.BundledCompiler {
		fmt.Fprintln(out, "  Script parser: bundled TypeScript AST (no setup required)")
	} else if path == "" {
		fmt.Fprintln(out, "  Script parser: lightweight (source build)")
		fmt.Fprintln(out, "  Official release binaries include the AST runtime.")
	} else {
		fmt.Fprintln(out, "  Script parser: AST configured")
		fmt.Fprintf(out, "  Compiler: %q\n", path)
	}
	return nil
}
