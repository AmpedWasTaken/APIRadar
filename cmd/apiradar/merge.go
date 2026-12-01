package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

type mergedReport struct {
	Version   string               `json:"version"`
	Inputs    int                  `json:"inputs"`
	Endpoints []inventory.Endpoint `json:"endpoints"`
}

func mergeCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("merge", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar merge <first.json> <second.json> [...]")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() < 2 || flags.NArg() > 32 {
		return errors.New("provide between 2 and 32 saved inventories")
	}

	dst := inventory.New()
	for _, path := range flags.Args() {
		entries, err := loadReport(path)
		if err != nil {
			return fmt.Errorf("read inventory %q: %w", path, err)
		}
		for _, endpoint := range entries {
			dst.Add(endpoint)
		}
	}
	return writeJSON(out, mergedReport{
		Version:   version,
		Inputs:    flags.NArg(),
		Endpoints: inventory.LinkTemplates(dst.Endpoints()),
	})
}
