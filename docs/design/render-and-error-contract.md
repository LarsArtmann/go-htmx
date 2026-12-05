# Render and error contract (design gate)

Status: recorded 2026-12-03 by the executing session (plan task T10). The owner
was not available for the gate, so every decision below is the plan's
recommended answer TAKEN AS DEFAULT and marked `default`. Any of them can be
flipped; the cost of flipping is listed per decision. Sources: plan
[2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md](../planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md)
sections 3 and 5, and the cqrs-htmx sources named in each row. Amended 2026-12-04: D6 was flipped and D14 and D15 were added. Amended 2026-12-05: D16 was added and D7 drops the stale `Hx-*` headers; the rows say so.

| ID | Question                            | Answer                                                              | How decided               | Flip cost                                 |
| -- | ----------------------------------- | ------------------------------------------------------------------- | ------------------------- | ----------------------------------------- |
| D4 | Cache headers for the runtime       | content-hash ETag, `max-age=86400`, versioned tag                   | `default` (owner call O2) | one constant, one test, one doc paragraph |
| D5 | One redirect guard or two           | one, `SafeRedirectPath(raw) (string, bool)`                         | `default`                 | test vectors and two call sites           |
| D6 | Render failure default, OOB default | `Render` returns the error and writes nothing; `hx-swap-oob="true"` | flipped 2026-12-04        | one branch in `Render`, one constant      |
| D7 | Error adapter shape                 | closure from config, `ErrorHandler(cfg)`                            | `default`                 | the type of one field and one function    |

## D4: cache headers for the runtime (`default`)

Every asset handler sends `ETag` = the quoted hex of the first 16 bytes of the
asset's SHA-256, `Cache-Control: public, max-age=86400` and
`X-Content-Type-Options: nosniff`. `ScriptTagVersioned(path)` is the
documented way to mount the runtime: it adds `?v=<embedded version>` so each
release is a distinct cache key.

Why: the cqrs-htmx handler sends `immutable` for one year at whatever stable
path the app mounts, so a returning browser keeps the old runtime for a year
after an upgrade (nine apps mount it that way). The go-datastar handler sends
a content ETag with 24 hours and its AGENTS.md calls the versioned tag "the
recommended JS-serving pattern". The alternative (keep the cqrs-htmx headers)
stays available by flipping the constant.

Asset handlers answer GET and HEAD only, with `405`, `Allow: GET, HEAD` and a
short text body, and `http.ServeContent` also serves `Range` requests (206,
416); the cqrs-htmx handler wrote a bare 405 and ignored `Range`.

## D5: one redirect guard (`default`)

```go
func SafeRedirectPath(raw string) (string, bool)
```

It returns `(raw, true)`, the input unchanged with query string and fragment
intact, when all of these hold: `raw` is non-empty and starts with `/`; it
contains no backslash; `url.Parse` succeeds; scheme, host and the opaque form
are all empty; the parsed path does not escape the root (`..` above the root
is rejected, an in-path normalisation such as `/a/../b` is allowed). Otherwise
it returns `("", false)`.

Callers: `Redirect(w, r, path)` falls back to `/` for an unsafe path.
`Response.Redirect` sets `Hx-Redirect` only for a safe path and resolves a
deferred redirect through the same guard in `Apply`.

