# ADR 0004: One redirect guard and the runtime cache semantics

Date: 2026-12-03

Status: both decisions below are defaults taken at the design gate on
2026-12-03 (the owner was not available, so the plan's recommended answers
were TAKEN AS DEFAULT, design doc header). The owner question O2 covers the
cache headers; either decision can be flipped (design doc table).

Amended 2026-12-04: owner question O2 is closed. Under the owner's
instruction to finish the work, both decisions were kept; D4 and D5 stand
(design record, where D6 is the decision that was flipped).

## Context

Two problems came over from cqrs-htmx with the port.

1. **Stale clients.** The cqrs-htmx `ServeJS` handler sends
   `Cache-Control: public, max-age=31536000, immutable` with a version-keyed
   ETag at whatever stable path the app mounts; nine apps mount it that way,
   so after an upgrade a returning browser keeps the old runtime for a year
   (plan section 0, fact 2; design doc, D4 section). The sibling solved this:
   go-datastar's handler serves a content-hash ETag with `max-age=86400`, and
   its `ScriptTagVersioned` is called "the recommended JS-serving pattern" in
   its AGENTS.md (plan section 0, fact 3).
2. **Two redirect guards.** cqrs-htmx ships `sanitizeRedirectURL`
   (`response.go:277-300`, scheme and depth checks) and a prefix-only
   `SafeRedirectPath` (`redirect.go:36-42`), and they disagree (plan section
   0, fact 5).

## Decision

### Cache semantics (design doc D4, owner call O2)

Every asset handler sends `ETag` (the quoted hex of the first 16 bytes of the
asset's SHA-256), `Cache-Control: public, max-age=86400` and
`X-Content-Type-Options: nosniff`. `ScriptTagVersioned(path)` is the
documented way to mount the runtime: it adds `?v=<embedded version>` so each
release is a distinct cache key. `ScriptTagVersioned4(path)` does the same
for the htmx 4 runtime, with `HTMX4Version` (design record, D16). Flip cost:
one constant, one test, one doc paragraph. The alternative, keeping the
cqrs-htmx headers, stays available by flipping the constant (design doc, D4
section).

### One redirect guard (design doc D5)

```go
func SafeRedirectPath(raw string) (string, bool)
```

It returns `(raw, true)`, the input unchanged with query string and fragment
intact, when all hold: `raw` is non-empty and starts with `/`; it contains no
backslash; `url.Parse` succeeds; scheme, host and the opaque form are empty;
the parsed path does not escape the root (`..` above the root rejected, an
in-path normalisation such as `/a/../b` allowed). Otherwise `("", false)`.
Callers: `Redirect(w, r, path)` falls back to `/` for an unsafe path;
`Response.Redirect` sets `Hx-Redirect` only for a safe path and resolves a
deferred redirect through the same guard in `Apply` (design doc, D5 section).

What changed against the two cqrs-htmx guards (design doc, D5 section):

- `sanitizeRedirectURL` returned only the cleaned path, so a redirect target
  with a query string silently lost it, and it accepted backslashes.
- The prefix-only `SafeRedirectPath` looked only at the first two characters.
- Both test sets merge into one table with two deliberate tightenings: a
  backslash anywhere is rejected (WHATWG URL parsing treats `\` as `/` in
  special schemes), and the query string is kept. Flip cost: test vectors and
  two call sites.

## Consequences

- New adopters close the stale-client bug by default; existing apps that want
  the old header set flip one constant (design doc, D4 section).
- One guard means one redirect-safety test table; `Redirect` and
  `Response.Redirect` can no longer disagree (design doc, D5 section).
