---
title: Limitations
description: What CodeGraph does not do, and where its results are heuristics.
order: 9
---

- **`search` and `build --embed` require Ollama.** `ollama` is the only embedding provider.
  Everything else works without it.
- **Release binaries cover Linux amd64 and macOS only.** Other platforms need a source build. See
  [Installation](/docs/installation/).
- **Call resolution is static.** Dynamic dispatch, reflection and string-based lookup are not
  followed. This affects `trace`, `path`, `deadcode` and impact results.
- **`deadcode` is a heuristic.** It cannot see dynamic dispatch, reflection, string-based
  lookup or callers outside the indexed tree. Review each finding before deleting code.
- **The security scan is a heuristic.** `audit` matches function names against
  `security.auth_patterns` and `security.sensitive_patterns`. It is not a data-flow analysis.
  See [Configuration](/docs/configuration/).
- **`audit` without `--diff` has no `--json` output.** Use `trace`, `path`, `deadcode`,
  `export` or `audit --diff` for JSON.
- **PHP calls are partial.** Dynamic calls are not followed and `use` imports are not indexed.
  See [Languages](/docs/languages/).