What changed against cqrs-htmx, where two guards disagreed: the old
`sanitizeRedirectURL` returned only the cleaned path, so a redirect target
with a query string silently lost it, and it accepted backslashes; the old
prefix-only `SafeRedirectPath` only looked at the first two characters. Both
test sets are merged into one table, with two deliberate tightenings: a
backslash anywhere is rejected (WHATWG URL parsing treats `\` as `/` in
special schemes), and the query string is kept.

## D6: the render seam (`default`)

- Selection: `Render(w, r, page, fragment Renderer, opts ...RenderOption) error`
  renders the fragment exactly when `LoadScopeFor(r) == ScopeFragment`, that is
  for a targeted HTMX request. A boosted navigation, a history restore and a
  plain browser request all get the page. `RenderPartial(r)` alone is NOT the
  rule: it returns true for a boosted request, which is why the standalone
  `RenderTemplComponent` in cqrs-htmx answers a boosted navigation with a
  fragment.
- Buffer first: the chosen renderer writes into a `bytes.Buffer`. Only on
  success does `Render` set `Content-Type: text/html; charset=utf-8`,
  `X-Content-Type-Options: nosniff`, the status (200 unless `WithStatus`) and
  the body. A failed render therefore never leaks a half page.
- Failure: `Render` writes nothing at all, not a header and not a status,
  and returns the render error wrapped as a go-error-family Corruption error
  with the code `htmx_render_failed` and the status 500. The response is the
  caller's, in one line: `itemsError(w, r, err)`, the handler `ErrorHandler`
  returns. Flipped on 2026-12-04: the 2026-12-03 default ran the
  `WithErrorHandler` hook, or wrote a plain `failed to render page`, and
  still returned the error, so a handler that answered the returned error
  wrote a second response, and a failed render without a hook showed a reader
  the bare line. One outcome, one channel: the caller decides whether the
  answer is a flash, a styled page or a redirect, and `ErrorHandler` already
  knows how. The option `WithErrorHandler` is gone.
- Status: `WithStatus(code)` overrides 200. A fragment must keep a 2xx status
  (htmx does not swap an error response), so errors go through `ErrorHandler`;
  a non-2xx status is for the page path, a styled 404 or 403 page.
- Out-of-band: `OOB(id string, fragment Renderer, swap ...SwapStrategy) Renderer`
  and `OOBHTML(id, html string, swap ...SwapStrategy) string` wrap a fragment
  in `<div id="..." hx-swap-oob="...">`. Default swap `true` (the cqrs-htmx
  semantics). The id is HTML-escaped. A fragment that already carries an
  `hx-swap-oob` attribute passes through untouched.

## D7: the error contract, server half (`default`)

```go
type ErrorConfig struct {
    LoginURL    string                                // default "/login"
    FlashTarget string                                // default "#flash"
    FlashSwap   string                                // default "innerHTML"
    IsAuthError func(error) bool                      // default: the two auth codes
    Page        func(http.ResponseWriter, *http.Request, error)
    Detail      func(error) string                      // default: SafeDetail
}

func ErrorHandler(cfg ErrorConfig) func(w http.ResponseWriter, r *http.Request, err error)
```

Branch order, first match wins:

1. HTMX request and auth error: `HX-Redirect: cfg.LoginURL` with the
   error's own status (401 or 403), no body. Both vendored runtimes honour
   the header on any status (D13); the evidence from `static/htmx.min.js`
   and `static/htmx4.min.js` is in the doc comment of `ErrorHandler`.
2. Any other HTMX request: status 200, `HX-Retarget: cfg.FlashTarget`,
   `HX-Reswap: cfg.FlashSwap`, body `text/plain` with the detail text. An
   error status would make htmx skip the swap, so the flash rides the success
   path.
3. Browser: `cfg.Page(w, r, err)` when set, so the app keeps its styled page
   and the real status. A nil `Page` gets `http.Error` with
   the detail text and `ErrorStatus(err)`.

Before it answers, the handler removes every `Hx-*` response header. A
handler announces its triggers and its URL change before `Render` writes the
body; when the render fails they would describe an event that did not happen,
so the error answer carries only what the contract sets (added 2026-12-05).

The auth family is caller-supplied so the root stays free of httputil: a nil
`IsAuthError` means the package function `IsAuthError`, which walks the whole
unwrap chain (joined errors included) and answers true when any link carries
the code `unauthorized` or `forbidden` (constants `CodeUnauthorized`,
`CodeForbidden`, the cross-module convention cqrs-htmx and usermgmt share).
cqrs-htmx checks only the outermost coded error; a domain `unauthorized`
wrapped by an outer coded wrapper is missed there.

`ErrorStatus(err) int` maps an error to a status: the two auth codes to 401
and 403, otherwise `errorfamily.HTTPStatus`, nil to 500.
The detail text is `cfg.Detail`, or `SafeDetail` when it is nil. `SafeDetail`
answers, in order: a nil error with the Orchestration default message; a
status below 500 with the error's own message, without the `[family:code]`
prefix go-error-family puts in front of it (the prefix is for logs, the
message describes the caller's input); a failed render, the outermost code
`htmx_render_failed`, with `The page could not be displayed. Reload the
page.`; any other server fault with the family's public default message, so a
5xx never echoes internals (D14). `Detail` exists to choose the wording per
error code, or per language.

`Refresh(w http.ResponseWriter, on bool)` writes `HX-Refresh: true` or
`false`. Refresh beats redirect when an expired session should keep its URL:
the reload lands on the same page and the auth middleware renders the login
page with the original address (the dnsblockd answer, 401 plus `HX-Refresh`).

## Decisions added while executing (not in the plan's list)

| ID  | Decision                                                                                                         | Why                                                                                                                                                                                                                                                                                                                                                          |
| --- | ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| D8  | `ScriptHandlerWith(js []byte)` drops the cqrs-htmx `version` argument                                            | the ETag is the content hash, so a version argument nothing reads would be a lie (the go-datastar shape)                                                                                                                                                                                                                                                     |
| D9  | Conditional GET uses `http.ServeContent` over a `bytes.Reader`                                                   | stdlib only (no go-etag), full `If-None-Match` semantics: lists, `*`, weak tags; GET and HEAD only, else 405                                                                                                                                                                                                                                                 |
| D10 | Render selection is `LoadScopeFor(r) == ScopeFragment`                                                           | `RenderPartial` answers true for a boosted navigation (cqrs-htmx/htmx/htmx.go:86-88)                                                                                                                                                                                                                                                                         |
| D11 | The render failure is a go-error-family Corruption, code `htmx_render_failed`                                    | a server fault; maps to 500; erraudit enforces go-error-family in CI                                                                                                                                                                                                                                                                                         |
| D12 | Release tags are lockstep per module, not one flat tag                                                           | a submodule resolves only from its own prefixed tag (go-datastar release checklist section 3)                                                                                                                                                                                                                                                                |
| D13 | The auth redirect keeps the error's own status (401 or 403)                                                      | htmx 2.0.11 and 4.0.1 act on `HX-Redirect` before the swap decision, so a fixed 303 adds nothing                                                                                                                                                                                                                                                             |
| D14 | A failed render has its own public sentence; a client fault shows its message without the `[family:code]` prefix | the Corruption default ("Data appears to be corrupted. This requires manual intervention.") is operator language and leaves a reader nothing to do; the prefix is for logs (2026-12-04)                                                                                                                                                                      |
| D15 | Release model: relative `replace` directives in `go.mod` on top of real versions, three tags on one commit       | the go-release and go-modularize skills forbid replaces in a published `go.mod`; go-datastar's published `v0.7.0` carries them and consumers resolve; a replace keeps every gate green before and after a release. Its one poison, a placeholder or pseudo-version in a sibling require, fails `module_boundary_test.go` since 2026-12-04                    |
| D16 | `ScriptTagVersioned4(path)` is the versioned script tag of the htmx 4 runtime; its query carries `HTMX4Version`  | D4 makes the versioned tag the documented way to mount a runtime, and `ScriptTagVersioned` carries the htmx 2 version. An htmx 4 page mounted through `ScriptTagVersioned` would put the htmx 2 version into the URL, so an upgrade of the htmx 4 runtime would not change the URL and a returning browser could keep the old runtime for a day (2026-12-04) |
