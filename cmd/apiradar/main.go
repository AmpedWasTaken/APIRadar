package main

import (
	"fmt"
	"io"
	"os"
)

var version = "0.1.0-dev"

const banner = "  (*)  APIRADAR\n  API Reconnaissance & Discovery"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "apiradar:", err)
		os.Exit(1)
	}
}

func run(args []string, out, stderr io.Writer) error {
	if len(args) == 0 {
		printHelp(out)
		return nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			return run([]string{args[1], "--help"}, out, stderr)
		}
		printHelp(out)
		return nil
	case "version", "--version":
		fmt.Fprintln(out, version)
		return nil
	case "tui":
		return tuiCommand(args[1:], out, stderr)
	case "explore":
		return exploreCommand(args[1:], out, stderr)
	case "doctor":
		return doctorCommand(args[1:], out, stderr)
	case "wordlists":
		return wordlistsCommand(args[1:], out, stderr)
	case "diff":
		return diffCommand(args[1:], out, stderr)
	case "inspect", "stats", "families", "schemas":
		return reportCommand(args[0], args[1:], out, stderr)
	case "analyze":
		return analyzeCommand(args[1:], out, stderr)
	case "merge":
		return mergeCommand(args[1:], out, stderr)
	case "export":
		return exportCommand(args[1:], out, stderr)
	case "scan":
		return scanCommand(args[1:], out, stderr)
	case "import":
		return importCommand(args[1:], out, stderr)
	default:
		return fmt.Errorf("unknown command %q (see apiradar --help)", args[0])
	}
}

func printHelp(out io.Writer) {
	fmt.Fprintln(out, banner)
	fmt.Fprintln(out, `
  Quick start
    apiradar scan --url https://example.test --authorized --out api.json
    apiradar analyze --dir ./app --out source.json
    apiradar inspect --file api.json

  Collect
    scan       Discover API references from an authorized URL
    analyze    Read local application source
    import     Read HAR captures or OpenAPI documents

  Explore
    tui        Open the interactive API workspace
    inspect    View endpoints and their evidence
    explore    Browse a saved inventory interactively
    stats      See inventory totals
    families   Group endpoints by resource
    schemas    Group matching field structures
    wordlists  Compare inventory with local vocabulary

  Manage
    diff       Compare two inventories
    merge      Combine inventories
    export     Export a draft OpenAPI document

  Other
    doctor     Check parser setup
    version    Print the installed version
    help       Show command help

  Run apiradar help <command> for examples and options.
  Named input flags or positional shortcuts are supported.
  Use --json for machine-readable output.`)
}
