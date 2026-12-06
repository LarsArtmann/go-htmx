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

- `module_boundary_test.go` enforces the DAG and the release gates: the root never requires `htmxtest`, `templ`, `httputil` or `go-etag`, `static` requires nothing, replaces are relative, and every sibling require names the release version (one version for all three modules) next to a relative replace to its directory.
- Relative `replace` directives are permanent (the go-datastar model, design record D15); consumers never see them and resolve the versions from the proxy. The go-release and go-modularize skills call a replace in a published `go.mod` poison; here it is deliberate, and what breaks a release is a placeholder or pseudo-version in a sibling require. `TestSiblingRequiresNameAReleaseVersion` fails on it, and so do the require audits in CI and in the flake `test` app.
- To bump for a release: `go mod edit -require=...@vX.Y.Z` on the three sibling requires, then `go test ./ -run TestSiblingRequires`.
- The root requires `golang.org/x/tools` for tests only: `TestDocspec` loads the real packages with `go/packages` (`STACK.md` has the row).
- `go.work` lists `.`, `./static`, `./htmxtest`. It is ignored by the owner's global git ignore: `git add -f go.work`.

## Commands

```bash
go build ./... ./static/... ./htmxtest/...
go test ./... ./static/... ./htmxtest/... -race -count=1
GOWORK=off go test ./...   # inside static/ and htmxtest/: proves each module resolves alone
go test -tags docspec -run TestDocspec -count=1 ./...   # type-checks the Go blocks of README.md
buildflow                  # the quality gate: lint, format, go.mod hygiene
buildflow --fix            # repairs, each verified by re-detection
nix flake check            # the three packages and the format check
```

CI pins Go 1.27.4 and golangci-lint v2.14.0 (`GOLANGCI_VERSION` in `.github/workflows/ci.yml`); the local golangci-lint may be newer. Do not run `golangci-lint --fix`, `gofmt`, `dprint` or `go mod tidy` by hand: run `buildflow`.

A stale vendor hash in `flake.nix` is repaired with `buildflow -s nix-hash-fix --fix`, never by hand. The flake reads tracked files only, so stage first (`git add -A`). `htmxtestVendorHash` also moves with every edit to the root's non-test `.go` files (the comment in `flake.nix` says why), and the single-step `nix-hash-fix` maps the attribute to `htmxtest/go.sum`, so it does not see a root edit: run `nix flake check` after the last Go edit; a full `buildflow --fix` repairs the hash, and so does a failed `nix build` of the `goModules` output followed by the single step.

## Conventions

- Tests: Ginkgo/Gomega in the root (`suite_test.go`), standard `testing` in `static/` and `htmxtest/`. No testify.
- Comments only as doc comments on exported identifiers, starting with the identifier name. No em dashes anywhere.
- Header constants are spelled as Go canonicalises them (`Hx-Request`, `Hx-Target`), not as the docs write them (`HX-Request`). The `canonicalheader` linter enforces it.
- Test requests through `httptest.NewRequestWithContext`, never `httptest.NewRequest` (`noctx`).
- Errors are go-error-family errors; `erraudit` runs in CI at v0.8.0 with `--enforce-go-error-family`. v0.3.0 lacks that flag; the CI and flake pins move together.

## Decisions that are not visible from code

One line each; the reasons and flip costs are in `docs/design/render-and-error-contract.md` (D4 to D16). Three of them are the plan's recommended answers taken as defaults while the owner was unavailable (owner question O2, closed in the amendment of `docs/adr/0004-cache-and-redirect-guard.md`): the 24-hour cache, the single redirect guard, and the `ErrorHandler(cfg)` closure. The fourth, the plain 500 on a failed render, was flipped on 2026-12-04 (D6).

