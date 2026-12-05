# STACK - go-htmx

> The deliberate foundation of this project: every significant dependency was
> chosen, not accumulated. Generated 2026-12-03 by the stack-selection skill
> (profile: Go library, the fleet's one home for the HTMX protocol on the
> server, ported from `github.com/larsartmann/cqrs-htmx/v4/htmx`).
> This is a LIVING document: update the row when the reason changes, delete
> the row when the dependency goes.
> Enforced by `stack-selection/scripts/stack-drift-check.sh <project-dir>`:
> every direct github.com/larsartmann/* require must have a Chosen foundation
> row. Exit 0 = consistent; exit 1 = undeclared or contradicted dep; exit 2 =
> this file is missing.

## Profile

| Axis         | Answer                                                                                                                                              |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Shape        | Library (not a service): request headers as typed values, fluent response builder, page-or-fragment render seam, error contract, embedded runtime   |
| Domain       | The HTMX protocol vocabulary for the fleet's server-rendered apps; the extraction trigger is `cqrs-htmx`'s own modularization revisit item          |
| Persistence  | None                                                                                                                                                |
| Interfaces   | HTTP + HTMX only; no CLI, no SSE transport, no JSON API                                                                                             |
| Scale target | Fleet-wide: 38 repos were scanned and 26 carry a hand-rolled render helper today (README); consumers are the templ apps                             |
| Constraints  | Nix flake build; no private dependencies; three Go modules in a strict DAG (`static` -> root `htmx` -> `htmxtest`); testify banned by how-to-golang |

## Chosen foundation

| Category                       | Choice (first-party = ★)                               | Why this, not that                                                                                                                                                                                                                                                                                                                                              | Owning skill / docs                                         | Revisit when                                                                   |
| ------------------------------ | ------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------ |
| Embedded runtime (assets)      | ★ `go-htmx/static` (own submodule)                     | Its own module so a consumer who wants only the asset gets zero Go dependencies; not vendoring `htmx.min.js` per app (12 apps ship their own copy, 8 runtime versions in play, README) and not `cqrs-htmx/v4/htmx` (locked inside that module's 11-repo private closure)                                                                                        | This repo owns it; README and planning doc D1, D4, D9       | A new htmx version lands, or the `loading-states` extension decision (B10)     |
| Error classification           | ★ `github.com/larsartmann/go-error-family`             | Classification for the render seam's returned error and the error contract's status mapping and auth-code detection (D1, D7); not stdlib `fmt.Errorf("%w")` (no classification vocabulary, the capability map's "when not" is about simple wrapping) and not `httputil` (middleware owner; `cfg.IsAuthError` keeps the root httputil-free)                      | README + pkg.go.dev (no owning skill in the capability map) | The error contract needs a classification the family vocabulary cannot express |
| HTTP primitives                | `net/http` (stdlib)                                    | A library must not impose a framework; not ★ go-appkit (service/daemon preset, see excluded) and not router frameworks (echo/chi/fiber are on the how-to-golang moderate list, replaced by `net/http.ServeMux`)                                                                                                                                                 | how-to-golang                                               | Never in this repo; a consuming app picks its own spine                        |
| BDD test framework (test-only) | `github.com/onsi/ginkgo/v2` + `github.com/onsi/gomega` | The how-to-golang policy answer for BDD specs; D11 sends the contracts (request parsing, render seam, error contract, asset serving) to Ginkgo/Gomega and pure functions to tables; not `testify` (banned)                                                                                                                                                      | how-to-golang                                               | `htmxtest` gaining ginkgo if specs move into the kit                           |
| go.mod parsing (test-only)     | `golang.org/x/mod`                                     | `modfile` parses the three go.mod files in the module boundary test, so the D1 DAG is machine-checked; not hand-rolled string parsing of go.mod (drift-prone)                                                                                                                                                                                                   | pkg.go.dev/golang.org/x/mod                                 | The Go toolchain ships a supported go.mod parser in stdlib                     |
| Package loading (test-only)    | `golang.org/x/tools` (`go/packages`)                   | Loads the types of the real packages for `TestDocspec`, the type check of the Go blocks of `README.md`; not `go/importer`, which the standard library documents as unfit for modules and which cannot see a package of a module (verified 2026-12-05), and not a hand-rolled `go list -export` lookup, which needs a subprocess per package of the import graph | pkg.go.dev/golang.org/x/tools/go/packages                   | The standard library ships a module-aware type loader                          |

Rules for this table:

- One row per concern actually needed by the profile; not per category in
  the capability map. Absent concern = absent row.
- "Why this, not that" names the rejected alternative. A choice without a
  rejected alternative was not a decision.
- First-party libs are marked ★ and were verified to exist before this
  table was written (evidence in Enforcement).

Banned-library check (2026-12-03): no chosen dependency appears in
`/home/lars/.config/crush/skills/how-to-golang/references/banned-libraries.md`;
`testify` is on that list's critical row (use instead: ginkgo/gomega) and is
deliberately excluded below.

## Deliberately excluded

| Candidate                                 | Reason                                                                                                                                                                                                                                                                                                                                                   |
| ----------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `github.com/a-h/templ`                    | The root never imports templ: `Renderer` is the structural interface `Render(context.Context, io.Writer) error`, which every templ component satisfies (D3; cqrs-htmx ADR-0001 parity per the planning doc). Revisit: a templ submodule for page-head templates when that plan starts                                                                    |
| `github.com/larsartmann/httputil`         | Owns CSRF and CSP nonce middleware (README scope table); the error contract takes a caller-supplied `IsAuthError` (D7), so the root stays httputil-free. Revisit: the root ever ships middleware defaults                                                                                                                                                |
| `github.com/larsartmann/go-etag/server`   | stdlib covers single-asset conditional GET (D10), the go-datastar model. Revisit: conditional GET grows past single assets                                                                                                                                                                                                                               |
| `github.com/larsartmann/cqrs-htmx`        | The extraction source, not a dependency; requiring it would recreate the 11-repo private closure the extraction exists to avoid (README, dnsblockd evidence). Revisit: never, while it stays the source                                                                                                                                                  |
| `github.com/larsartmann/templ-components` | Markup components stay there (README scope table); this root supplies protocol values, not markup. Revisit: the page-head/shell plan                                                                                                                                                                                                                     |
| `github.com/larsartmann/go-sse`           | SSE transport is out of scope (README scope table: it stays with `go-sse` and `go-appkit/realtime`). Revisit: SSE transport enters this library's scope                                                                                                                                                                                                  |
| `github.com/PuerkitoBio/goquery`          | Tests assert on strings (D11); DOM parsing adds a dependency for nothing the specs need. Revisit: DOM-level assertions become necessary                                                                                                                                                                                                                  |
| `github.com/stretchr/testify`             | Banned by how-to-golang (banned-libraries.md, critical: encourages assert-based testing over BDD); the replacement ginkgo/gomega is chosen above                                                                                                                                                                                                         |
| ★ go-appkit preset (go-service-template)  | The fleet default covers NEW Go HTTP services and daemons (owner ruling 2026-11-21); this repo is a library with no server process, so the preset spine (lifecycle, DI container, health) has no surface to wire into. Declining the default is a recorded fit decision per the stack-selection skill. Revisit: only if this repo ever becomes a service |
| `github.com/larsartmann/go-datastar`      | The sibling protocol library and the shape this repo follows (static submodule, lockstep per-module tags, see `docs/version.md`); a shape template, not a dependency. Revisit: shared protocol abstractions are ever extracted                                                                                                                           |

Every high-importance candidate the profile plausibly touched is listed
above with a reason; silence about a known candidate is an unmade decision,
not a decision.

## Wiring order

1. **Wiring skeleton**: `go.work` (`use . ./static ./htmxtest`) plus the three `go.mod` files with relative `replace` directives, so local builds resolve before anything is published; `golang.org/x/mod` enters as a test-only require for the module boundary test (T02).
2. **static**: the embedded runtime module; four asset files, version consts, sha256 pins, zero dependencies; proved by `GOWORK=off go test ./...` in `static/` (T04).
3. **root**: the protocol port (package `htmx`); requires `github.com/larsartmann/go-htmx/static` and `github.com/larsartmann/go-error-family` (D1); ginkgo/gomega as test-only requires (D11, pinned per D12); `golang.org/x/tools` as a test-only require of the docspec check (2026-12-05).
4. **htmxtest**: the test kit; requires `github.com/larsartmann/go-htmx` (relative `replace ..`) and `go-error-family` for its two wrap sites, on standard `testing`; a matcher library joins only if the kit needs one.
5. **BuildFlow config and flake**: quality gate and nix packaging via the `buildflow` and `go-nix-helpers` skills (T03); no private dependencies, so the `nix-private-go-repos` skill is not needed.

Hygiene: re-run `stack-drift-check.sh` after adding any
`github.com/larsartmann/*` require; a new first-party dep without a row in
this file is an unmade decision.

## Enforcement

Command (2026-12-03):

```
bash /home/lars/.agents/skills/stack-selection/scripts/stack-drift-check.sh /home/lars/projects/go-htmx
```

Output and exit code:

```
OK: root — no first-party (larsartmann/*) requires
OK: htmxtest — sibling github.com wired in Wiring order
OK: static — no first-party (larsartmann/*) requires
PASS: all go.mod first-party deps ⊆ STACK.md (/home/lars/projects/go-htmx)
EXIT_CODE=0
```

Two readings of that output, for the next editor:

- "root: no first-party requires" reflects the moment of the run; D1 puts
  `go-error-family` on the root, so the Chosen-foundation row above is
  already in place and the check stays green once that require lands.
- "sibling github.com" is how the script labels `htmxtest`'s require of the
  root module `github.com/larsartmann/go-htmx` (a sibling require of the
  project's own module tree); it is checked against the `htmxtest` wiring
  entry, which names the module path.

Existence check evidence for `go-error-family` (2026-12-03):

- `README.md` and `go.mod` present in `/home/lars/projects/go-error-family`.
- `git -C /home/lars/projects/go-error-family describe --tags` returned
  `v0.12.0-14-g1600c18`, so HEAD is past tag `v0.12.0`.
- `meta get --project go-error-family`: tagged `lib`, importance 55, clean
  tree, last commit 1600c18 (2026-11-24).
- Adoption: `grep -l "larsartmann/go-error-family" /home/lars/projects/*/go.mod | wc -l`
  returned 148.

The `static` submodule is this repo's own module (go.mod verified on disk,
zero dependencies); it is not an external package, so a published-tag check
does not apply until the first `static/vX.Y.Z` tag (T09). Phase 1 ran with the `meta`
CLI available, so no fallback evidence path was used.

## Decision log

- 2026-12-03: Initial selection (stack-selection skill, task T01 of
  `docs/planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md`).
  Phase 1 ran with the `meta` CLI available (no fallback needed); the
  go-error-family existence check passed; the how-to-golang
  banned-libraries reference was checked and no chosen dependency is banned.

- 2026-12-05: `golang.org/x/tools` (`go/packages`) added as a test-only require
  of the root for `TestDocspec`. `go/importer` was tried first and cannot
  import a package of a module: `exportdata.FindPkg` passes `AllowBinary`, and
  `go/build.importGo` then refuses the go command and falls back to a GOPATH
  search.
