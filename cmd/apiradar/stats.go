package main

import (
	"fmt"
	"io"
	"sort"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func printStats(out io.Writer, summary inventory.Summary) {
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	fmt.Fprintf(out, "  %-22s %d\n", "Entries", summary.Entries)
	fmt.Fprintf(out, "  %-22s %d\n", "Origins", summary.Origins)
	fmt.Fprintf(out, "  %-22s %d\n", "Parameter records", summary.Parameters)
	fmt.Fprintf(out, "  %-22s %d\n", "Response field records", summary.ResponseFields)
	fmt.Fprintf(out, "  %-22s %d\n", "Resource families", len(summary.Families))
	fmt.Fprintln(out, "\n  Evidence")
	for _, class := range []string{"observed", "declared", "inferred", "unknown"} {
		fmt.Fprintf(out, "    %-20s %d\n", class, summary.Classes[class])
	}
	fmt.Fprintln(out, "\n  HTTP methods")
	methods := make([]string, 0, len(summary.Methods))
	for method := range summary.Methods {
		methods = append(methods, method)
	}
	sort.Strings(methods)
	for _, method := range methods {
		fmt.Fprintf(out, "    %-20q %d\n", method, summary.Methods[method])
	}
}
