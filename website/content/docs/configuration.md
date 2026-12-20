---
title: Configuration
description: The config.yaml keys, their defaults, and which commands read them.
order: 6
---

Configuration is read from `.codegraph/config.yaml`, which `init` creates. If that file does
not exist, a legacy `.codegraph.yaml` in the repository root is read instead. The config is
loaded on every command, so edits apply on the next run.

## Default file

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

## Keys

| Key | Default | Used by | Description |
| --- | --- | --- | --- |
| `db_path` | `.codegraph/graph.db` | all graph commands | Path to the SQLite database. |
| `ignore` | see above | scanner, `serve --watch` | Directory names to skip, matched by name at any depth. Entries are matched exactly, so they are case-sensitive and not trimmed. |
| `languages` | `[]` | scanner | If non-empty, only files of these languages are indexed. Entries are trimmed and case-insensitive. Common aliases work: `js`, `ts`, `py`, `rb`, `cs`, `c++`, `cc`, `kt`, `rs` and `golang`. An unknown name matches nothing and prints a warning. |
| `security.sensitive_patterns` | see above | `audit`, `audit --security` | Name fragments that mark a sensitive symbol. Case-insensitive. |
| `security.auth_patterns` | see above | `audit`, `audit --security` | Name fragments that mark an auth function. Case-insensitive. |
| `embeddings.provider` | `ollama` | `build --embed`, `search` | Only `ollama` is supported. |
| `embeddings.model` | `nomic-embed-text` | `build --embed`, `search` | Embedding model name. |
| `embeddings.base_url` | `http://localhost:11434` | `build --embed`, `search` | Ollama server URL. |
| `embeddings.batch_size` | `20` | `build --embed` | Symbols per embedding request. Values of 0 or less use 20. |

Missing embedding keys fall back to the same defaults in code.

## Semantic search and Ollama

`search` and `build --embed` need a local [Ollama](https://ollama.com) server. Nothing else in
CodeGraph does:

```sh
ollama pull nomic-embed-text
ollama serve                    # if it is not already running
codegraph build --embed         # embed the indexed symbols
codegraph search "user authentication flow"
```

Each embedding stores a hash of the text it was built from. A later `build --embed` re-embeds
only symbols whose text changed, and deletes embeddings for symbols that no longer exist.
`search` checks Ollama before doing any work and fails with an error if the server or model
is unavailable. If a request times out, the error suggests lowering `batch_size`.
