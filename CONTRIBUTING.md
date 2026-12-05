# Contributing

Thanks for your interest in contributing!

## How to Contribute

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## Prerequisites

Go 1.27.4 is the pinned toolchain, in CI and in the Nix flake. The `go.mod`
files stay on the minor form (`go 1.27`) so a consumer's module graph is not
forced onto a patch release.

## Development Setup

### With Nix

```bash
nix develop            # Go 1.27.4, golangci-lint v2.14.0, erraudit, govulncheck, actionlint
nix run .#test         # the CI test matrix: every module alone, then the workspace
nix run .#lint-ci      # golangci-lint at the exact CI version
nix run .#erraudit     # the error-handling audit CI runs
nix run .#fmt          # treefmt
nix flake check        # the three packages and the format check
```

### Without Nix

```bash
go build ./... ./static/... ./htmxtest/...
go test ./... ./static/... ./htmxtest/... -race -count=1
GOWORK=off go test ./...   # inside static/ and htmxtest/: proves each module resolves alone
buildflow                  # the quality gate: lint, format, go.mod hygiene
buildflow --fix            # repairs, each verified by re-detection
```

`buildflow` owns formatting, `go mod tidy` and lint fixes. Do not run
`golangci-lint --fix`, `gofmt` or `go mod tidy` by hand: a hand run bypasses
the verification step and the two configs drift apart. To lint at the exact
CI version outside the dev shell:

```bash
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./... --timeout 5m
```

## Multi-Module Development

This repository is a Go workspace with three modules (rationale and rules:
[ADR 0002](docs/adr/0002-module-dag.md)):

| Module      | Import path                               | Role                        |
| ----------- | ----------------------------------------- | --------------------------- |
| root        | `github.com/larsartmann/go-htmx`          | the protocol package `htmx` |
| `static/`   | `github.com/larsartmann/go-htmx/static`   | the embedded htmx runtime   |
| `htmxtest/` | `github.com/larsartmann/go-htmx/htmxtest` | the consumer test kit       |

### Workspace mode and per-module isolation

Day to day, the workspace (`go.work`) resolves the three modules locally.
Before a pull request, also prove each module alone, which is what CI does
and what shows a broken `replace` directive:

```bash
for mod in . ./static ./htmxtest; do
  (cd "$mod" && GOWORK=off go build ./... && GOWORK=off go test ./... -count=1)
done
```

### Replace directives: the rules

1. Siblings resolve locally through relative replaces (root:
   `static => ./static`; htmxtest: `go-htmx => ..`, `static => ../static`).
   Never use absolute paths; they break every other checkout.
2. `go work sync` must be a no-op.
3. The root never requires `htmxtest`, `templ`, `httputil` or `go-etag`, and
   `static` requires nothing. `module_boundary_test.go` enforces this at
   test time.
4. A require of a sibling names the release version (`vX.Y.Z`), never a
   placeholder or a pseudo-version: a consumer ignores the replaces and
   resolves it from the module proxy. Bump with
   `go mod edit -require=...@vX.Y.Z`; `module_boundary_test.go` fails
   otherwise.

### The vendor hash that moves

The flake builds each module with `buildGoModule`. `htmxtest` reaches the
root through a directory replace, so Go's vendoring copies the root package
directory wholesale: any edit to a root `.go` file moves `htmxtestVendorHash`
in `flake.nix`. Never paste the new hash by hand; run
`buildflow -s nix-hash-fix --fix`. The flake reads tracked files only, so
stage a new file before a Nix command can see it.

## Conventions

- Tests: Ginkgo and Gomega in the root, standard `testing` in `static` and
  `htmxtest`. No testify.
- The Go blocks of the README are type-checked against the real packages in
  CI (`docspec_test.go`, build tag `docspec`). Run
  `go test -tags docspec -run TestDocspec -count=1 ./...` after editing one.
- Header constants use the spelling Go canonicalises (`Hx-Request`), and the
  `canonicalheader` linter enforces it.
- Errors are go-error-family errors; `erraudit` runs in CI.
- Comments only as doc comments on exported identifiers. No em dashes.

## Updating the vendored runtime

Re-vendor the pristine upstream bytes, bump the version constant and update
the sha256 pin in `static/static_test.go`, in one change. The ritual is in
[docs/static-js.md](docs/static-js.md).

## Releasing and per-module tags

All three modules version in lockstep from one commit: `vX.Y.Z` (root),
`static/vX.Y.Z` and `htmxtest/vX.Y.Z` together. Consumers resolve the
required versions from the module proxy and never see the replaces. Before
tagging, bump the three sibling requires with `go mod edit -require=...@vX.Y.Z`
and run `go test ./ -run TestSiblingRequires`. See
[docs/version.md](docs/version.md).

## Reporting Issues

Please use GitHub Issues to report bugs or request features. A bug report
carries the module versions (`go list -m github.com/larsartmann/go-htmx`),
the Go version and a minimal handler plus test; the `htmxtest` kit captures
a response in a few lines.
