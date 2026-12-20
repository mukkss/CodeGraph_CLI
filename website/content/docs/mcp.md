---
title: MCP server
description: Connect an AI IDE to the code graph through the eight CodeGraph MCP tools.
order: 5
---

`codegraph serve` runs CodeGraph as an MCP (Model Context Protocol) server over stdio. An AI
IDE can then call the same queries as the command line, against the graph in the current
repository.

## Setup

Automatic:

```sh
cd /path/to/your/repo
codegraph build
codegraph install          # writes .mcp.json in the current directory
```

`install` names Cursor, Claude Code, Antigravity, Windsurf, Zed and Continue in its output.
Restart your IDE after it writes the file.

Manual: add a server entry to your MCP client configuration that runs `codegraph serve` from
the root of the indexed repository. The server opens `.codegraph/graph.db` relative to its
working directory.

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

## serve --watch

`serve --watch` starts a file watcher next to the MCP server. It watches the working
directory, which is also the directory `build` scans, and runs `codegraph build` as a
subprocess when a file changes:

- Changes to files with a supported-language extension trigger a rebuild. So do removals or
  renames of paths without an extension (possible directories), and any new directory.
- Directories named in `ignore` (for example `.git`, `.codegraph`, `node_modules`) are skipped
  at any depth, and events inside them are ignored. See [Configuration](/docs/configuration/).
- A rebuild starts 300 ms after the last relevant event, so a burst of saves produces one
  rebuild.
- At most one rebuild runs at a time. Changes made during a rebuild cause one follow-up
  rebuild.
- Deleted files and newly created directories are picked up.
- When the MCP server exits, the watcher stops. A rebuild that is already running is allowed
  to finish first.

The watcher writes its progress to the log, not to the MCP stdout stream.

The server reports protocol version `2024-11-05` and advertises the `tools` capability.

## Tools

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

Tool results are plain text. For an unknown symbol, `get_callers` and `get_callees` return a
"No callers found" or "No callees found" message rather than an error.
