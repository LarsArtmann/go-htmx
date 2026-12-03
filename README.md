# go-htmx

**The fleet's one home for HTMX on the server: the protocol vocabulary, the templ bridge, and the embedded runtime.**

Sibling of [`go-datastar`](https://github.com/LarsArtmann/go-datastar) (DataStar protocol library). Where `go-datastar` made DataStar patches first-class Go values, `go-htmx` makes the HTMX vocabulary first-class Go values so apps stop re-deriving it.

## Status

**Pre-implementation.** The cross-repo review finished on 2026-12-03; no Go code exists yet. Planned module path: `github.com/larsartmann/go-htmx`.

- [Evidence ledger](docs/architecture-understanding/2026-12-03_htmx-fleet-evidence.md): every `file:line` behind the findings
- [Candidate brief](docs/architecture-understanding/2026-12-03_12-15_htmx-centralization-deepening.html): ranked deepening candidates

## Why it exists

38 repos were scanned (34 templ apps plus `templ-components`, `cqrs-htmx`, `go-appkit`, `go-service-template`). The same HTMX knowledge is re-derived in each app:

| Duplicated today                                                                               | Count |
| ---------------------------------------------------------------------------------------------- | ----- |
| Apps with a hand-rolled "render this templ template" helper, in 7 different failure behaviours | 26    |
| Apps reading `Hx-Request` by hand                                                              | 10    |
| Apps shipping their own `htmx:responseError` listener                                          | 10    |
| Distinct htmx runtime versions in play (1.9.10 to 4.0.1)                                       | 8     |
| Apps vendoring their own `htmx.min.js`                                                         | 12    |
| Definitions of the swap-style enum across libraries and apps                                   | 4     |

A complete protocol package already exists as `cqrs-htmx/v4/htmx`, but it is locked inside the cqrs-htmx module. `dnsblockd` re-implements it locally because importing the root module "dragged its whole private dependency closure ... (11 repos) into the hermetic flake for a helper this size" (`dnsblockd/internal/server/admin/admin.go:120-125`). `cqrs-htmx`'s own modularization proposal lists "extracting `htmx` as a standalone library for non-CQRS use cases" as a revisit trigger. This repo is that trigger firing.

## Scope

| Belongs here                                                                                           | Stays elsewhere                                                                                       |
| ------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------- |
| HTMX request and response vocabulary: header constants, request parsing, swap styles, trigger payloads | Markup templates (loading, toasts, confirm, polled regions): `templ-components/htmx`                  |
| "Render a templ template for this request": page vs fragment, out-of-band envelopes                    | The `hx-*` attribute builder and page shell: `templ-components/utils/wire`, `templ-components/layout` |
| The error contract: what an HTMX request gets on a 4xx/5xx                                             | CSRF and nonce middleware: `httputil`                                                                 |
| The page-head bootstrap: `htmx-config`, CSRF header injection, script order                            | SSE transport: `go-sse`, `go-appkit/realtime`                                                         |
| The embedded runtime and extensions, served with cache headers                                         | CQRS handler options: `cqrs-htmx` root                                                                |
| Test helpers for HTMX handlers                                                                         | Form binding and validation: `go-appkit/httpx`, `templ-components/forms`                              |

## Intended responsibilities

The cut order and the interfaces are decided in the design round that follows the brief. Responsibilities, not signatures:

1. **Protocol**: everything `cqrs-htmx/v4/htmx` owns today, freed from the module closure.
2. **Runtime**: embedded `htmx.js` plus the `sse` and `idiomorph` extensions, the way `go-datastar/static` ships the DataStar client.
3. **Templ bridge**: page-or-fragment rendering and out-of-band responses, in a submodule so the protocol package never requires `templ` (ADR-0001 in `cqrs-htmx` keeps that a feature).
4. **Tests**: render-to-string, HTMX request factories, header assertions, in the spirit of `go-datastar/datastartest`.

## Getting started

Nothing to `go get` yet. Until the first cut ships, the working library is `github.com/larsartmann/cqrs-htmx/v4/htmx`.

## Related

| Library                                                               | Role                                                                                |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| [`cqrs-htmx`](https://github.com/LarsArtmann/cqrs-htmx)               | Current home of the protocol package; the domain layer for event-sourced apps       |
| [`templ-components`](https://github.com/LarsArtmann/templ-components) | templ markup for HTMX and DataStar, the `wire.Action` attribute builder, page shell |
| [`go-appkit`](https://github.com/LarsArtmann/go-appkit)               | Generic HTTP spine (JSON handlers, error pages, SSE)                                |
| [`go-datastar`](https://github.com/LarsArtmann/go-datastar)           | The DataStar sibling and the shape this repo follows                                |
| [`httputil`](https://github.com/LarsArtmann/httputil)                 | CSRF and CSP nonce middleware this library consumes                                 |

## License

MIT (to match the sibling libraries; file lands with the first cut).
