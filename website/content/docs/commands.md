---
title: Commands
description: Every CodeGraph command and its flags, as printed by --help.
order: 4
---

Every command accepts `--help`. Cobra also provides `help` (for example `codegraph help trace`)
and `completion` (shell completion scripts for bash, zsh, fish and PowerShell).

## Global flags

| Flag | Default | Description |
| --- | --- | --- |
| `--log-level` | `info` | Log level: `debug`, `info`, `warn`, `error`. |
| `--log-json` | `false` | Write logs as JSON instead of console text. |
| `--log-file` | (none) | Also append logs to this file. |

Logs go to stderr by default.

## init

Creates `.codegraph/` with `config.yaml`, `state.yaml`, the SQLite database `graph.db` and a
log file, and adds `.codegraph/` to `.gitignore`. Existing files are skipped, so it is safe
to run again. A legacy `.codegraph.yaml` in the root is migrated to `.codegraph/config.yaml`.

No flags.

## build

Parses source files and builds the repository graph. Incremental by default: only files whose
SHA-256 hash changed are re-parsed.

| Flag | Description |
| --- | --- |
| `--force` | Force a full rebuild of the entire graph. |
| `--embed` | Generate semantic embeddings after indexing. Requires Ollama. |

```sh
codegraph build
codegraph build --force
codegraph build --embed
```

## clean

Deletes these targets, each only if it exists: `.codegraph/` (config, database, state and
logs), a legacy `.codegraph.yaml`, and the `.mcp.json` written by `install`. Indexed data is
lost; run `init` again to start over.

| Flag | Description |
| --- | --- |
| `-f, --force` | Skip the confirmation prompt. |

## search

Semantic search over symbol embeddings. Unlike `trace` and `audit`, it takes a natural
language query. It needs embeddings first, so run `codegraph build --embed` before using it.

| Flag | Default | Description |
| --- | --- | --- |
| `-n, --limit` | `5` | Number of results to return. |

```sh
codegraph search "token refresh logic"
codegraph search "database connection pooling" --limit 10
```

See [Configuration](/docs/configuration/) for the Ollama settings.

## context

Returns the files and symbols relevant to a task, with source excerpts (boilerplate stripped)
and the call edges between them. The output is meant for pasting into an AI prompt. The MCP
`get_context` tool serves the same summary.

No flags.

```sh
codegraph context "fix login bug"
codegraph context "refactor database layer"
```

## trace

Analyzes one symbol. The symbol must exist in the graph.

| Flag | Default | Description |
| --- | --- | --- |
| `--depth` | `1` | Maximum call depth to traverse for the default caller trace. |
| `--downstream` | `false` | Trace what the symbol calls (downstream) instead of who calls it (upstream). |
| `--full` | `false` | Perform full impact analysis (upstream only). Cannot be combined with `--downstream`. |
| `--json` | `false` | Output as JSON. |

```sh
codegraph trace Login                 # direct callers
codegraph trace Login --depth 3       # callers up to three levels
codegraph trace Login --downstream    # what Login calls
codegraph trace Login --full          # full blast radius
```

## audit

With no flags, runs the architectural drift check, the module analysis and the security scan.

| Flag | Description |
| --- | --- |
| `--arch` | Run only the architectural drift analysis. |
| `--modules` | Run only the functional module (community) analysis. |
| `--security` | Run only the structural security scan. |
| `--diff <base-ref>` | Diff-aware impact report for files changed since `<base-ref>`. |
| `--include-worktree` | With `--diff`, also include uncommitted and untracked changes. |
| `--json` | With `--diff`, print the report as JSON. |

```sh
codegraph audit
codegraph audit --arch
codegraph audit --diff main
codegraph audit --diff HEAD~1 --include-worktree --json
```

`--json` and `--include-worktree` are rejected unless `--diff` is set. When `--diff` is set,
the section flags are not used.

The `--diff` report lists changed files, changed symbols, direct callers, transitive
dependents, affected files and a summary. It runs `git` in the current directory, so the base
ref must exist in that repository.

The architectural check reports:

- **Circular dependencies** between files.
- **God files**: files with 20 or more symbols, or a coupling score (incoming plus outgoing
  calls) of 30 or more.
- Drift against the previous stored snapshot. The first run saves a snapshot.

The security check is name-based. It looks for call paths that start at a function whose name
matches `security.auth_patterns` and reach a symbol whose name matches
`security.sensitive_patterns`, without passing through an auth function. It is a heuristic,
not a data-flow analysis. See [Configuration](/docs/configuration/).

## export

Exports the graph with community detection applied.

| Flag | Default | Description |
| --- | --- | --- |
| `-f, --format` | `html` | Output format: `html`, `json`, `graphml`, `svg`, `cypher`. |
| `-o, --output` | `codegraph.<format>` | Output file path. |
| `--max-nodes` | `5000` | HTML only: maximum number of nodes for the HTML visualization. |
| `--force` | `false` | JSON only: overwrite an existing file even if the new graph is smaller. |

```sh
codegraph export
codegraph export --format html --output graph.html
codegraph export --format json
codegraph export --format graphml --output myproject.graphml
```

| Format | Default file | Contents |
| --- | --- | --- |
| `html` | `codegraph.html` | Interactive vis.js graph with community colors and a legend. |
| `json` | `codegraph.json` | Node-link JSON with nodes, edges and communities. |
| `graphml` | `codegraph.graphml` | GraphML, readable by Gephi. |
| `svg` | `codegraph.svg` | Static SVG with a force-directed layout. |
| `cypher` | `codegraph.cypher` | Neo4j `MERGE` statements for nodes and edges. |

## path

Finds the shortest chain of call edges from one symbol to another. By default only outgoing
call edges are followed, so `path A B` finds a chain in which A calls, directly or
indirectly, B. Exits non-zero when no path exists.

| Flag | Description |
| --- | --- |
| `--undirected` | Follow call edges in either direction. |
| `--json` | Output as JSON. |

```sh
codegraph path Entry Leaf
codegraph path Leaf Entry --undirected
codegraph path Entry Leaf --json
```

## deadcode

Lists functions, methods, classes, structs and interfaces that nothing in the indexed graph
calls or refers to, grouped by file. Run `build` first so the graph is current.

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

This is a static, best-effort report. It cannot see dynamic dispatch, reflection, string-based
lookup (plugins, dependency injection, route tables) or callers outside the indexed tree.
Review each finding before deleting code.

## serve

Starts the MCP server on stdin and stdout. The server stops when stdin closes. See
[MCP server](/docs/mcp/).

| Flag | Description |
| --- | --- |
| `--watch` | Auto-update the graph on file changes in the background. |

## install

Writes `.mcp.json` in the current directory, pointing an MCP client at `codegraph serve`. It
prefers the running binary, then `./codegraph`, then a binary found on PATH. It then prints a
reminder to restart your IDE. Clients named in the output include Cursor, Claude Code,
Antigravity, Windsurf, Zed and Continue.

No flags.

```sh
codegraph install
```

## version

Shows the build version and can update the CLI.

| Flag | Description |
| --- | --- |
| `--update` | Check for and install the latest release. Verifies the checksum when a checksum asset is published. |

```sh
codegraph version
codegraph version --update
```
