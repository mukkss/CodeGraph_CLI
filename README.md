# CodeGraph CLI

CodeGraph is a code intelligence CLI written in Go. It parses a repository with
tree-sitter, stores a symbol and call graph in SQLite, and answers questions about
that graph: who calls a function, what a change would affect, how two symbols are
connected, which symbols are unused, and what minimal context an AI assistant needs
for a task. It can also run as an MCP (Model Context Protocol) server so AI IDEs can
query the graph directly.

## Features

- **Indexing with tree-sitter** for 12 languages: Go, Python, JavaScript, TypeScript, Java,
  Rust, C, C++, C#, Ruby, Kotlin and PHP. `build` re-parses only files whose SHA-256 hash changed.
  The default `config.yaml` leaves `languages` empty, so all supported languages are indexed.
  Set a list to restrict indexing to those languages.
- **Semantic search** over symbol embeddings with `search`. It needs Ollama; see
  [Semantic search](#semantic-search).
- **Callers and callees** with `trace`, including transitive blast radius with `--full`.
- **Impact analysis** of uncommitted or branch changes with `audit --diff <base-ref>`.
- **Shortest call path** between two symbols with `path`.
- **Dead-code report** with `deadcode`.
- **Audit**: circular dependencies and god files, functional modules, and a name-based
  scan for call paths from auth functions to sensitive symbols.
- **Task context** for AI prompts with `context "<task>"`.
- **Export** to interactive HTML, JSON, GraphML, SVG and Cypher.
- **MCP server** over stdio with eight query tools, and `install` to write a `.mcp.json`.
- **`serve --watch`** rebuilds the graph in the background when source files change.
- **Optional embeddings** from a local Ollama server, used by `build --embed` and `search`.

## Installation

### Requirements

- Go 1.25 or newer (`go.mod` declares `go 1.25.0`).
- A C toolchain. The release build uses `CGO_ENABLED=1`.
- Optional: [Ollama](https://ollama.com) with the `nomic-embed-text` model, needed only
  for `search` and `build --embed`.

### From source

The Go module is at the repository root, but the main package is in `codegraph/`.
Build from that directory:

```sh
git clone https://github.com/mukkss/CodeGraph_CLI.git
cd CodeGraph_CLI/codegraph
go build -o codegraph .
sudo mv codegraph /usr/local/bin/   # or any directory on your PATH
codegraph version
```

Running `go build -o codegraph .` from the repository root fails, because the root has
no main package.

### With go install

```sh
go install github.com/mukkss/CodeGraph_CLI/codegraph@latest
```

This builds the `codegraph` binary into `$GOBIN` (or `$GOPATH/bin`). `@latest` resolves to
the newest tagged release. Binaries built this way report the version as `dev`.

### Release binaries

Tags matching `v*` trigger `.github/workflows/release.yml`, which runs GoReleaser
(`.goreleaser.yaml`) and publishes to the GitHub Releases page of `mukkss/CodeGraph_CLI`.
The current configuration builds:

- `linux/amd64`, `darwin/arm64` (Apple Silicon) and `darwin/amd64` (Intel). Other platforms
  need a source build. The macOS binaries are not notarized, so macOS may block one
  downloaded through a browser.
- An archive per platform named `codegraph_<version>_<os>_<arch>.tar.gz` containing `README.md` and `LICENSE`.
- A `checksums.txt` file. `codegraph version --update` verifies the archive against it
  when present.

Download the archive, verify it against `checksums.txt`, extract it and put `codegraph`
on your PATH. An installed binary can also update itself with `codegraph version --update`.

## Quick start

Run these from the root of the repository you want to analyze:

```sh
codegraph init                        # create .codegraph/ and a .gitignore entry
codegraph build                       # index the repository
codegraph context "fix login bug"     # minimal context for a task
codegraph trace Login                 # direct callers of Login
codegraph trace Login --downstream    # what Login calls
codegraph audit --diff main           # impact of the changes since main
codegraph path Entry Leaf             # shortest call chain from Entry to Leaf
codegraph deadcode                    # unreferenced symbols
codegraph export --format html        # write codegraph.html
```

`search` is left out of the quick start because it needs embeddings first; see
[Semantic search](#semantic-search). Replace `Login`, `Entry`, `Leaf` and the context task
with names from your own code. The commands were checked against a small Go repository.

## Command reference

Global flags, available on every command:

| Flag | Default | Description |
| --- | --- | --- |
| `--log-level` | `info` | Log level: `debug`, `info`, `warn`, `error`. |
| `--log-json` | `false` | Write logs as JSON instead of console text. |
| `--log-file` | (none) | Also append logs to this file. |

Logs go to stderr by default.

Every command accepts `--help`. Cobra also provides `help` (for example `codegraph help trace`)
and `completion` (shell completion scripts for bash, zsh, fish and PowerShell).

### init

Creates `.codegraph/` with `config.yaml`, `state.yaml`, the SQLite database `graph.db`
and a log file, and adds `.codegraph/` to `.gitignore`. Existing files are skipped, so
it is safe to run again. A legacy `.codegraph.yaml` in the root is migrated to
`.codegraph/config.yaml`.

### build

Parses source files and updates the graph. Incremental by default. If no graph exists,
it runs a full build.

| Flag | Description |
| --- | --- |
| `--force` | Re-parse every file, not only changed files. |
| `--embed` | After indexing, generate embeddings through Ollama. |

```sh
codegraph build
codegraph build --force
codegraph build --embed
```

### clean

Deletes `.codegraph/` (config, database, state, logs), a legacy `.codegraph.yaml`, and the
`.mcp.json` written by `install`, if present. Each target is removed only if it exists. Indexed data is lost; run `init` again to start over.

| Flag | Description |
| --- | --- |
| `-f, --force` | Skip the confirmation prompt. |

### search

Semantic search over symbol embeddings. Requires embeddings (see [Semantic search](#semantic-search)).

| Flag | Default | Description |
| --- | --- | --- |
| `-n, --limit` | `5` | Number of results. |

```sh
codegraph search "token refresh logic"
codegraph search "database connection pooling" --limit 10
```

### context

Returns the files and symbols relevant to a task, with source excerpts (boilerplate
stripped) and the call edges between them. Intended for pasting into an AI prompt.
The same summary is served by the MCP `get_context` tool.

```sh
codegraph context "fix login bug"
codegraph context "refactor database layer"
```

### trace

Analyzes one symbol. The symbol must exist in the graph.

| Flag | Default | Description |
| --- | --- | --- |
| `--depth` | `1` | Maximum caller depth for the default caller trace. |
| `--downstream` | `false` | Show what the symbol calls instead of who calls it. |
| `--full` | `false` | Transitive impact analysis (upstream only). Cannot be combined with `--downstream`. |
| `--json` | `false` | Output as JSON. |

```sh
codegraph trace Login                 # direct callers
codegraph trace Login --depth 3       # callers up to three levels
codegraph trace Login --downstream    # what Login calls
codegraph trace Login --full          # full blast radius
```

Default output groups callers by depth:

```text
Callers of checkToken (2)
────────────────────────────────────────

Depth 1:
  - validate

Depth 2:
  - Login
```

### audit

With no flags, runs the architectural drift check, the module analysis and the security
scan.

| Flag | Description |
| --- | --- |
| `--arch` | Run only the architectural drift analysis. |
| `--modules` | Run only the functional module (community) analysis. |
| `--security` | Run only the security scan. |
| `--diff <base-ref>` | Diff-aware impact report for files changed since `<base-ref>`. |
| `--include-worktree` | With `--diff`, also include uncommitted and untracked changes. |
| `--json` | With `--diff`, print the report as JSON. |

```sh
codegraph audit
codegraph audit --arch
codegraph audit --diff main
codegraph audit --diff HEAD~1 --include-worktree --json
```

`--json` and `--include-worktree` are rejected unless `--diff` is set. When `--diff` is
set, the section flags are not used.

The `--diff` report lists changed files, changed symbols, direct callers, transitive
dependents, affected files and a summary. It runs `git` in the current directory, so
the base ref must exist in that repository.

The architectural check reports:

- **Circular dependencies** between files.
- **God files**: files with 20 or more symbols, or a coupling score (incoming plus
  outgoing calls) of 30 or more.
- Drift against the previous stored snapshot. The first run saves a snapshot.

The security check is name-based. It finds call paths that start at a function whose
name matches `security.auth_patterns` and reach a symbol whose name matches
`security.sensitive_patterns` without passing through a function that matches the auth
patterns. It is a heuristic, not a data-flow analysis.

### export

Exports the graph with community detection applied.

| Flag | Default | Description |
| --- | --- | --- |
| `-f, --format` | `html` | `html`, `json`, `graphml`, `svg` or `cypher`. |
| `-o, --output` | `codegraph.<format>` | Output file path. |
| `--max-nodes` | `5000` | HTML only: fail if the graph has more nodes than this. |
| `--force` | `false` | JSON only: overwrite an existing file even if the new graph is smaller. |

```sh
codegraph export
codegraph export --format html --output graph.html
codegraph export --format json
codegraph export --format graphml --output myproject.graphml
```

See [Output formats](#output-formats) for what each format produces.

### path

Finds the shortest chain of call edges from one symbol to another. Exits non-zero when
no path exists.

| Flag | Description |
| --- | --- |
| `--undirected` | Follow call edges in either direction. |
| `--json` | Output as JSON. |

```sh
codegraph path Entry Leaf
codegraph path Leaf Entry --undirected
codegraph path Entry Leaf --json
```

By default only outgoing call edges are followed, so `path A B` finds a chain in which
A calls, directly or indirectly, B.

### deadcode

Lists functions, methods, classes, structs and interfaces that nothing in the indexed
graph calls or references, grouped by file.

Excluded by default: entry points (`main`, `init`, `Test*`, `Benchmark*`, `Example*`,
`test_*`), symbols in test files, and exported symbols.

| Flag | Description |
| --- | --- |
| `--include-exported` | Also report exported (public) symbols. |
| `--json` | Print the report as JSON. |

```sh
codegraph deadcode
codegraph deadcode --include-exported
codegraph deadcode --json
```

This is a static, best-effort report. It cannot see dynamic dispatch, reflection,
string-based lookup (plugins, dependency injection, route tables) or callers outside
the indexed tree. Review each finding before deleting code.

### serve

Starts the MCP server on stdin and stdout. See [MCP server](#mcp-server).

| Flag | Description |
| --- | --- |
| `--watch` | Watch the repository and run `codegraph build` in the background when a supported source file changes. |

### install

Writes `.mcp.json` in the current directory, pointing an MCP client at `codegraph serve`.
It prefers the running binary, then `./codegraph`, then a binary found on PATH. It then
prints a reminder to restart your IDE. Clients named in the output: Cursor, Claude Code,
Antigravity, Windsurf, Zed and Continue.

```sh
codegraph install
```

### version

| Flag | Description |
| --- | --- |
| `--update` | Check the latest GitHub release and replace the running binary if it is newer. Verifies the checksum when a checksum asset is published. |

```sh
codegraph version
codegraph version --update
```

Builds made without the release linker flags report `dev`.

## MCP server

### Setup

Automatic:

```sh
cd /path/to/your/repo
codegraph build
codegraph install          # writes .mcp.json in the current directory
```

Manual: add a server entry to your MCP client configuration that runs `codegraph serve`
from the root of the indexed repository. The server opens `.codegraph/graph.db` relative
to its working directory.

```json
{
  "mcpServers": {
    "codegraph": {
      "command": "/absolute/path/to/codegraph",
      "args": ["serve"],
      "env": {}
    }
  }
}
```

Add `"--watch"` to `args` to rebuild the graph automatically while the server runs.

### serve --watch

`serve --watch` starts a file watcher next to the MCP server. It watches the working
directory, which is also the directory `build` scans, and runs `codegraph build` as a
subprocess when a file changes:

- Changes to files with a supported-language extension trigger a rebuild, as do removals or
  renames of paths without an extension (possible directories) and any new directory.
- Directories named in `ignore` (for example `.git`, `.codegraph`, `node_modules`) are
  skipped at any depth, and events inside them are ignored.
- A rebuild starts 300ms after the last relevant event, so a burst of saves produces one
  rebuild.
- At most one rebuild runs at a time. Changes made during a rebuild cause one follow-up
  rebuild.
- Deleted files and newly created directories are picked up.
- When the MCP server exits, the watcher stops. A rebuild that is already running is
  allowed to finish first.

The watcher writes its progress to the log, not to the MCP stdout stream.

The server reports protocol version `2024-11-05` and advertises the `tools` capability.

### Tools

| Tool | Required arguments | Optional arguments | Description |
| --- | --- | --- | --- |
| `query_symbols` | none | `filter`: substring of the symbol name (case-insensitive) | List indexed symbols with kind, name and location. |
| `get_callers` | `symbol` | | List symbols that call the given symbol. |
| `get_callees` | `symbol` | | List symbols that the given symbol calls. |
| `get_impact_radius` | `symbol` | | Direct and transitive callers of a symbol. Use before a refactor. |
| `list_files` | none | | List indexed files with their detected language. |
| `get_context` | `task` | | Task-scoped summary, the same output as `codegraph context`. |
| `find_path` | `from`, `to` | `undirected` (boolean, default `false`) | Shortest call chain between two symbols. Returns an error when no path exists. |
| `detect_drift` | none | | Architectural drift analysis: cycles, god files and coupling against the previous snapshot. |

Tool results are plain text. For an unknown symbol, `get_callers` and `get_callees`
return a "No callers found" or "No callees found" message rather than an error.

## Configuration

Configuration is read from `.codegraph/config.yaml`, which `init` creates. If that file
does not exist, a legacy `.codegraph.yaml` in the repository root is read instead.

Default file:

```yaml
db_path: .codegraph/graph.db

ignore:
  - .git
  - .codegraph
  - node_modules
  - dist
  - build

# Languages to index. Empty ([]) means all supported languages.
languages: []

security:
  sensitive_patterns:
    - db
    - password
    - secret
    - token
    - sensitive
    - private_key
  auth_patterns:
    - auth
    - login
    - session
    - validate
    - permission

embeddings:
  provider: ollama
  model: nomic-embed-text
  base_url: http://localhost:11434
  batch_size: 20
```

| Key | Default | Used by | Description |
| --- | --- | --- | --- |
| `db_path` | `.codegraph/graph.db` | all graph commands | Path to the SQLite database. |
| `ignore` | see above | scanner, `serve --watch` | Directory names to skip. Matched by name at any depth. |
| `languages` | see above | scanner | If non-empty, only files of these languages are indexed. Entries are trimmed and case-insensitive (`"Go"`, `"go"`, `" JS "` all work). Common aliases are accepted: `js`, `ts`, `py`, `rb`, `cs`, `c++`/`cc`, `kt`, `rs`, `golang`. Unknown entries are skipped with a warning that lists the valid names. Empty means all supported languages. The default config from `init` is empty, so all supported languages are indexed. |
| `security.sensitive_patterns` | see above | `audit`, `audit --security` | Name fragments that mark a sensitive symbol. Case-insensitive. |
| `security.auth_patterns` | see above | `audit`, `audit --security` | Name fragments that mark an auth function. Case-insensitive. |
| `embeddings.provider` | `ollama` | `build --embed`, `search` | Only `ollama` is supported. |
| `embeddings.model` | `nomic-embed-text` | `build --embed`, `search` | Embedding model name. |
| `embeddings.base_url` | `http://localhost:11434` | `build --embed`, `search` | Ollama server URL. |
| `embeddings.batch_size` | `20` | `build --embed` | Symbols per embedding request. Values of 0 or less use 20. |

Missing embedding keys fall back to the same defaults in code. The config is loaded
on every command, so edits apply on the next run.

## Semantic search

`search` and `build --embed` use Ollama:

```sh
ollama pull nomic-embed-text
ollama serve                    # if it is not already running
codegraph build --embed         # embed the indexed symbols
codegraph search "user authentication flow"
```

Each embedding stores a hash of the text it was built from. A later `build --embed`
re-embeds only symbols whose text changed, and deletes embeddings for symbols that no
longer exist. `search` runs a preflight check against Ollama before doing any work, and
fails with an error if the server or model is unavailable.

## Supported languages

The default config indexes all of the languages below. The scanner maps these extensions
to languages. Files with other extensions are not indexed.

| Language | Extensions | Adapter file (`internal/adapters/`) |
| --- | --- | --- |
| Go | `.go` | `go_adapter.go` |
| Python | `.py` | `python_adapter.go` |
| JavaScript | `.js`, `.jsx`, `.mjs` | `typescript_adapter.go` (shared with TypeScript) |
| TypeScript | `.ts`, `.tsx` | `typescript_adapter.go` |
| Java | `.java` | `java_adapter.go` |
| Rust | `.rs` | `rust_adapter.go` |
| C | `.c`, `.h` | `c_adapter.go` |
| C++ | `.cpp`, `.cc`, `.cxx`, `.hpp` | `cpp_adapter.go` |
| C# | `.cs` | `csharp_adapter.go` |
| Ruby | `.rb` | `ruby_adapter.go` |
| Kotlin | `.kt` | `kotlin_adapter.go` |
| PHP | `.php` | `php_adapter.go` |

PHP extracts functions, classes, interfaces, traits and enums (reported as classes), and methods
with their enclosing class, trait or enum as `ParentName`. Qualified calls (`\App\helper()`,
`Foo\bar()`) are recorded under their final name, `helper` and `bar`. Calls are recorded for plain function calls,
`$obj->method()`, `$obj?->method()` and `Class::method()`. Dynamic calls (`$fn()`,
`call_user_func`, `$obj->$name()`) are not followed. `use` imports are not indexed.

## Output formats

Commands that print data:

| Command | Text output | `--json` |
| --- | --- | --- |
| `trace` | Callers or callees grouped by depth | yes |
| `path` | Numbered hops with `file:line` | yes: `from`, `to`, `undirected`, `hops`, `path` (each hop has `symbol`, `file`, `line`) |
| `deadcode` | Grouped by file | yes |
| `audit --diff` | Sectioned report | yes: `base`, `changed_files`, `indexed_files`, changed symbols, callers, dependents and summary |
| `audit` | Sectioned report | no |
| `context` | Summary with source excerpts | no |
| `search` | Ranked list with scores | no |

`export` writes files:

| Format | Default file | Contents |
| --- | --- | --- |
| `html` | `codegraph.html` | Interactive vis.js graph with community colors and a legend. |
| `json` | `codegraph.json` | Node-link JSON with nodes, edges and communities. |
| `graphml` | `codegraph.graphml` | GraphML, readable by Gephi. |
| `svg` | `codegraph.svg` | Static SVG with a force-directed layout. |
| `cypher` | `codegraph.cypher` | Neo4j `MERGE` statements for nodes and edges. |

## Architecture

The pipeline runs in this order: scan, diff against the database, parse, store, query.

1. **Scan** (`internal/scanner`). Walks the repository from the current directory,
   skips `ignore` entries, keeps files with a supported extension and computes SHA-256
   hashes.
2. **Diff** (`cmd/build.go`). Compares hashes with the `files` table. Unchanged files
   are skipped and deleted files are removed. `--force` skips the comparison.
3. **Parse** (`internal/parser`, `internal/adapters`). The tree-sitter engine dispatches
   each file to its language adapter, which extracts symbols and call sites.
4. **Store** (`internal/store`). Writes symbols, files and edges in batched SQLite
   transactions and resolves cross-file call edges. A `symbols_fts` FTS5 table indexes
   `name` and `qualified_name` with the Porter tokenizer.
5. **Query and render.** Commands and MCP tools read through `internal/store` and the
   analysis packages.

The database has these tables: `files`, `symbols`, `edges`, `snapshots` (drift history)
and `embeddings`, plus the `symbols_fts` index.

### Packages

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
| `internal/updater` | Release lookup, download, checksum verification and binary replacement. |
| `internal/logger` | zerolog setup: console or JSON output, optional file output. |

## Development

### Build

```sh
cd codegraph
go build -o codegraph .
```

### Test

Run from the repository root:

```sh
go test ./codegraph/tests/...
go test ./codegraph/evaluate/...
```

- `codegraph/tests/unit` contains the unit tests and the command tests (`cli_*_test.go`).
  Fixtures come from `codegraph/tests/testdata` (one sample file per supported language)
  and helpers from `codegraph/tests/testutil`.
- `codegraph/evaluate` contains benchmark and quality tests. Several skip in `-short`
  mode, so `go test -short ./codegraph/evaluate/...` is the quick option. Recorded
  results are in `codegraph/evaluate/results/`.

### Vet

```sh
go vet ./...
```

### Go version

`go.mod` requires Go 1.25 (`go 1.25.0`). The release workflow uses Go `1.25`.

## Project layout

```text
.
├── .github/workflows/release.yml   Release workflow, runs on tags v*
├── .goreleaser.yaml                Release build, archive and checksum config
├── go.mod, go.sum                  Go module at the repository root
├── LICENSE                         MIT license
├── README.md
└── codegraph/
    ├── main.go                     CLI entry point
    ├── cmd/                        Cobra commands
    ├── internal/                   Implementation packages (see Architecture)
    ├── evaluate/                   Evaluation tests, configs and recorded results
    └── tests/
        ├── unit/                   Unit and command tests
        ├── testutil/               Shared test helpers
        └── testdata/               Sample source files, one per language
```

## Known limitations

- **`search` and `build --embed` require Ollama.** `ollama` is the only embedding
  provider.
- **Release binaries cover Linux amd64 and macOS only.** Other platforms need a source build.
- **Call resolution is static.** Dynamic dispatch, reflection and string-based lookup
  are not followed, which affects `trace`, `path`, `deadcode` and impact results.
- **`deadcode` and the security scan are heuristics.** Review their findings before
  acting on them.
- **`audit` without `--diff` has no `--json` output.** Use `trace`, `path`, `deadcode`, `export` or `audit --diff` for JSON.

## Contributing

Changes go through pull requests against `main`:

1. Branch from the latest `main`.
2. Make the change. Behavior changes need tests in `codegraph/tests/unit`.
3. Run `go vet ./...` and `go test ./codegraph/tests/...` from the repository root.
4. Open a pull request with `main` as the base branch and describe the change and how
   you tested it.

## License

MIT License. See [LICENSE](LICENSE) for the full text. Copyright (c) 2025 Mukesh.
