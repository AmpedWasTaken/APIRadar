# Source analysis

[Back to APIRadar](../README.md)

## Local source analysis

```sh
apiradar analyze --dir ./my-go-app --json > source.json
```

Analyze supplied application source offline. Official bundled release binaries use TypeScript AST automatically, including on machines without Node.js or npm. Source-only builds retain the lightweight analyzer for literal fetch and axios calls. Developers using a source build can optionally supply an external trusted compiler:

```sh
apiradar analyze --dir ./frontend --ts-compiler /absolute/path/to/typescript/lib/typescript.js --json
```

AST mode supports JS/JSX/TS/TSX syntax, direct fetch and axios calls, default axios import aliases, literal request options, query and header names, and nested literal body field names and types. It records file/line/column and counts syntax diagnostics. A virtual compiler host checks symbol bindings and extracts explicitly annotated body properties from interfaces and type literals, including relative imports among supplied files. Type-derived fields are separately labeled; they are not observed request payloads. Nested local object types, optional properties and primitive unions are retained, with cycle and depth limits. Required flags on type-derived fields describe TypeScript declarations, not server validation. It does not execute target source, load external packages, reconstruct dynamic URLs, or perform full project type checking. The explicit compiler is trusted executable code; never select a compiler from an untrusted target project. The AST worker has a 90-second deadline, 1,000-file and 32 MiB source budget. Release builds embed the runtime and compiler and unpack them into a temporary directory for each AST batch. Source builds require an external Node.js and compiler only if AST mode is explicitly configured.

Analyze supplied Go source offline with the standard Go AST parser. The initial analyzer recognizes literal net/http package-level Handle and HandleFunc declarations, including explicit Go 1.22 method patterns and path variables. It records file and line evidence, skips test files and dependency directories, and does not execute application code. Receiver-based routers, dynamic expressions, host-qualified patterns and framework-specific routing are not yet supported; results are static declarations, not runtime verification.

## Next.js route inventory

When the supplied project root has a package.json declaring Next.js, local analysis includes conventional App Router route files and Pages Router API files, including src/ layouts, route groups and dynamic path parameters. Without AST mode these are inferred route-file references with UNKNOWN methods. With AST mode, directly exported named HTTP handler functions and arrow functions are reported as source declarations. Pages Router methods and indirect/re-exported handlers remain unknown. Custom extensions, base paths, rewrites, interception, and runtime deployment behavior are not inferred. Generated .next directories are excluded.

```sh
apiradar analyze --dir ./my-next-app --out source.json
```

This does not make server-only files visible to a URL crawl.

## Optional source-build configuration

Set `APIRADAR_TS_COMPILER` to the absolute path of a trusted TypeScript compiler outside the project being analyzed. `apiradar doctor` checks the configuration; `--ts-compiler` overrides the environment setting. APIRadar never auto-loads a project's dependencies or installs software.

## Coverage and diagnostics

Syntax errors report the file, line, column and numeric TypeScript diagnostic code without printing source snippets. Reports retain up to 100 issue locations. Local analysis also caps total source bytes at 128 MiB and marks skipped oversized or invalid files as incomplete coverage.
