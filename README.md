<p align="center">
  <img src="assets/header.svg" alt="APIRadar" width="100%">
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/APIRadar/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

API reconnaissance and discovery in Go. Collect routes, understand their structure and inspect the evidence behind them.

## Install

Download the binary for your OS from [GitHub Releases](https://github.com/AmpedWasTaken/APIRadar/releases). Release binaries built with the bundled runtime include TypeScript AST support automatically, without Node.js, npm, or configuration.

For a lightweight source build:

```sh
go install github.com/AmpedWasTaken/APIRadar/cmd/apiradar@main
```

## Quick start

Open the interactive terminal workspace with `apiradar tui`, or load a saved inventory with `apiradar tui --file api.json`. Fill the scan form, confirm authorization, and browse collected endpoints and their evidence without leaving the terminal. Mouse navigation works in compatible VT terminals. Use `apiradar tui --project my-project` to automatically save completed or partial scan reports locally, then Ctrl+L to reopen recent scans. Project storage is opt-in and reports may contain sensitive application details.

```sh
apiradar scan --url https://example.test --authorized --out api.json
apiradar inspect --file api.json
```

Analyze a local project with `apiradar analyze --dir ./app`, or import a capture with `apiradar import --har capture.har`. Use `--out` to save a report and `--json` for JSON on stdout.

## Compositional route analysis

**Understand the structure of an API, not just its URLs.**

<p align="center">
  <img src="assets/route-analysis.svg" alt="Route analysis: protocol, version, resource, identifier, nested resource and action." width="100%">
</p>

Classify collected routes, recognize nested resources and group related endpoints without losing their original paths or evidence.

## Features

- Recursive discovery of linked application resources.
- Go, JavaScript and TypeScript source analysis, with bundled compiler-backed AST mode in official releases.
- HAR and OpenAPI imports, request and response field analysis.
- Resource families, schema fingerprints and inventory comparison.
- Deterministic JSON reports and draft OpenAPI export.

## Commands

| Command | What it does |
| --- | --- |
| `tui` | Interactive scan and inventory workspace |
| `scan --url <url> --authorized` | Collect API references |
| `analyze --dir <directory>` | Read local source |
| `import --har <file>` | Import recorded traffic |
| `inspect --file <file>` | View endpoints |
| `explore --file <file>` | Browse results interactively |
| `stats --file <file>` | View totals |
| `wordlists --file <file>` | Offline comparison with SecLists or local vocabulary |
| `families --file <file>` | Group resources |
| `schemas --file <file>` | Group field structures |
| `diff` / `merge` / `export` | Manage inventories |

Run `apiradar help <command>` for examples and options. Positional inputs are also supported as shortcuts.

## Documentation

[Usage and scan limits](docs/usage.md) · [Source analysis](docs/source-analysis.md) · [Inventory and exports](docs/inventory.md) · [Development](docs/development.md)

For authorized assessments only. Route references are not verified requests, and scan coverage is not exhaustive. Review reports before sharing.
