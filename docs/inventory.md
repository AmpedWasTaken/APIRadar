# Inventory and reports

[Back to APIRadar](../README.md)

## Current features

- Import HAR captures and OpenAPI 3.x JSON documents locally.
- Inventory HTTP methods, paths, query and header names, request body fields, observed and declared status codes, response field names/types and observed response media types.
- Record request media types and fixed authentication-header indicators from HAR captures without exporting credentials. These indicators do not establish that authentication is required or accepted.
- Deduplicate observations by origin, method and path.
- Keep observed and declared evidence separate; export deterministic JSON.
- No AI services; HTML parsing uses the Go x/net tokenizer.

## Inspect a capture

`apiradar import --har capture.har --openapi openapi.json --spec-origin https://example.test --method GET --details`

Use `--path /api/items` to filter to an exact path. `--json` exports the full structured result.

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
apiradar stats inventory.json
apiradar stats inventory.json --json
apiradar diff previous.json inventory.json --json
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
apiradar export inventory.json --origin https://example.test --out openapi.json
```

Export one exact origin at a time. Unknown methods and unsupported path patterns are excluded, not guessed. The draft includes recorded/declared status codes and path placeholders; original field and evidence records are retained in the `x-apiradar-record` extension. Request and response contracts are not asserted from partial samples. Review the document before using it as an API contract.

## Import notes

This is an early development version. Import mode does not send network requests. HAR paths are kept as observed and can contain sensitive identifiers; query and body values and header values are not exported. Review reports before sharing. OpenAPI paths are stored without an origin unless you supply --spec-origin. Exact origin/method/path matches are merged; matching full-segment path templates are reported as candidates, never automatically merged. Local component references, nested request and response fields, and numeric declared response codes are supported. External references, YAML, security requirements and complex schema compositions are not fully supported. Response field values are not exported. Only import traffic you are authorized to inspect.

## Evidence correlation

Method-less references are linked to collected methods only when the explicit origin and path match. These links do not establish which method a reference actually uses. HTTP and HAR observations can be matched against declared OpenAPI or Go path templates with matching origin and method. Origin-less records are not automatically assigned an origin. Links are recomputed from the current inventory, rather than trusted from imported derived metadata.

OpenAPI schema expansion is bounded by depth, field count and a shared 20,000-node traversal budget per request/response direction per operation. Media and status traversal is deterministic. A partial imported field set is not proof of a complete schema.

## Interactive explorer

Run `apiradar explore --file api.json` to browse saved records offline. Enter a record number for details, `/text` to search paths, `/` to reset, `n` or `p` for paging, and `q` to quit. The explorer is line-oriented and works without terminal-specific dependencies.

## Compare field structures

Use `apiradar schemas --file api.json` to list fingerprints, then `apiradar schemas --file api.json --similar <fingerprint>` to compare one structure with the other structures of the same direction. Use the full fingerprint or its unique 12-character prefix. The name score is the number of shared names divided by the union of names. Type matches count exact recorded type sets only for shared fields with types on both sides. The report displays the top 20 nonzero overlaps and supports `--json`. It does not assert schema compatibility.
