---
title: Installation
description: Install CodeGraph with go install, from source, or from a release archive.
order: 2
---

## Requirements

- Go 1.25 or newer (`go.mod` declares `go 1.25.0`), for `go install` and source builds.
- A C toolchain. The release build uses `CGO_ENABLED=1`, and source builds need one too.
- Optional: [Ollama](https://ollama.com) with the `nomic-embed-text` model. It is needed
  only for `build --embed` and `search`.

The Go module is at the repository root, but the main package is in `codegraph/`. Build
from that directory, not from the root.

## With go install

```sh
go install github.com/mukkss/CodeGraph_CLI/codegraph@latest
```

This builds the `codegraph` binary into `$GOBIN` (or `$GOPATH/bin`). `@latest` resolves to
the newest tagged release. Binaries built this way report the version as `dev`.

## From source

```sh
git clone https://github.com/mukkss/CodeGraph_CLI.git
cd CodeGraph_CLI/codegraph
go build -o codegraph .
sudo mv codegraph /usr/local/bin/   # or any directory on your PATH
codegraph version
```

Running `go build -o codegraph .` from the repository root fails, because the root has no
main package.

## Release binaries

Tags matching `v*` trigger the release workflow, which runs GoReleaser and publishes to the
GitHub Releases page of `mukkss/CodeGraph_CLI`. The current configuration builds:

- `linux/amd64`, `darwin/arm64` (Apple Silicon) and `darwin/amd64` (Intel). Other platforms
  need a source build. The macOS binaries are not notarized, so macOS may block one
  downloaded through a browser.
- An archive per platform named `codegraph_<version>_<os>_<arch>.tar.gz` that contains `README.md` and
  `LICENSE`.
- A `checksums.txt` file. `codegraph version --update` verifies the archive against it when
  the file is present.

Download the archive, verify it against `checksums.txt`, extract it and move the
`codegraph` binary onto your PATH. An installed binary can update itself with
`codegraph version --update`.

## Check the install

```sh
codegraph version
```

Builds made without the release linker flags report `dev`.
