# Usage

[Back to APIRadar](../README.md)

## Quick start

```sh
apiradar scan https://example.test --authorized --out api.json
apiradar inspect api.json
apiradar families api.json
apiradar schemas api.json
```

For offline project analysis, use `apiradar analyze ./app --out source.json`. To import recorded traffic, use `apiradar import --har capture.har --out capture.json`. The `--out` option saves a JSON inventory without overwriting an existing file. Use `--json` instead to stream JSON to stdout. Named input flags such as `--url`, `--dir` and `--file` remain supported. Run `apiradar help <command>` for all options.

## Usage

```sh
apiradar scan --url https://example.test --authorized
apiradar scan --url https://example.test --authorized --details --json
```

The scan uses an HTML5 tokenizer for link attributes and follows same-origin HTML links, JavaScript imports, CSS imports and referenced static JSON/JS/CSS resources recursively. It recognizes JSON responses and reports API-looking literals as candidates with source paths and query parameter names. By default, downloaded scripts also receive lightweight analysis of literal fetch and axios calls, including paths without an API prefix. Source references do not establish the runtime origin. Dynamic code execution and unlinked server files are not covered. It only sends GET requests, follows query-free same-origin redirects within the normal depth and request limits, and does not probe arbitrary candidate paths. For an authorized scan starting at the origin root, it checks the conventional `/api` path after a successful root response; disable this check in the CLI with `--discover-base=false`. Successful valid JSON responses are recorded as HTTP observations, not proof of API semantics; JSON error responses are retained in status counters rather than added as observed API entries. Defaults: 4 workers, 100 requests, depth 3. Use `--workers`, `--max-pages`, and `--depth` to adjust the bounds. Only scan authorized environments; GET requests can still have side effects on improperly designed servers. A scan is not an exhaustive API inventory.

## Scan progress

Scan progress is written to stderr after each request batch, leaving stdout available for a clean JSON report. Use `--quiet` to suppress progress. Reports track HTTP status counts, duplicate links, crawl limits, oversized responses and unvisited queued resources. Cancellation returns partial results. These counters describe known limitations, not the percentage of all endpoints discovered.

## Inspection proxy

```sh
apiradar scan --url https://example.test --authorized --proxy http://127.0.0.1:8080
```

Route a scan through a fixed inspection proxy, such as Burp Suite or ZAP. HTTPS verification remains enabled; configure a trusted proxy CA in the operating system when appropriate. The crawler stops scheduling new batches after HTTP 429 or 403 and reports the reason. Already in-flight requests may finish. There is no proxy rotation or automatic access-control bypass. Environment proxy settings are not used unless an explicit proxy is supplied.

## Recursive discovery

The crawler processes new resource links until the queue is empty or a configured limit is reached. Cycles are deduplicated. Candidate API methods remain unknown unless separately observed or declared. Resource references are not treated as verified requests.

## Automatic AST analysis

Official bundled release binaries enable AST analysis automatically. For a lightweight source build, optionally configure `APIRADAR_TS_COMPILER` (see [source analysis](source-analysis.md)) or pass `--ts-compiler` to scan. The same parser processes already downloaded JavaScript resources, up to 128 files and 16 MiB, without executing code or scheduling extra requests. Source-derived routes have no assumed runtime origin. AST failures retain existing inventory records, fall back to lightweight analysis when possible, and mark coverage limited. Scan summaries report downloaded script resources, lightweight analysis counts and whether AST analysis was enabled.

## Offline wordlist comparison

```sh
apiradar wordlists api.json
apiradar wordlists api.json --kind parameter --list params.txt --json
```

Compare saved inventory metadata against the bundled SecLists API endpoint dataset or a custom local dictionary. Reports include unique term counts, exact case-sensitive overlap, matching inventory entries and a SHA-256 dictionary fingerprint. Endpoint paths normalize one leading slash; parameter names remain exact. The bundled snapshot is attributed under MIT in `internal/wordlist/data/`. This command performs no HTTP requests and does not create candidate endpoints. Vocabulary overlap is not a measure of total API coverage.
