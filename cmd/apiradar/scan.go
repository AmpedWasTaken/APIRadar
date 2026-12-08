package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
	"github.com/AmpedWasTaken/APIRadar/internal/source"
)

func scanCommand(args []string, out, stderr io.Writer) error {
	args, err := leadingInput(args, "url")
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(stderr)

	target := flags.String("url", "", "Authorized HTTP(S) starting URL")
	authorized := flags.Bool("authorized", false, "Confirm permission to crawl")
	discoverBase := flags.Bool("discover-base", true, "Check the conventional /api root on authorized origin-root scans")
	labFallback := flags.Bool("lab-fallback", true, "Try bundled vocabulary after empty discovery in direct loopback labs")
	workers := flags.Int("workers", 4, "Concurrent requests (1-8)")
	pages := flags.Int("max-pages", 100, "Maximum requests (1-500)")
	depth := flags.Int("depth", 3, "Link depth (0-5)")
	compiler := flags.String("ts-compiler", "", "Trusted TypeScript compiler path (or APIRADAR_TS_COMPILER)")
	proxy := flags.String("proxy", "", "Fixed HTTP(S) inspection proxy")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	save := flags.String("out", "", "Save JSON inventory to a new file")
	details := flags.Bool("details", false, "Show fields and evidence")
	quiet := flags.Bool("quiet", false, "Suppress live progress on stderr")

	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar scan --url <url> --authorized [options]")
		fmt.Fprintln(stderr, "Example: apiradar scan --url https://example.test --authorized --out api.json")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *target == "" {
		return errors.New("provide a URL: apiradar scan --url <url> --authorized")
	}

	if !*authorized {
		return errors.New("only scan systems you have permission to test; confirm with --authorized")
	}
	if *asJSON && *save != "" {
		return errors.New("choose --json for stdout or --out for a file")
	}

	selected, err := source.CompilerPath(*compiler)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	var progress func(crawl.Progress)
	if !*quiet {
		progress = func(p crawl.Progress) {
			fmt.Fprintf(stderr, "  Scan  %d requests | %d resources | %d entries | %d queued | %d errors\n",
				p.Requests, p.Resources, p.Entries, p.Queued, p.Errors)
		}
	}

	result, err := crawl.Scan(ctx, crawl.Config{
		URL:          *target,
		Authorized:   *authorized,
		DiscoverBase: *discoverBase,
		LabFallback:  *labFallback,
		Workers:      *workers,
		MaxPages:     *pages,
		MaxDepth:     *depth,
		Proxy:        *proxy,
		Progress:     progress,
		Compiler:     selected,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(out, result)
	}
	if *save != "" {
		if err := saveReport(out, *save, result); err != nil {
			return err
		}
	}

	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	printEndpoints(out, result.Endpoints, *details)
	fmt.Fprintf(out, "\n  %d inventory entries | %d requests | %d resources analyzed | %d errors\n",
		len(result.Endpoints), result.Requests, result.Resources, result.Errors)
	if len(result.Endpoints) == 0 {
		fmt.Fprintln(out, "  No API entries collected. This does not mean the application has no API.")
	}
	fmt.Fprintf(out, "  Scripts: %d resources | %d lightweight analyses\n", result.Coverage.ScriptResources, result.Coverage.LexicalScripts)
	if !result.AST.Enabled {
		fmt.Fprintln(out, "  AST: unavailable in this build (use an official release binary)")
	}
	if result.AST.Enabled {
		fmt.Fprintf(out, "  AST: %d scripts analyzed | %d skipped | %d parse diagnostics\n", result.AST.Analyzed, result.AST.Skipped, result.AST.Diagnostics)
		if *details {
			for _, issue := range result.AST.Issues {
				fmt.Fprintf(out, "  Parse issue: %q:%d:%d (TS%d)\n", issue.File, issue.Line, issue.Column, issue.Code)
			}
		}
		if result.AST.Failed {
			fmt.Fprintln(out, "  AST analysis could not finish; existing crawl evidence retained")
		}
	}
	if result.Truncated {
		fmt.Fprintln(out, "  Coverage limited")
		fmt.Fprintf(out, "  Limits: %d depth | %d budget | %d oversized | %d unvisited\n",
			result.Coverage.DepthLimited, result.Coverage.BudgetLimited, result.Coverage.Oversized, result.Coverage.Unvisited)
	}
	if result.Coverage.FallbackReason != "" {
		fmt.Fprintf(out, "  Local lab fallback: %s (%d requests)\n", result.Coverage.FallbackReason, result.Coverage.FallbackRequests)
	}
	if result.StopReason != "" {
		fmt.Fprintf(out, "  Stopped: %s\n", result.StopReason)
	}
	return nil
}