- D4: every asset handler sends a content-hash ETag and `public, max-age=86400`; `ScriptTagVersioned` adds `?v=` so an upgrade is a new cache key.
- D5: one redirect guard, `SafeRedirectPath(raw) (string, bool)`. It returns the input unchanged, keeps the query string, rejects backslashes, schemes, hosts and root escape.
- D6: `Render` buffers first. A failed render writes nothing at all, not a header and not a status, and returns a Corruption error coded `htmx_render_failed`; the caller answers with `ErrorHandler`. There is no `WithErrorHandler` option, so a handler cannot write a second response.
- D7: `ErrorHandler` branch order: HTMX and auth error -> `Hx-Redirect`; other HTMX -> 200 + `Hx-Retarget` + `Hx-Reswap` + the detail text; browser -> `ErrorConfig.Page` or `http.Error` with the same text. The detail text is `ErrorConfig.Detail`, or `SafeDetail`. Before it answers, it removes every `Hx-*` response header set earlier, so a trigger or a URL change never rides an error answer.
- D14: `SafeDetail` answers a client fault with its own message, without the `[family:code]` prefix, and a failed render with `The page could not be displayed. Reload the page.`; the family defaults are operator language.
- D15: release model, relative `replace` directives in `go.mod` on top of real versions, three tags on one commit; the go-datastar shape, kept against the fleet skills because it keeps every gate green before and after a release.
- D16: `ScriptTagVersioned4` is the versioned script tag of the htmx 4 runtime; `ScriptTagVersioned` carries the htmx 2 version, so the two runtimes upgrade under different cache keys.
- D10: `Render` picks the fragment when `LoadScopeFor(r) == ScopeFragment`. `RenderPartial` alone is wrong: it is true for a boosted navigation.
- D13: the vendored htmx 2.0.11 and 4.0.1 runtimes honour `HX-Redirect` on any status, so the redirect branch keeps the error's status (401/403).
- D12: release tags are lockstep per module on one commit: `vX.Y.Z`, `static/vX.Y.Z`, `htmxtest/vX.Y.Z`. One flat tag cannot version a submodule.
- `IsAuthError` and `ErrorStatus` walk the whole error chain, joined errors included.

## Gotchas

- The remote is the public repository `github.com/LarsArtmann/go-htmx`. `v0.1.0`, `static/v0.1.0` and `htmxtest/v0.1.0` were pushed on 2026-12-06, on `cc7f3f4`. A tag is immutable once the proxy fetched it: never move or re-create one, a fix is a new version.
- A sibling require at a placeholder version (`v0.0.0`, `v0.0.0-00010101000000-000000000000`) breaks every consumer `go get`, and no local gate sees it because the `replace` hides it. Found on 2026-12-04, one tag away from a broken `v0.1.0`; the boundary tests and the require audits fail on it since.
- A command run with `GOFLAGS=-mod=mod` in the root, even `go doc`, adds module-graph lines to `go.sum`; the tidy check of CI fails on them. Repair with `GOWORK=off go mod tidy` in that module and verify with `go mod tidy -diff`.
- Set `Hx-*` response headers before `Render`: it writes the body, a header set afterwards never leaves a real server, and `httptest` cannot tell the difference. `ErrorHandler` removes every `Hx-*` header set before the failure, so a trigger or a URL change never rides an error answer.
- CI's docspec step type-checks the Go blocks of `README.md` against the real packages (`docspec_test.go`, build tag `docspec`, also enabled in `.golangci.yml` so the linter sees the file). Run it after editing a Go block in the README. It loads the real packages with `golang.org/x/tools/go/packages`, in workspace mode, because the root does not require `htmxtest`. `go/importer` cannot do it: `exportdata.FindPkg` passes `AllowBinary`, which makes `go/build.importGo` refuse the go command and fall back to a GOPATH search.
- An auto-commit daemon (`pma`) commits with a build gate; do not rely on it for a specific commit, and never commit without the owner's word.
- `static/static_test.go` pins the sha256 of each bundle. Updating a runtime means: re-vendor the pristine bytes, bump the version constant, update the pin, in one change. `renovate.json` watches the four version constants.
- A subagent provider may hit a usage limit (`zai` 5-hour limit, `synthetic` and `hyper` quotas): check the report before assuming work was done.
- A fleet-wide `buildflow update` (the `pma run` over every repository) rewrites `flake.lock`. When the new nixpkgs moves `go_1_27`, the flake's pin assertion (`toolchainVersion` in `flake.nix`) fails every nix target until `toolchainVersion` and every `go-version` in `.github/workflows` move to the same patch. On 2026-12-05 that moved the pin from 1.27.3 to 1.27.4.
- The editor's language server shows stale errors for this repository (`undefined: SafeRedirectPath`, `parallel golangci-lint is running`). They are not the verdict. The verdict is the pinned lint run, per module: `GOLANGCI_LINT_CACHE=<a fresh directory> GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./... --timeout 10m`
- Annotating a status report: `go run ./assets/annotate.go status-items <report> <spec>` (run inside the docs-health skill directory) reads a TAB-separated spec of `key<TAB>verdict` lines, and the verdict is the rendered text itself (`done at` and a hash in backticks, or an arrow and `routed to ...`); the marker letter form (`h:<hash>`) lands literally. Always run it with `--verify` first and read every matched line.
- GitHub enables Dependabot version updates by itself on a new public repository: two pull requests opened within a minute of the first push. `renovate.json` covers only the four script versions, so the two do not overlap.
- On the very first push of the repository, `codeql` and `coverage` created no run although their path filters matched, while `CI`, `nix` and `actionlint` ran. Both workflows have `workflow_dispatch` now, so a scan or the coverage badge can be rebuilt by hand.
- The `pma` auto-commit daemon commits within seconds in some repositories of the fleet (seen in crush-config and dnsblockd on 2026-12-06), and a pre-commit hook re-stages the working copy of a file even when the commit is built in a private index. To change a file another session has open: work from a separate worktree or clone, and commit the blob, not the working copy.

