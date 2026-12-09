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

- **Custom linter (`golangci-lint`)**: CI builds a custom `golangci-lint` binary from `.custom-gcl.yml` (which enables the `attgo` plugin) and checks only new issues against `origin/master`. Run `golangci-lint custom` and lint with `./custom-gcl run --new-from-merge-base=origin/master`.
- **Dynamic SSZ codegen**: Regenerate SSZ encoders/decoders and hashers with `go tool dynssz-gen` after modifying SSZ structs or tags.
- **Consensus spec test vectors**: Use `.github/scripts/fetch-spec-tests.sh` when updating or running official consensus-spec-tests fixtures locally.

## PR Scoping & Fork Lifecycle

- Keep diffs strictly scoped to the target fork and EIPs. Avoid modifying stable upstream packages (`phase0` through `fulu`) unless required for upstream compatibility or a shared versioned wrapper.
- Remove types, fields, and endpoints cleanly when an EIP is rejected or conflicts with the active specification (for example, FOCIL). Keep deferred optional EIPs gated rather than deleting them prematurely if they do not conflict with active fork types.
- Split mechanical cleanups, formatting sweeps, and unrelated refactors into separate PRs.
