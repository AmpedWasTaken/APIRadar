package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

const explorerPageSize = 15

func exploreCommand(args []string, out, stderr io.Writer) error {
	args, err := leadingInput(args, "file")
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("explore", flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "Saved JSON inventory")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar explore --file <inventory.json>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *file == "" || flags.NArg() != 0 {
		return errors.New("provide a saved inventory: apiradar explore --file api.json")
	}
	entries, err := loadReport(*file)
	if err != nil {
		return err
	}
	return explore(entries, os.Stdin, out)
}

func explore(entries []inventory.Endpoint, in io.Reader, out io.Writer) error {
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out, "\n  Inventory explorer (offline)")
	fmt.Fprintln(out, "  Enter a number to inspect, /text to search paths, n/p to navigate, q to quit.")
	reader := bufio.NewScanner(in)
	reader.Buffer(make([]byte, 4096), 16384)
	filtered := entries
	offset := 0

	for {
		end := min(offset+explorerPageSize, len(filtered))
		fmt.Fprintf(out, "\n  Records %d-%d of %d\n", min(offset+1, len(filtered)), end, len(filtered))
		for i := offset; i < end; i++ {
			e := filtered[i]
			fmt.Fprintf(out, "  %3d  %-9q %-10s %q\n", i+1, e.Method, inventory.ClassifyEvidence(e.Evidence), e.Origin+e.Path)
		}
		fmt.Fprint(out, "\n  explore> ")
		if !reader.Scan() {
			return reader.Err()
		}
		line := strings.TrimSpace(reader.Text())
		switch line {
		case "q", "quit":
			return nil
		case "n":
			if end < len(filtered) {
				offset = end
			}
		case "p":
			offset = max(0, offset-explorerPageSize)
		case "", "help", "?":
			fmt.Fprintln(out, "  number: inspect | /text: path search | /: reset | n/p: next/previous | q: quit")
		default:
			if strings.HasPrefix(line, "/") {
				query := strings.ToLower(strings.TrimSpace(line[1:]))
				filtered = make([]inventory.Endpoint, 0)
				for _, endpoint := range entries {
					if strings.Contains(strings.ToLower(endpoint.Path), query) {
						filtered = append(filtered, endpoint)
					}
				}
				offset = 0
				continue
			}
			index, err := strconv.Atoi(line)
			if err != nil || index < 1 || index > len(filtered) {
				fmt.Fprintln(out, "  Choose a record number or enter help.")
				continue
			}
			printEndpoints(out, filtered[index-1:index], true)
		}
	}
}
