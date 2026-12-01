<p align="center">
  <img src="assets/header.svg" alt="APIRadar" width="100%">
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

APIRadar is a standalone Go tool for API reconnaissance and discovery in authorized security assessments. Build an evidence-backed inventory from linked application resources, local source code, recorded HTTP traffic and API specifications.

## Quick start

```sh
apiradar scan https://example.test --authorized --out api.json
apiradar inspect api.json
apiradar families api.json
apiradar schemas api.json
```

For offline project analysis, use `apiradar analyze ./app --out source.json`. To import recorded traffic, use `apiradar import --har capture.har --out capture.json`. The `--out` option saves a JSON inventory without overwriting an existing file. Use `--json` instead to stream JSON to stdout. Named input flags such as `--url`, `--dir` and `--file` remain supported. Run `apiradar help <command>` for all options.

## Compositional route analysis

**Understand the structure of an API, not just its URLs.** APIRadar breaks collected paths into meaningful components and groups related resources into logical families.

<p align="center">
  <img src="assets/route-analysis.svg" alt="Example: /api/v2/products/42/comments/search is classified into protocol, version, parent resource, identifier, nested resource and action." width="100%">
</p>

Recognize nested resource relationships, common compound resource names, version markers and identifiers while preserving the original origin, method, path and evidence. Conventional HTTP operation labels are included when the method is known. Each profile includes ordered segment roles, resource depth, identifier kinds and adjacent resource context, and a heuristic collection/member/action structure. Compound aliases recognize kebab-case, snake_case and camelCase spellings. Unrecognized segments mark the structure as partial.

```sh
apiradar inspect --file inventory.json --family "products > comments"
```

This classification is deterministic and descriptive. It organizes collected routes, does not assert their runtime behavior and does not generate additional request targets.

## Usage

```sh
apiradar scan --url https://example.test --authorized
apiradar scan --url https://example.test --authorized --details --json
```

The scan follows same-origin HTML links, JavaScript imports, CSS imports and referenced static JSON/JS/CSS resources recursively. It recognizes JSON responses and reports API-looking literals as candidates with source paths and query parameter names. Dynamic code execution and unlinked server files are not covered. It only sends GET requests, does not follow redirects or query-bearing links, and does not probe candidate paths. Defaults: 4 workers, 100 requests, depth 3. Use `--workers`, `--max-pages`, and `--depth` to adjust the bounds. Only scan authorized environments; GET requests can still have side effects on improperly designed servers. A scan is not an exhaustive API inventory.

## Scan progress

Scan progress is written to stderr after each request batch, leaving stdout available for a clean JSON report. Use `--quiet` to suppress progress. Reports track HTTP status counts, duplicate links, crawl limits, oversized responses and unvisited queued resources. Cancellation returns partial results. These counters describe known limitations, not the percentage of all endpoints discovered.

## Inspection proxy

```sh
apiradar scan --url https://example.test --authorized --proxy http://127.0.0.1:8080
```

Route a scan through a fixed inspection proxy, such as Burp Suite or ZAP. HTTPS verification remains enabled; configure a trusted proxy CA in the operating system when appropriate. The crawler stops scheduling new batches after HTTP 429 or 403 and reports the reason. Already in-flight requests may finish. There is no proxy rotation or automatic access-control bypass. Environment proxy settings are not used unless an explicit proxy is supplied.

## Recursive discovery

The crawler processes new resource links until the queue is empty or a configured limit is reached. Cycles are deduplicated. Candidate API methods remain unknown unless separately observed or declared. Resource references are not treated as verified requests.

## Current features

- Import HAR captures and OpenAPI 3.x JSON documents locally.
- Inventory HTTP methods, paths, query and header names, request body fields, observed and declared status codes, response field names/types and observed response media types.
- Record request media types and fixed authentication-header indicators from HAR captures without exporting credentials. These indicators do not establish that authentication is required or accepted.
- Deduplicate observations by origin, method and path.
- Keep observed and declared evidence separate; export deterministic JSON.
- No third-party Go dependencies or AI services.

## Install

Build and install from the repository with Go:

```sh
go install github.com/AmpedWasTaken/APIRadar/cmd/apiradar@main
```

The tag-triggered release workflow prepares Windows, Linux and macOS archives for amd64 and arm64 with SHA256 checksums. Release drafts require review before publication.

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

This is an early development version. Import mode does not send network requests. HAR paths are kept as observed and can contain sensitive identifiers; query and body values and header values are not exported. Review reports before sharing. OpenAPI paths are stored without an origin unless you supply --spec-origin. Exact origin/method/path matches are merged; matching full-segment path templates are reported as candidates, never automatically merged. Local component references, nested request and response fields, and numeric declared response codes are supported. External references, YAML, security requirements and complex schema compositions are not fully supported. Response field values are not exported. Only import traffic you are authorized to inspect.

