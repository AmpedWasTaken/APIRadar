package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func exportCommand(args []string, out, stderr io.Writer) error {
	args, err := leadingInput(args, "file")
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "Saved JSON inventory")
	origin := flags.String("origin", "", "Exact origin (empty for origin-less declarations)")
	save := flags.String("out", "", "Save OpenAPI JSON to a new file")
	format := flags.String("format", "openapi", "Output format")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar export --file inventory.json --out openapi.json [options]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *file == "" || *format != "openapi" || flags.NArg() != 0 {
		return errors.New("use export --file <inventory.json> [--out openapi.json] [--origin <url>]")
	}
	entries, err := loadReport(*file)
	if err != nil {
		return err
	}
	selected := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "origin" {
			selected = true
		}
	})
	if !selected {
		origins := map[string]bool{}
		for _, e := range entries {
			origins[e.Origin] = true
		}
		if len(origins) > 1 {
			return fmt.Errorf("inventory has multiple origins; specify --origin")
		}
		for value := range origins {
			*origin = value
		}
	}
	doc, err := inventory.OpenAPIDraft(entries, *origin)
	if err != nil {
		return err
	}
	if *save != "" {
		return saveReport(out, *save, doc)
	}
	return writeJSON(out, doc)
}