## BuildFlow findings that stay

`buildflow --fix` on 2026-12-05 leaves these warnings. Each is a deliberate non-fix; fix the cause, not the finding, when its reason goes away.

| Tool                        | Count | Why it stays                                                                                                                                                                                                                                  |
| --------------------------- | ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go-version-auto-configure` | 8     | the workflows and the flake pin Go 1.27.4, one exact patch, and the flake asserts that nixpkgs' `go_1_27` is that version. CI runs that patch                                                                                                 |
| `branching-flow`            | 19    | `brandid` swap hazards on parameters that share the type string, in the test kit and in `ServeAsset`. The signatures name the headers a reader knows; branded string types would widen the public API for a mix-up the first test run catches |
| `library-policy`            | 8     | recommends `httputil` next to every `net/http` import. ADR 0003 keeps the root free of `httputil`                                                                                                                                             |
| `nix-checker`               | 3     | the two vendor hashes are inlined in `flake.nix`. `buildflow -s nix-hash-fix --fix` rewrites them in place; a file per hash adds two files to a one-line change                                                                               |
| `art-dupl`                  | 2     | two similar blocks in the table-driven specs of `method_override_test.go`                                                                                                                                                                     |
| `erraudit` (htmxtest)       | 2     | `Render` in `htmxtest/render.go` returns a bare `error`, like the `htmx.Renderer` interface it mirrors                                                                                                                                        |
| `go-auto-upgrade`           | 4     | suggests `samber/lo` for two loops of `docspec_test.go` and `lo.FromPtr` for the nil guard in `render.go`. `samber/lo` is not a dependency; the guard keeps the Corruption wrap explicit                                                      |
| run time                    | 1     | the full run takes about 100 s against a budget of 60 s; the nix build verification dominates                                                                                                                                                 |

## Related repositories

`cqrs-htmx` (the origin; its `htmx` package is the copy this repo must not drift from silently), `go-datastar` (the shape this repo follows: layout, tags, release checklist), `templ-components`, `go-appkit`, `go-service-template` (the pointer rows that should name this library).
