package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/source"
)

func analyzeCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "", "Local application project directory")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *dir == "" || flags.NArg() != 0 {
		return errors.New("provide --dir <project>")
	}
	result, err := source.Analyze(*dir)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(out, result)
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	printEndpoints(out, result.Endpoints, true)
	fmt.Fprintf(out, "\n  %d entries | %d files analyzed | %d skipped\n",
		len(result.Endpoints), result.Files, result.Skipped)
	if result.Truncated {
		fmt.Fprintln(out, "  Coverage limited")
	}
	return nil
}
