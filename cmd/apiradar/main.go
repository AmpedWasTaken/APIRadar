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
	case "inspect", "stats", "diff", "families", "schemas":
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
  Usage
    apiradar <command> [options]

  Commands
    scan       Discover API references from an authorized URL
    import     Read HAR captures or OpenAPI documents
    analyze    Inspect local Go, JavaScript and TypeScript files
    inspect    Inspect a saved API inventory
    stats      Summarize a saved inventory
    families   Group collected routes by resource family
    schemas    Group recorded field structures
    diff       Compare saved inventories
    merge      Combine saved inventories
    export     Export a draft OpenAPI document
    version    Print the installed version
    help       Show command help

  Examples
    apiradar scan --url https://example.test --authorized
    apiradar import --har capture.har --details

  Run apiradar <command> --help for options.`)
}