## Inspect a capture

`apiradar import --har capture.har --openapi openapi.json --spec-origin https://example.test --method GET --details`

Use `--path /api/items` to filter to an exact path. `--json` exports the full structured result.

## Local source analysis

```sh
apiradar analyze --dir ./my-go-app --json > source.json
```

Analyze supplied application source offline. The default lightweight analyzer recognizes literal fetch and axios calls. For real JavaScript/TypeScript syntax trees, install Node.js and a trusted TypeScript 5.9 compiler separately from the project being analyzed, then use its absolute compiler file path:

```sh
apiradar analyze --dir ./frontend --ts-compiler /absolute/path/to/typescript/lib/typescript.js --json
```

AST mode supports JS/JSX/TS/TSX syntax, direct fetch and axios calls, default axios import aliases, literal request options, query and header names, and nested literal body field names and types. It records file/line/column and counts syntax diagnostics. A single-file virtual compiler host checks local symbol bindings and extracts explicitly annotated body properties from local interfaces and type literals. Type-derived fields are separately labeled; they are not observed request payloads. Nested local object types, optional properties and primitive unions are retained, with cycle and depth limits. Required flags on type-derived fields describe TypeScript declarations, not server validation. It does not execute target source, resolve project modules, reconstruct dynamic URLs, or perform full project type checking. The explicit compiler is trusted executable code; never select a compiler from an untrusted target project. The AST worker has a 90-second deadline, 1,000-file and 32 MiB source budget. Ordinary CLI operation remains standalone; AST mode requires Node and the compiler.

Analyze supplied Go source offline with the standard Go AST parser. The initial analyzer recognizes literal net/http package-level Handle and HandleFunc declarations, including explicit Go 1.22 method patterns and path variables. It records file and line evidence, skips test files and dependency directories, and does not execute application code. Receiver-based routers, dynamic expressions, host-qualified patterns and framework-specific routing are not yet supported; results are static declarations, not runtime verification.

## Route categories

Collected paths are classified compositionally using protocol and version segments, singular/plural resource aliases, numeric or UUID identifiers, named placeholders and action labels. Nested resources form ordered families, such as `products > comments`, while the original method, origin and path remain unchanged. The `route_profile` object exposes categories, versions, resources, actions, segment shape, family and conventional HTTP operation labels. These labels describe collected evidence, do not prove behavior, and never generate new request targets. Use `apiradar inspect --file inventory.json --family "products > comments"` to filter an exact resource family; `stats` includes family counts.

## Shared field structures

```sh
apiradar schemas --file inventory.json
apiradar schemas --file inventory.json --json
```

Group identical collected request-body or response field structures by deterministic SHA-256 fingerprints of field names and types. Different field types remain distinct; evidence sources are retained for each member. Identical partial field sets do not establish that endpoints share a complete schema or backend model. Request and response structures remain separate. No payload values are included in fingerprints.

## Resource family reports

```sh
apiradar families --file inventory.json
apiradar families --file inventory.json --category catalog --json
```

Group existing inventory records by exact origin and logical resource family. Reports include method counts, version markers, category and action labels, and evidence-class totals. Parent and child relationships link only families already present under the same origin. Unclassified routes remain visible. Families are analytical groupings, not proof that different routes share an implementation.

## Saved inventories

```sh
apiradar scan --url https://example.test --authorized --json > inventory.json
apiradar inspect --file inventory.json --path /api/items
apiradar stats --file inventory.json
apiradar diff --before previous.json --after inventory.json --json
```

Filter saved results with `apiradar inspect --file inventory.json --evidence observed --category catalog`. Evidence classes describe provenance: observed traffic, declared routes, inferred references, or unknown. A class is not a vulnerability or validation of route behavior. The class is recomputed from evidence labels when a report is loaded; reports are not cryptographically authenticated.

These commands work offline. A removed inventory entry does not prove a server route was removed; discovery coverage can differ between scans. Statistics count evidence records rather than unique logical parameters.

## Combine inventories

```sh
apiradar merge scan.json capture.json source.json > combined.json
apiradar inspect --file combined.json
```

Merge 2 to 32 saved inventories offline. Only exact origin, method and path matches are merged; origin-less entries remain separate. Original endpoint evidence is retained. The combined document does not imply complete crawl coverage, and input-level crawl statistics are not combined.

## OpenAPI draft export

```sh
apiradar export --file inventory.json --format openapi --origin https://example.test > openapi.json
```

Export one exact origin at a time. Unknown methods and unsupported path patterns are excluded, not guessed. The draft includes recorded/declared status codes and path placeholders; original field and evidence records are retained in the `x-apiradar-record` extension. Request and response contracts are not asserted from partial samples. Review the document before using it as an API contract.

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
