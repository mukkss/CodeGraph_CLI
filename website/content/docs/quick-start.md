---
title: Quick start
description: Index a repository and run the core commands in a few minutes.
order: 3
---

Run these from the root of the repository you want to analyze. The binary must be on your
PATH; see [Installation](/docs/installation/).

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

Replace `Login`, `Entry`, `Leaf` and the context task with names from your own code. The
commands were checked against a small Go repository.

## What each step does

1. **`init`** creates `.codegraph/` with `config.yaml`, `state.yaml`, the SQLite database
   `graph.db` and a log file. It adds `.codegraph/` to `.gitignore`. It is safe to run again.
2. **`build`** parses the source files and updates the graph. It is incremental by default,
   and runs a full build when no graph exists yet.
3. **`context`**, **`trace`**, **`audit --diff`**, **`path`** and **`deadcode`** read the
   graph. Run `build` again after large changes so the graph is current.
4. **`export --format html`** writes `codegraph.html`, an interactive graph you can open in a
   browser.

`search` is not in this list because it needs embeddings first. See
[Commands](/docs/commands/#search) and the Ollama notes in [Configuration](/docs/configuration/).

## Next

- [Commands](/docs/commands/) for every flag.
- [MCP server](/docs/mcp/) to let an AI IDE call the same queries.
