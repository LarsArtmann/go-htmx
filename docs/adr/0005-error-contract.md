# ADR 0005: The error contract for HTMX requests

Date: 2026-12-03

Status: default taken at the design gate on 2026-12-03 (design doc header);
the adapter shape can be flipped by changing the type of one field and one
function (design doc table, D7 flip cost).

## Context

Nine different answers to "what does a 4xx swap to" exist across the fleet,
plus 10 hand-written `htmx:responseError` listeners (plan section 0, fact 12).
An error status makes htmx skip the swap, so a bare 4xx renders nothing; the
contract below is the server half that fixes this (design doc, D7; plan T12.7).

## Decision

One sentence law: **an HTMX request never gets a bare 4xx it cannot swap.**

The adapter is a closure built from config (design doc, D7 section):

```go
type ErrorConfig struct {
    LoginURL    string           // default "/login"
    FlashTarget string           // default "#flash"
    FlashSwap   string           // default "innerHTML"
    IsAuthError func(error) bool // default: the two auth codes
    Page        func(http.ResponseWriter, *http.Request, error)
}
func ErrorHandler(cfg ErrorConfig) func(w http.ResponseWriter, r *http.Request, err error)
```

Branch order, first match wins (design doc, D7 section):

1. **HTMX request and auth error**: `HX-Redirect: cfg.LoginURL`. The status is
   the one the vendored runtimes honour for this header; the implementing task
   reads `static/htmx.min.js` and `static/htmx4.min.js` and records the
   evidence in the doc comment.
2. **Any other HTMX request**: status 200, `HX-Retarget: cfg.FlashTarget`,
   `HX-Reswap: cfg.FlashSwap`, body `text/plain` with `SafeDetail(err)`. An
   error status would make htmx skip the swap, so the flash rides the success
   path.
3. **Browser**: `cfg.Page(w, r, err)` when set, so the app keeps its styled
   page and the real status; a nil `Page` gets `http.Error` with
   `SafeDetail(err)` and `ErrorStatus(err)`.

Auth detection is caller-supplied (`cfg.IsAuthError`), which keeps httputil
out of the root (ADR 0003). The default `IsAuthError` walks the whole unwrap
chain, joined errors included, and answers true for the codes `unauthorized`
or `forbidden` (`CodeUnauthorized`, `CodeForbidden`); cqrs-htmx checks only
the outermost coded error, so a wrapped domain `unauthorized` is missed there
(design doc, D7 section).

`ErrorStatus(err) int` maps the two auth codes to 401 and 403, otherwise
`errorfamily.HTTPStatus`, nil to 500. `SafeDetail(err) string` returns the
error text for a status below 500 and the public default message for a server
fault, so a 5xx never echoes internals. `Refresh(w, on)` writes
`HX-Refresh: true` or `false`; refresh beats redirect when an expired session
should keep its URL: the reload lands on the same page and the auth middleware
renders the login page with the original address (the dnsblockd answer, 401
plus `HX-Refresh`) (design doc, D7 section).

## Consequences

- Every HTMX error renders the flash region with the safe detail instead of
  swapping nothing.
- A browser keeps the real status and the app's own styled page.
- Wrapped auth errors are detected via the shared `unauthorized`/`forbidden`
  code convention (design doc, D7 section).
