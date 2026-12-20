---
title: Introduction
description: What CodeGraph is, what it answers, and where to go next.
order: 1
---

CodeGraph is a code intelligence CLI written in Go. It parses a repository with
tree-sitter, stores a symbol and call graph in SQLite, and answers questions about that
graph: who calls a function, what a change would affect, how two symbols are connected,
which symbols are unused, and what minimal context an AI assistant needs for a task.

It can also run as an MCP (Model Context Protocol) server, so AI IDEs can query the graph
directly.

## What it covers

- **Indexing** for 12 languages: Go, Python, JavaScript, TypeScript, Java, Rust, C, C++,
  C#, Ruby, Kotlin and PHP. Incremental builds re-parse only files whose SHA-256 hash changed.
- **13 documented commands**, from `init` and `build` to `trace`, `audit --diff`, `path`,
  `deadcode`, `context`, `export`, `serve` and `version`.
- **8 MCP tools** for AI IDEs, served over stdio by `codegraph serve`.
- **5 export formats**: interactive HTML, JSON, GraphML, SVG and Cypher.
- **Optional semantic search** over symbol embeddings, using a local Ollama server.

## How to read these docs

- [Installation](/docs/installation/) covers the three ways to get the binary.
- [Quick start](/docs/quick-start/) runs the main commands on a repository.
- [Commands](/docs/commands/) lists every command and flag.
- [MCP server](/docs/mcp/) explains how to connect an AI IDE.
- [Configuration](/docs/configuration/), [Languages](/docs/languages/),
  [Architecture](/docs/architecture/) and [Limitations](/docs/limitations/) cover the rest.

The project is MIT licensed. The source is at
[github.com/mukkss/CodeGraph_CLI](https://github.com/mukkss/CodeGraph_CLI).
