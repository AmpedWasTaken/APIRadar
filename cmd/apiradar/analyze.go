package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/source"
)

func analyzeCommand(args []string, out, stderr io.Writer) error {
	args, err := leadingInput(args, "dir")
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "", "Local application project directory")
	compiler := flags.String("ts-compiler", "", "Absolute path to a trusted TypeScript compiler JS file (enables AST mode)")
	save := flags.String("out", "", "Save JSON inventory to a new file")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar analyze --dir <directory> [options]")
		fmt.Fprintln(stderr, "Example: apiradar analyze --dir ./app --out source.json")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *dir == "" || flags.NArg() != 0 {
		return errors.New("provide a local directory: apiradar analyze --dir <directory>")
	}
	if *asJSON && *save != "" {
		return errors.New("choose --json for stdout or --out for a file")
	}
	selected, err := source.CompilerPath(*compiler)
	if err != nil {
		return err
	}
	result, err := source.AnalyzeWithCompiler(*dir, selected)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(out, result)
	}
	if *save != "" {
		if err := saveReport(out, *save, result); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	printEndpoints(out, result.Endpoints, true)
	fmt.Fprintf(out, "\n  %d entries | %d files analyzed | %d skipped\n",
		len(result.Endpoints), result.Files, result.Skipped)
	fmt.Fprintf(out, "  Script parser: %s | %d parse diagnostics\n", result.ScriptParser, result.ParseDiagnostics)
	for _, issue := range result.Issues {
		fmt.Fprintf(out, "  Parse issue: %q:%d:%d (TS%d)\n", issue.File, issue.Line, issue.Column, issue.Code)
	}
	if result.Truncated {
		fmt.Fprintln(out, "  Coverage limited")
	}
	return nil
}
