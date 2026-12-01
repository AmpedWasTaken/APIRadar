package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func loadReport(path string) ([]inventory.Endpoint, error) {
	data, err := readInput(path)
	if err != nil {
		return nil, err
	}
	return inventory.ParseReport(data)
}

func reportCommand(command string, args []string, out, stderr io.Writer) error {
	if command != "diff" {
		var err error
		args, err = leadingInput(args, "file")
		if err != nil {
			return err
		}
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "Saved JSON inventory")
	before := flags.String("before", "", "Previous inventory for diff")
	after := flags.String("after", "", "Current inventory for diff")
	path := flags.String("path", "", "Exact endpoint path")
	method := flags.String("method", "", "HTTP method")
	class := flags.String("evidence", "", "Filter by observed, declared, inferred or unknown")
	family := flags.String("family", "", "Filter by exact route family")
	category := flags.String("category", "", "Filter by route category")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	flags.Usage = func() {
		if command == "diff" {
			fmt.Fprintln(stderr, "Usage: apiradar diff --before old.json --after new.json [options]")
		} else {
			fmt.Fprintf(stderr, "Usage: apiradar %s <inventory.json> [options]\n", command)
		}
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	if command == "diff" {
		if *before == "" || *after == "" || *file != "" || *path != "" || *method != "" || *class != "" || *category != "" || *family != "" {
			return errors.New("use diff --before <file> --after <file>")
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
	if *file == "" || *before != "" || *after != "" {
		return fmt.Errorf("provide a saved inventory: apiradar %s <inventory.json>", command)
	}
	switch *class {
	case "", "observed", "declared", "inferred", "unknown":
	default:
		return errors.New("invalid evidence class")
	}
	entries, err := loadReport(*file)
	if err != nil {
		return err
	}
	filtered := make([]inventory.Endpoint, 0, len(entries))
	for _, e := range entries {
		if *path != "" && e.Path != *path {
			continue
		}
		if *method != "" && e.Method != strings.ToUpper(*method) {
			continue
		}
		if *class != "" && inventory.ClassifyEvidence(e.Evidence) != *class {
			continue
		}
		if *category != "" && !slices.Contains(e.RouteCategories, *category) {
			continue
		}
		if *family != "" && e.RouteProfile.Family != *family {
			continue
		}
		filtered = append(filtered, e)
	}
	if command == "schemas" {
		groups := inventory.Schemas(filtered)
		if *asJSON {
			return writeJSON(out, groups)
		}
		fmt.Fprintln(out, banner)
		fmt.Fprintln(out)
		for _, group := range groups {
			fmt.Fprintf(out, "  %s  %s  [%d fields | %d entries]\n", group.Fingerprint[:12], group.Direction, len(group.Fields), len(group.Members))
			for _, field := range group.Fields {
				fmt.Fprintf(out, "    %-24q %q\n", field.Name, field.Types)
			}
		}
		fmt.Fprintf(out, "\n  %d distinct field structures\n", len(groups))
		return nil
	}
	if command == "families" {
		groups := inventory.Families(filtered)
		if *asJSON {
			return writeJSON(out, groups)
		}
		fmt.Fprintln(out, banner)
		fmt.Fprintln(out)
		for _, group := range groups {
			fmt.Fprintf(out, "  %q  %q  [%d entries]\n", group.Origin, group.Family, group.Entries)
			methods := make([]string, 0, len(group.Methods))
			for method := range group.Methods {
				methods = append(methods, method)
			}
			sort.Strings(methods)
			for _, method := range methods {
				fmt.Fprintf(out, "    %-9q %d\n", method, group.Methods[method])
			}
			fmt.Fprintf(out, "    observed %d | declared %d | inferred %d | unknown %d\n",
				group.Evidence["observed"], group.Evidence["declared"], group.Evidence["inferred"], group.Evidence["unknown"])
			if group.Parent != "" {
				fmt.Fprintf(out, "    Parent: %q\n", group.Parent)
			}
			if len(group.Children) > 0 {
				fmt.Fprintf(out, "    Children: %q\n", group.Children)
			}
			if len(group.Versions) > 0 {
				fmt.Fprintf(out, "    Versions: %q\n", group.Versions)
			}
		}
		fmt.Fprintf(out, "\n  %d families | %d entries\n", len(groups), len(filtered))
		return nil
	}
	if command == "stats" {
		return writeJSON(out, inventory.Stats(filtered))
	}
	if *asJSON {
		return writeJSON(out, struct {
			Endpoints []inventory.Endpoint `json:"endpoints"`
		}{Endpoints: filtered})
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	printEndpoints(out, filtered, true)
	fmt.Fprintf(out, "\n  %d matching entries\n", len(filtered))
	if len(filtered) == 0 {
		fmt.Fprintln(out, "  No matching records. Check the inventory or remove filters.")
	}
	return nil
}
