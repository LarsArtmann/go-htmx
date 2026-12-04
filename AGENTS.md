# AGENTS.md

Concise, enduring context for AI sessions in this repository. Change history lives in `CHANGELOG.md`, open work in `TODO_LIST.md`, the feature inventory in `FEATURES.md`.

## What this is

`go-htmx` is the HTMX vocabulary for Go servers, moved out of `cqrs-htmx/v4/htmx` into a module with no framework behind it. Sibling of `go-datastar`. The reasons are in `docs/adr/`, the decisions in `docs/design/render-and-error-contract.md`, the vocabulary in `docs/DOMAIN_LANGUAGE.md`, the dependency record in `STACK.md`.

## Modules and the DAG

| Module                                    | Path        | Depends on                  |
| ----------------------------------------- | ----------- | --------------------------- |
| `github.com/larsartmann/go-htmx/static`   | `static/`   | nothing                     |
| `github.com/larsartmann/go-htmx`          | root        | `static`, `go-error-family` |
| `github.com/larsartmann/go-htmx/htmxtest` | `htmxtest/` | the root, `go-error-family` |

- `module_boundary_test.go` enforces the DAG: the root never requires `htmxtest`, `templ`, `httputil` or `go-etag`, `static` requires nothing, replaces are relative.
- Relative `replace` directives are permanent (the go-datastar model); consumers resolve the submodules from the proxy.
- `go.work` lists `.`, `./static`, `./htmxtest`. It is ignored by the owner's global git ignore: `git add -f go.work`.

## Commands

```bash
go build ./... ./static/... ./htmxtest/...
go test ./... ./static/... ./htmxtest/... -race -count=1
GOWORK=off go test ./...   # inside static/ and htmxtest/: proves each module resolves alone
buildflow                  # the quality gate: lint, format, go.mod hygiene
buildflow --fix            # repairs, each verified by re-detection
nix flake check            # the three packages and the format check
```

CI pins Go 1.27.3 and golangci-lint v2.14.0 (`GOLANGCI_VERSION` in `.github/workflows/ci.yml`); the local golangci-lint may be newer. Do not run `golangci-lint --fix`, `gofmt`, `dprint` or `go mod tidy` by hand: run `buildflow`.

## Conventions

- Tests: Ginkgo/Gomega in the root (`suite_test.go`), standard `testing` in `static/` and `htmxtest/`. No testify.
- Comments only as doc comments on exported identifiers, starting with the identifier name. No em dashes anywhere.
- Header constants are spelled as Go canonicalises them (`Hx-Request`, `Hx-Target`), not as the docs write them (`HX-Request`). The `canonicalheader` linter enforces it.
- Test requests through `httptest.NewRequestWithContext`, never `httptest.NewRequest` (`noctx`).
- Errors are go-error-family errors; `erraudit` runs in CI at v0.8.0 with `--enforce-go-error-family`. v0.3.0 lacks that flag; the CI and flake pins move together.

## Decisions that are not visible from code

One line each; the reasons and flip costs are in `docs/design/render-and-error-contract.md` (D4 to D13). Four of them are the plan's recommended answers taken as defaults while the owner was unavailable (owner question O2 in `TODO_LIST.md`): the 24-hour cache, the single redirect guard, the plain 500 on a failed render, and the `ErrorHandler(cfg)` closure.

- D4: every asset handler sends a content-hash ETag and `public, max-age=86400`; `ScriptTagVersioned` adds `?v=` so an upgrade is a new cache key.
- D5: one redirect guard, `SafeRedirectPath(raw) (string, bool)`. It returns the input unchanged, keeps the query string, rejects backslashes, schemes, hosts and root escape.
- D6: `Render` buffers first. A failed render writes no page byte, calls the `WithErrorHandler` hook or sends the plain 500 `failed to render page`, and returns a Corruption error coded `htmx_render_failed`.
- D7: `ErrorHandler` branch order: HTMX and auth error -> `Hx-Redirect`; other HTMX -> 200 + `Hx-Retarget` + `Hx-Reswap` + `SafeDetail`; browser -> `ErrorConfig.Page` or `http.Error`.
- D10: `Render` picks the fragment when `LoadScopeFor(r) == ScopeFragment`. `RenderPartial` alone is wrong: it is true for a boosted navigation.
- D13: the vendored htmx 2.0.11 and 4.0.1 runtimes honour `HX-Redirect` on any status, so the redirect branch keeps the error's status (401/403).
- D12: release tags are lockstep per module on one commit: `vX.Y.Z`, `static/vX.Y.Z`, `htmxtest/vX.Y.Z`. One flat tag cannot version a submodule.
- `IsAuthError` and `ErrorStatus` walk the whole error chain, joined errors included.

## Gotchas

- No git remote exists yet (owner question O1). Nothing is pushed and no version resolves from the proxy. A tag before the remote is local only.
- An auto-commit daemon (`pma`) commits with a build gate; do not rely on it for a specific commit, and never commit without the owner's word.
- `static/static_test.go` pins the sha256 of each bundle. Updating a runtime means: re-vendor the pristine bytes, bump the version constant, update the pin, in one change. `renovate.json` watches the four version constants.
- A subagent provider may hit a usage limit (`zai` 5-hour limit, `synthetic` and `hyper` quotas): check the report before assuming work was done.

## Related repositories

`cqrs-htmx` (the origin; its `htmx` package is the copy this repo must not drift from silently), `go-datastar` (the shape this repo follows: layout, tags, release checklist), `templ-components`, `go-appkit`, `go-service-template` (the pointer rows that should name this library).
