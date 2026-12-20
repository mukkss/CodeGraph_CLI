---
title: Architecture
description: How a build moves from source files to the SQLite graph, and which package does each step.
order: 8
---

The pipeline runs in this order: scan, diff against the database, parse, store, query.

1. **Scan** (`internal/scanner`). Walks the repository from the current directory, skips
   `ignore` entries, keeps files with a supported extension and computes SHA-256 hashes.
2. **Diff** (`cmd/build.go`). Compares hashes with the `files` table. Unchanged files are
   skipped and deleted files are removed. `build --force` skips the comparison.
3. **Parse** (`internal/parser`, `internal/adapters`). The tree-sitter engine dispatches each
   file to its language adapter, which extracts symbols and call sites.
4. **Store** (`internal/store`). Writes symbols, files and edges in batched SQLite
   transactions and resolves cross-file call edges. A `symbols_fts` FTS5 table indexes `name`
   and `qualified_name` with the Porter tokenizer.
5. **Query and render.** Commands and MCP tools read through `internal/store` and the analysis
   packages.

The database has these tables: `files`, `symbols`, `edges`, `snapshots` (drift history) and
`embeddings`, plus the `symbols_fts` index.

## Packages

| Package | Role |
| --- | --- |
| `codegraph/main.go` | Entry point. Calls `cmd.Execute()`. |
| `codegraph/cmd` | Cobra commands, one file per command. |
| `internal/config` | Loads `config.yaml` with viper, defines defaults and paths. |
| `internal/scanner` | Repository walk, ignore handling, language detection, hashing. |
| `internal/parser` | Tree-sitter engine that dispatches files to adapters. |
| `internal/adapters` | One adapter per language, the language registry and shared normalization. |
| `internal/models` | Shared record types, such as file records. |
| `internal/store` | SQLite access: schema, batch writes, symbol and edge queries, FTS5 search, path graph, snapshots and embeddings. |
| `internal/community` | Louvain modularity clustering of the call graph, scoring, naming and reports. |
| `internal/context` | Tokenizes a task, scores symbols and files, builds the context summary. |
| `internal/drift` | Cycle and god-file detection, snapshot comparison. |
| `internal/security` | Auth-to-sensitive path scan for `audit --security`. |
| `internal/deadcode` | Unreferenced-symbol report. |
| `internal/diffimpact` | Git diff parsing and impact computation for `audit --diff`. |
| `internal/pathfind` | Shortest path over call edges. |
| `internal/embeddings` | Embedder interface, Ollama provider, batching, text building, similarity search. |
| `internal/export` | HTML, JSON, GraphML, SVG and Cypher writers and the visualization transform. |
| `internal/mcp` | MCP stdio server, tool definitions and dispatch, `.mcp.json` generation. |
| `internal/watch` | Debounced, serialized rebuild loop driven by filesystem events, used by `serve --watch`. |
| `internal/updater` | Release lookup, download, checksum verification and binary replacement. |
| `internal/logger` | zerolog setup: console or JSON output, optional file output. |
