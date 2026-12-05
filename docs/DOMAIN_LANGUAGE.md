# Domain Language: go-htmx

The ubiquitous language for the go-htmx protocol library. When a term appears
in code, it means exactly what it means here, no more, no less. Ported names
are identical to `cqrs-htmx/v4/htmx` so migration is an import-path change
(plan section 3, preamble).

## Request Side

### HTMX request

An HTTP request whose headers mark it as driven by htmx. The typed value is
`Request`; `ParseRequest(r)` parses one, `IsRequest(r)` answers the yes/no
question (ported from `cqrs-htmx/htmx/htmx.go:69,91,149`).

### Boosted

An HTMX request under `hx-boost`, turned into a full navigation, so `Render`
answers it with the page; `RenderPartial(r)` alone is NOT the render rule
because it returns true for a boosted request (design doc, D6 section).

### History restore

An HTMX request that restores a visited URL from browser history; it gets the
page like a boosted navigation (design doc, D6 section). The test kit builds
one with `WithHistoryRestore` (plan T13.2).

## Render Seam

### Page

The full document. `Render(w, r, page, fragment Renderer, opts ...RenderOption)`
writes it for a plain browser request, a boosted navigation, or a history
restore, buffered so a failed render writes nothing at all and comes back as
an error coded `htmx_render_failed` for the handler to answer (design doc, D6).

### Fragment

The partial HTML a targeted HTMX request swaps into one element. `Render`
renders the fragment exactly when `LoadScopeFor(r) == ScopeFragment` (design
doc, D6 and D10); a fragment keeps a 2xx status, htmx does not swap an error.

### Load scope

Which rendering a request asks for: `LoadScope` with `ScopePage` and
`ScopeFragment`, derived by `LoadScopeFor(r)` (plan T08.3; ported from
`cqrs-htmx/views.go:425`).

## Response Vocabulary

### Swap strategy

How a fragment replaces the target element; the type is `SwapStrategy`
(ported from `cqrs-htmx/htmx/htmx.go:42`). One definition lives here; the
fleet had four (README, "Why it exists").

### Out-of-band

A swap targeting an element other than the request's own target;
`OOB(id string, fragment Renderer, swap ...SwapStrategy) Renderer` and
`OOBHTML(id, html string, swap ...SwapStrategy) string` wrap content in
`<div id="..." hx-swap-oob="...">`, default swap `true`, id escaped (D6).

### Trigger

A client-side event the response asks the browser to fire, in the
`HX-Trigger` headers; `Response.Trigger(event)` and
`Response.TriggerWithDetail(name, detail)` build them (`cqrs-htmx/response.go:109,134`).

### Notification

A toast delivered as a trigger: `NotificationLevel` (success, error, warning,
info) and the `ToastDetail` payload, default event `showMessage` (plan T06.2;
ported from `cqrs-htmx/notify.go:10,16`).

### Flash

The page region that shows the detail of a failed HTMX request;
`ErrorConfig.FlashTarget` (default `#flash`) names it, `FlashSwap` (default
`innerHTML`) says how it swaps (design doc, D7 section).

### Detail

The text a reader sees for an error: the body of the flash and, when
`ErrorConfig.Page` is nil, of the browser response. `SafeDetail(err)` is the
default rule, the error's own message for a client fault and a public
sentence for a server fault (`The page could not be displayed. Reload the
page.` for a failed render); `ErrorConfig.Detail` replaces the wording, per
error code or per language (design doc, D7 and D14).

## Error Contract

### Auth error

An error in the authentication family; `ErrorConfig.IsAuthError` detects one,
the default `IsAuthError` walking the unwrap chain for `unauthorized` and
`forbidden` (design doc, D7). HTMX auth errors redirect to `LoginURL` (ADR 0005).

### Redirect guard

`SafeRedirectPath(raw string) (string, bool)`, the single decision point for
same-origin redirect targets; `Redirect` and `Response.Redirect` both call it
(ADR 0004, design doc D5).

## Runtime

### Runtime

The embedded htmx JavaScript and its serving path: `static.HTMX()` returns the
default bundle (`static/static.go`), the root's `ScriptHandler` serves it over
HTTP, `ScriptTagVersioned(path)` is the documented mount (design doc D4).

### Extension

An htmx extension shipped next to the runtime: `ExtSSE` (Server-Sent Events)
and `ExtIdiomorph` (idiomorph morphing swap), ported from
`cqrs-htmx/htmx/extensions.go:32,36`, served by the extension handlers.

## Modules

### static, root, htmxtest

The three modules of the DAG `static -> root -> htmxtest` (ADR 0002):
`static` embeds the runtime with zero requires, the root is the protocol
package `htmx`, `htmxtest` is the consumer test kit, enforced by
`module_boundary_test.go`.

### Release version

The one version all three modules of a release share. Each `go.mod` names its
siblings at that version, next to a relative `replace` that keeps the
repository's own builds local; a consumer resolves the version from the module
proxy and never sees the `replace` (ADR 0002, design doc D12 and D15).

## Say this, not that

| Say                    | Not        | Why                                                                                                                                                                                                         |
| ---------------------- | ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| fragment               | partial    | `RenderPartial` keeps only its Go name, ported verbatim from cqrs-htmx (plan T05, design doc D6).                                                                                                           |
| swap strategy          | swap style | templ-components spells it `SwapStyle` until its v2 repointing to `htmx.SwapStrategy` (plan B7).                                                                                                            |
| page, fragment, target | region     | "region" is not a go-htmx term; it names a fragment of an application's own view set. The README uses the word only for markup owned by templ-components/htmx ("loading, toasts, confirm, polled regions"). |
| runtime                | script     | The embedded bundle and its API (`static.HTMX()`, `ScriptHandler`) are the runtime (README, "What you get").                                                                                                |
