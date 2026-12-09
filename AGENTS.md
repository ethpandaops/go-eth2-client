# go-eth2-client

ethPandaOps fork of `attestantio/go-eth2-client` that preserves upstream API compatibility while adding early support for in-development Ethereum consensus forks.

## Repository Layout

- `spec/`: Consensus spec containers, SSZ bindings, and versioned wrappers (`phase0` through active in-development forks)
- `api/`: Request/response option structs and versioned API payloads (`v1/`)
- `http/`: Beacon node HTTP client implementations
- `multi/`: Multi-node fan-out client wrapper
- `auto/`, `codecs/`, `metrics/`, `mock/`, `testclients/`, `util/`: Client helpers, codecs, and test harnesses

## Build, Codegen & CI Checks

Run these checks locally to match `.github/workflows/`:

```bash
go test -race ./...
revive ./...
```

- **Custom linter (`golangci-lint`)**: CI builds a custom binary from `.custom-gcl.yml` (enabling the `attgo` plugin) and checks only new issues against `origin/master`. Run `golangci-lint custom && ./custom-gcl run --new-from-merge-base=origin/master`.
- **Dynamic SSZ codegen**: Codegen configs (`generate.go` and `generate.yaml`) live per package rather than at the repo root. Run `go generate ./spec/<fork>` (for example `go generate ./spec/gloas`) after modifying SSZ structs or tags.
- **Consensus spec test vectors**: Use `.github/scripts/fetch-spec-tests.sh` to fetch official fixtures for local spec tests.

## Gotchas

- **Upstream sync boundary**: `spec/phase0` through `spec/gloas` (and their corresponding `api/v1/` packages) are periodically synced from upstream `attestantio/go-eth2-client`. Editing upstream-owned packages directly introduces merge conflicts on future syncs; non-fork-specific fixes are generally better sent upstream.
- **Generated SSZ files (`*_ssz.go`)**: Do not hand-edit `*_ssz.go` files or hand-roll `HashWalker` code; update the struct tags and re-run `go generate` for that package.
- **Custom linter rules**: `golangci-lint` uses `.custom-gcl.yml` (`attgo`) and enforces Apache-2.0 license headers (`goheader`), `gofumpt`/`gci` import formatting, and `revive` rules on newly added code.
