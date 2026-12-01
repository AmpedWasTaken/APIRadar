# Development

[Back to APIRadar](../README.md)

## Install

Build and install from the repository with Go:

```sh
go install github.com/AmpedWasTaken/APIRadar/cmd/apiradar@main
```

The release workflow builds versioned Windows, Linux and macOS archives for amd64 and arm64 with SHA256 checksums. A branch named `release/v0.1.0` triggers an artifact-only build; a version tag triggers the build and creates a draft GitHub release. The workflow tests formatting, Go code and TypeScript integration before packaging. Release drafts require review before publication.

## Build

Go 1.25 or newer (required by the HTML tokenizer dependency).

```sh
go build -o apiradar ./cmd/apiradar
go test ./...
```

On Windows use `-o apiradar.exe` instead.

```sh
apiradar import --har capture.har
apiradar import --openapi openapi.json --json
apiradar import --har capture.har --openapi openapi.json --json > apiradar.json
```

This is an early development version. Import mode does not send network requests. HAR paths are kept as observed and can contain sensitive identifiers; query and body values and header values are not exported. Review reports before sharing. OpenAPI paths are stored without an origin unless you supply --spec-origin. Exact origin/method/path matches are merged; matching full-segment path templates are reported as candidates, never automatically merged. Local component references, nested request and response fields, and numeric declared response codes are supported. External references, YAML, security requirements and complex schema compositions are not fully supported. Response field values are not exported. Only import traffic you are authorized to inspect.

## Performance checks

```sh
go test ./...
go test -bench BenchmarkInventoryMerge -benchmem ./internal/inventory
go test -fuzz FuzzJSONFields -fuzztime 15s ./internal/importer
```

Inventory field merges use indexed exact evidence records. JSON structure analysis deduplicates fields and caps depth, visited nodes and emitted records. Very large or deeply nested inputs may yield incomplete metadata; these limits are not a guarantee of exhaustive coverage.

## Roadmap

- Improve HTML and JavaScript parsing and coverage.
- Add richer discovery evidence and interactive result browsing.
- Better path templates, schema and parameter correlation.
- Browser capture integration and richer OpenAPI export.
- Benchmark measurements and validation of packaged releases.
