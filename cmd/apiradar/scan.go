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
)

func scanCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(stderr)

	target := flags.String("url", "", "Authorized HTTP(S) starting URL")
	authorized := flags.Bool("authorized", false, "Confirm permission to crawl")
	workers := flags.Int("workers", 4, "Concurrent requests (1-8)")
	pages := flags.Int("max-pages", 100, "Maximum requests (1-500)")
	depth := flags.Int("depth", 3, "Link depth (0-5)")
	proxy := flags.String("proxy", "", "Fixed HTTP(S) inspection proxy")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	details := flags.Bool("details", false, "Show fields and evidence")
	quiet := flags.Bool("quiet", false, "Suppress live progress on stderr")

	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar scan --url <url> --authorized [options]")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *target == "" {
		return errors.New("provide --url and --authorized")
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
		URL:        *target,
		Authorized: *authorized,
		Workers:    *workers,
		MaxPages:   *pages,
		MaxDepth:   *depth,
		Proxy:      *proxy,
		Progress:   progress,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(out, result)
	}

	fmt.Fprintln(out, banner)
	fmt.Fprintln(out)
	printEndpoints(out, result.Endpoints, *details)
	fmt.Fprintf(out, "\n  %d inventory entries | %d requests | %d resources analyzed | %d errors\n",
		len(result.Endpoints), result.Requests, result.Resources, result.Errors)
	if result.Truncated {
		fmt.Fprintln(out, "  Coverage limited")
		fmt.Fprintf(out, "  Limits: %d depth | %d budget | %d oversized | %d unvisited\n",
			result.Coverage.DepthLimited, result.Coverage.BudgetLimited, result.Coverage.Oversized, result.Coverage.Unvisited)
	}
	if result.StopReason != "" {
		fmt.Fprintf(out, "  Stopped: %s\n", result.StopReason)
	}
	return nil
}
