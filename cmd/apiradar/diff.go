package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func diffCommand(args []string, out, stderr io.Writer) error {
	if len(args) >= 2 && !strings.HasPrefix(args[0], "-") && !strings.HasPrefix(args[1], "-") {
		args = append([]string{"--before", args[0], "--after", args[1]}, args[2:]...)
	}

	flags := flag.NewFlagSet("diff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	before := flags.String("before", "", "Previous inventory")
	after := flags.String("after", "", "Current inventory")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar diff --before old.json --after new.json [options]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *before == "" || *after == "" || flags.NArg() != 0 {
		return errors.New("provide two inventories: apiradar diff --before old.json --after new.json")
	}

	a, err := loadReport(*before)
	if err != nil {
		return err
	}
	b, err := loadReport(*after)
	if err != nil {
		return err
	}
	result := inventory.Diff(a, b)
	if *asJSON {
		return writeJSON(out, result)
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintf(out, "\n  Added: %d | Removed: %d | Changed: %d\n", len(result.Added), len(result.Removed), len(result.Changed))
	fmt.Fprintln(out, "\n  Added")
	printEndpoints(out, result.Added, false)
	fmt.Fprintln(out, "\n  Removed from inventory")
	printEndpoints(out, result.Removed, false)
	fmt.Fprintln(out, "\n  Changed")
	for _, change := range result.Changed {
		printEndpoints(out, []inventory.Endpoint{change.After}, false)
	}
	fmt.Fprintln(out, "\n  Inventory differences do not prove server-side changes.")
	return nil
}
