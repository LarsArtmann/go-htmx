# ADR 0003: The root stays free of templ, httputil and go-etag

Date: 2026-12-03

## Context

The root package must render pages and fragments for templ applications, serve
assets over HTTP, and classify errors. Each of those pulls in a dependency the
library does not need: templ for markup, httputil for security middleware,
go-etag for conditional GET. A protocol library's dependency graph is
consumers' dependency graph; every forced import is imposed on all of them
(cqrs-htmx ADR-0001 argues exactly this against taking on `htmx-go`).

## Decision

### The root never imports templ

`Renderer` is the structural interface
`Render(context.Context, io.Writer) error`; every templ component satisfies it
(plan D3). `Render(w, r, page, fragment Renderer, ...)` and `OOB(id string,
fragment Renderer, ...)` accept any such value (design doc, D6 section). This
is cqrs-htmx ADR-0001 parity, which rejected a direct templ dependency:
"We currently don't depend on `templ` directly (duck-typing), which is a
feature" (`cqrs-htmx/docs/adr/0001-htmx-go-decision.md:21`, cqrs-htmx repo).
A templ import would end the templ-free structural `Renderer`
(`module_boundary_test.go`, `pathsThatMustStayOutOfTheRoot` comment).

### The root stays free of httputil

CSRF and nonce middleware belong to httputil (`README.md` scope table), and
the plan declines moving them: "httputil owns them; `Response.CSRFToken` is
dropped in the port" (plan section 2.3, row "CSRF or nonce middleware in the
root", verdict DECLINED). The error contract needs only an auth predicate, so
detection is caller-supplied via `ErrorConfig.IsAuthError`, which "keeps
httputil out of the root" (design doc, D7 section).

### The root stays free of go-etag

"stdlib covers single-asset conditional GET; go-datastar does the same" (plan
section 2.3, row "`go-etag/server` in the root", verdict DECLINED; plan D10).
Conditional GET is `http.ServeContent` over a `bytes.Reader`: stdlib only,
with full `If-None-Match` semantics (lists, `*`, weak tags), GET and HEAD
only, else 405 (design doc, D9 row).

### Enforcement

`module_boundary_test.go` forbids the three paths plus htmxtest in the root
go.mod:

- `TestRootModuleStaysFreeOfTemplHttputilAndGoEtag` rejects
  `github.com/a-h/templ`, `github.com/larsartmann/httputil` and
  `github.com/larsartmann/go-etag`.
- `TestRootModuleRequiresOnlyApprovedFirstPartyModules` allows exactly two
  first-party requires: `go-htmx/static` and `go-error-family`.

## Consequences

- Consumers render with templ, or with anything else that satisfies
  `Renderer`, without the library caring which.
- Auth detection travels through one function value; an app with a custom auth
  error type plugs in `ErrorConfig.IsAuthError` (design doc, D7 section).
- Page-head templates stay out of the root; that work is the templ submodule
  plan (plan section 2.3, "templ submodule and page-head templates", NEXT PLAN
  B4), which needs templ-components/layout coordination.
