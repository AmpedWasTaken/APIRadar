package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/importer"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

const maxInput = 64 << 20

func importCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	flags.SetOutput(stderr)

	har := flags.String("har", "", "HAR capture")
	spec := flags.String("openapi", "", "OpenAPI 3.x JSON document")
	save := flags.String("out", "", "Save JSON inventory to a new file")
	asJSON := flags.Bool("json", false, "Write JSON to stdout")
	details := flags.Bool("details", false, "Show fields and evidence")
	origin := flags.String("spec-origin", "", "Explicit origin for the supplied API spec")
	path := flags.String("path", "", "Filter by exact endpoint path")
	method := flags.String("method", "", "Filter by HTTP method")

	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: apiradar import --har <file> [options]")
		fmt.Fprintln(stderr, "       apiradar import --openapi <file> [options]")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || (*har == "" && *spec == "") {
		return errors.New("provide --har or --openapi")
	}
	if *asJSON && *save != "" {
		return errors.New("choose --json for stdout or --out for a file")
	}
	if *har != "" && *har == *spec {
		return errors.New("HAR and OpenAPI inputs must be separate files")
	}
	if *origin != "" {
		if *spec == "" {
			return errors.New("--spec-origin requires --openapi")
		}
		u, err := url.Parse(*origin)
		if err != nil || u.Hostname() == "" || u.User != nil ||
			(u.Scheme != "http" && u.Scheme != "https") ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" ||
			u.ForceQuery || u.Fragment != "" {
			return errors.New("--spec-origin must be an HTTP(S) origin without path or credentials")
		}
		*origin = u.Scheme + "://" + u.Host
	}

	dst := inventory.New()
	if *har != "" {
		data, err := readInput(*har)
		if err != nil {
			return err
		}
		if err := importer.HAR(data, dst); err != nil {
			return err
		}
	}
	if *spec != "" {
		data, err := readInput(*spec)
		if err != nil {
			return err
		}
		declared := inventory.New()
		if err := importer.OpenAPI(data, declared); err != nil {
			return err
		}
		for _, endpoint := range declared.Endpoints() {
			endpoint.Origin = *origin
			dst.Add(endpoint)
		}
	}

	endpoints := inventory.LinkTemplates(dst.Endpoints())
	filtered := make([]inventory.Endpoint, 0, len(endpoints))
	for _, endpoint := range endpoints {
		if *path != "" && endpoint.Path != *path {
			continue
		}
		if *method != "" && endpoint.Method != strings.ToUpper(*method) {
			continue
		}
		filtered = append(filtered, endpoint)
	}

	result := struct {
		Version   string               `json:"version"`
		Endpoints []inventory.Endpoint `json:"endpoints"`
	}{Version: version, Endpoints: filtered}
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
	printEndpoints(out, filtered, *details)
	fmt.Fprintf(out, "\n  %d inventory entries\n", len(filtered))
	return nil
}

func readInput(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxInput {
		return nil, errors.New("input exceeds 64 MiB")
	}
	return data, nil
}

func writeJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
