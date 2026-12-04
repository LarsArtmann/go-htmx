# ADR 0001: A standalone module, not a package inside an existing library

Date: 2026-12-03

## Context

The cross-repo review scanned 38 repos (34 templ apps plus `templ-components`,
`cqrs-htmx`, `go-appkit`, `go-service-template`) and found the same HTMX
knowledge re-derived in each app (`README.md`, "Why it exists"): 26 hand-rolled
render helpers in 7 different failure behaviours, 10 apps reading `Hx-Request`
by hand, 10 hand-written `htmx:responseError` listeners, 12 apps vendoring
their own `htmx.min.js`, 8 distinct runtime versions, and 4 definitions of the
swap-style enum.

A complete protocol package already exists as `cqrs-htmx/v4/htmx`, but it is
locked inside the cqrs-htmx module. The README quotes
`dnsblockd/internal/server/admin/admin.go:120-125`, which re-implements the
helper locally because importing the root module "dragged its whole private
dependency closure ... (11 repos) into the hermetic flake for a helper this
size" (`README.md`). cqrs-htmx itself asked for this extraction: its
modularization proposal lists as a revisit trigger "Extracting `htmx` as a
standalone library for non-CQRS use cases"
(`docs/modularization/PROPOSAL.md:154`, cqrs-htmx repo).

Two other homes were weighed against a standalone module.

### Why not inside go-appkit core

go-appkit is the generic HTTP spine (JSON handlers, error pages, SSE), with
form binding in `go-appkit/httpx` and the SSE transport in
`go-appkit/realtime`; the README scope table keeps all of those in its "stays
elsewhere" column. The HTMX vocabulary is a protocol concern, not spine
plumbing. The README positions this repo as the sibling of `go-datastar`,
which made DataStar patches first-class Go values in its own protocol library
and is named "the shape this repository follows" (`README.md`, "Why it exists",
"Related").

### Why not inside `templ-components/htmx`

`templ-components/htmx` owns markup templates (loading, toasts, confirm,
polled regions), not protocol vocabulary (`README.md` scope table). 26
repository directories import templ-components, and markup and protocol change
for different reasons; the plan therefore declines moving that markup into
go-htmx outright (plan section 2.3, row "Moving templ-components/htmx markup
into go-htmx", verdict DECLINED).

## Decision

go-htmx is its own module, `github.com/larsartmann/go-htmx`, holding the
protocol vocabulary, the templ bridge, the error contract, and the embedded
runtime (`README.md`, "What you get"). The templ bridge is the structural
`Renderer`, not a templ import (ADR 0003). The port starts from
`cqrs-htmx/htmx`, whose only non-stdlib import is `internal/hx`, used for one
function, `ServeJS`; "the first cut is a move, not a design" (plan section 0,
fact 1). The module layout and tagging are separate decisions (ADR 0002).

## Consequences

- Apps import the protocol without the CQRS closure, so dnsblockd's local
  re-implementation and the 26 hand-rolled helpers get one replacement
  (README; plan tasks T05 and T14).
- cqrs-htmx v4 is frozen, not forked: a pointer comment and a test-only parity
  test, deletion in the v5 window (plan D8; cqrs-htmx ADR-0062 allows exactly
  one breaking window per major version).
- Each library ships on its own release rhythm; the root never drags another
  library's dependency closure into a consumer's build.
