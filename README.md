<p align="center">
  <img src="assets/header.svg" alt="APIRadar" width="100%">
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

APIRadar builds an evidence-backed API inventory for authorized security assessments.

## Current features

- Import HAR captures and OpenAPI 3.x JSON documents locally.
- Inventory HTTP methods, paths, query and header names, request body fields, observed and declared status codes, response field names/types and observed response media types.
- Deduplicate observations by origin, method and path.
- Keep observed and declared evidence separate; export deterministic JSON.
- No third-party Go dependencies or AI services.

## Build

Go 1.22 or newer.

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

This is an early development version. It does not send network requests. HAR paths are kept as observed and can contain sensitive identifiers; query and body values and header values are not exported. Review reports before sharing. OpenAPI paths are stored without an origin unless you supply --spec-origin. Exact origin/method/path matches are merged; matching full-segment path templates are reported as candidates, never automatically merged. Local component references, nested request and response fields, and numeric declared response codes are supported. External references, YAML, security requirements and complex schema compositions are not fully supported. Response field values are not exported. Only import traffic you are authorized to inspect.

## Inspect a capture

`apiradar import --har capture.har --openapi openapi.json --spec-origin https://example.test --method GET --details`

Use `--path /api/items` to filter to an exact path. `--json` exports the full structured result.

## Roadmap

- Explicit scope and bounded, non-mutating live discovery.
- Static analysis of application-provided route references.
- Better path templates, schema and parameter correlation.
- Browser capture integration and OpenAPI export.
- Benchmarks, cross-platform builds and release automation.
