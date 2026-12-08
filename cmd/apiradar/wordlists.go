package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/AmpedWasTaken/APIRadar/internal/wordlist"
)

func wordlistsCommand(args []string, out, stderr io.Writer) error {
	args, err := leadingInput(args, "file")
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("wordlists", flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "Saved JSON inventory")
	list := flags.String("list", "", "Local dictionary (default: bundled SecLists endpoints)")
	kind := flags.String("kind", "endpoint", "Dictionary kind: endpoint or parameter")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *file == "" || flags.NArg() != 0 {
		return fmt.Errorf("provide a saved inventory: apiradar wordlists <inventory.json>")
	}
	if *kind != "endpoint" && *kind != "parameter" {
		return fmt.Errorf("invalid dictionary kind")
	}
	var dictionary wordlist.Dictionary
	if *list == "" {
		if *kind != "endpoint" {
			return fmt.Errorf("parameter comparison requires a local --list")
		}
		dictionary, err = wordlist.Bundled()
	} else {
		f, openErr := os.Open(*list)
		if openErr != nil {
			return openErr
		}
		defer f.Close()
		dictionary, err = wordlist.Load(f, *kind)
	}
	if err != nil {
		return err
	}
	entries, err := loadReport(*file)
	if err != nil {
		return err
	}
	s := wordlist.Compare(entries, dictionary, *kind)
	if *asJSON {
		return writeJSON(out, s)
	}
	fmt.Fprintln(out, banner)
	fmt.Fprintf(out, "\n  Offline %s vocabulary comparison\n", s.Kind)
	fmt.Fprintf(out, "  Dictionary: %d unique terms\n  SHA-256: %s\n", s.DictionarySize, s.DictionaryHash)
	fmt.Fprintf(out, "  Inventory: %d unique terms | %d matched | %d unmatched\n", s.InventoryTerms, s.MatchedTerms, s.UnmatchedTerms)
	fmt.Fprintf(out, "  Matching inventory entries: %d/%d\n", s.MatchingEntries, s.TotalEntries)
	fmt.Fprintln(out, "  Vocabulary overlap is not API discovery coverage. No requests sent.")
	return nil
}
