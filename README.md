# go-htmx

**The one home for HTMX on the Go server: request facts, the response builder, the render seam, the error contract and the embedded runtime, in a module that pulls in no framework.**

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-htmx.svg)](https://pkg.go.dev/github.com/larsartmann/go-htmx)
[![CI](https://github.com/LarsArtmann/go-htmx/actions/workflows/ci.yml/badge.svg)](https://github.com/LarsArtmann/go-htmx/actions/workflows/ci.yml)
[![coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2FLarsArtmann%2Fgo-htmx%2Fcoverage%2Fcoverage-badge.json&logo=go)](https://github.com/LarsArtmann/go-htmx/actions/workflows/coverage.yml)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Sibling of [`go-datastar`](https://github.com/LarsArtmann/go-datastar). Where `go-datastar` made DataStar patches first-class Go values, `go-htmx` makes the HTMX vocabulary first-class Go values so each application stops re-deriving them.

## Status

First cut, release `v0.1.0`. Three modules, the full protocol package of `cqrs-htmx/v4/htmx` moved out of the CQRS closure, a render seam, an error contract, the embedded runtime, a test kit. [FEATURES.md](FEATURES.md) has the inventory by status.

## Why it exists

38 repositories were scanned. The same HTMX knowledge is re-derived in each application:

| Duplicated today                                                           | Count |
| -------------------------------------------------------------------------- | ----- |
| Hand-rolled "render this template" helpers, 7 different failure behaviours | 26    |
| Applications reading `Hx-Request` by hand                                  | 10    |
| Applications shipping their own `htmx:responseError` listener              | 10    |
| Distinct htmx runtime versions in play (1.9.10 to 4.0.1)                   | 8     |
| Applications vendoring their own `htmx.min.js`                             | 12    |
| Definitions of the swap-style enum across libraries and apps               | 4     |

The evidence is in the [evidence ledger](docs/architecture-understanding/2026-12-03_htmx-fleet-evidence.md).

## Install

```bash
go get github.com/larsartmann/go-htmx
```

The root module is `github.com/larsartmann/go-htmx`, the vendored runtime is `github.com/larsartmann/go-htmx/static`, the test kit is `github.com/larsartmann/go-htmx/htmxtest`. They are released together under one version: `v0.1.0`, `static/v0.1.0` and `htmxtest/v0.1.0`, all on one commit. The `replace` directives in the repository's own `go.mod` files keep its modules pointing at each other for local builds; a consumer never sees them, so an application needs no `replace`. The test kit is its own module: `go get github.com/larsartmann/go-htmx/htmxtest`.

## Quick start

Mount the runtime with a versioned URL and the middleware once:

```go
mux := http.NewServeMux()
mux.Handle("GET /htmx.js", htmx.ScriptHandler())
mux.Handle("GET /items", htmx.Middleware(http.HandlerFunc(items)))
```

```html
<script src="/htmx.js?v=2.0.11"></script>
```

`htmx.ScriptTagVersioned("/htmx.js")` writes that tag for you; for htmx 4, mount `ScriptHandler4` under its own path and write its tag with `htmx.ScriptTagVersioned4("/htmx4.js")`. The handler answers conditional requests with a content-hash ETag and caches for 24 hours, so an upgrade reaches returning browsers through the new version in the URL.

Write one handler for the page and the fragment:

```go
var itemsError = htmx.ErrorHandler(htmx.ErrorConfig{Page: app.ErrorPage})

func items(w http.ResponseWriter, r *http.Request) {
	htmx.NewResponse(w, r).TriggerWithDetail("itemsLoaded", map[string]int{"count": 42}).Apply()

	if err := htmx.Render(w, r, ItemsPage(r), ItemsList(r)); err != nil {
		itemsError(w, r, err)

		return
	}
}
```

Set response headers before `Render` writes the body: a header set afterwards never leaves the server. The error handler is built once, where the routes are wired, not per request.

When the render fails, the error handler drops the `Hx-*` headers set before it, so a trigger or a URL change never rides an error response.

`Render` sends the fragment exactly when `htmx.LoadScopeFor(r) == htmx.ScopeFragment`. A boosted navigation, a history restore and a plain browser request get the page. The chosen renderer is buffered: a failed render writes nothing at all, not a header and not a status, and returns the error coded `htmx_render_failed`. The handler answers it with the error handler, in the one line above, and nothing else is ever written.

Answer errors one way:

The `itemsError` value above is the whole contract: `ErrorConfig{Page: app.ErrorPage}` wrapped in `ErrorHandler`.

An HTMX request with an auth error gets `Hx-Redirect` to `/login`. Any other HTMX request gets a 200 with `Hx-Retarget: #flash` and a body that is safe to show: the error's own message for a client fault, and for a server fault a public sentence, `The page could not be displayed. Reload the page.` for a failed render. A browser gets the app's error page with the real status. `ErrorConfig.Detail` replaces that wording, per error code or per language. The whole contract, with the reasons, is in [docs/design/render-and-error-contract.md](docs/design/render-and-error-contract.md).

Test it with the kit:

```go
r := htmxtest.Request(htmxtest.WithTarget("#items"))
rec := htmxtest.Record(http.HandlerFunc(items), r)

htmxtest.AssertBody(t, rec, `<ul id="items"><li>saved</li></ul>`)
htmxtest.AssertTrigger(t, rec, "itemsLoaded")
```

## What you get

| Responsibility     | Symbols                                                                                                                                                                                                                                                                                                                                               |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Request facts      | `Request`, `ParseRequest`, `Middleware`, `FromContext`, `IsRequest`, `IsBoosted`, `IsHistoryRestore`, `Target`, `Trigger`, `TriggerName`, `Prompt`, `CurrentURL`, `RenderPartial`, `LoadScopeFor`, `ScopePage`, `ScopeFragment`                                                                                                                       |
| QUERY fallback     | `MethodOverrideHeader`, `MethodQuery`, `MethodOverrideMiddleware`                                                                                                                                                                                                                                                                                     |
| Header names       | `HeaderRequest`, `HeaderBoosted`, `HeaderTarget`, `HeaderTrigger`, `HeaderRedirect`, `HeaderRefresh`, `HeaderRetarget`, `HeaderReswap`, ...                                                                                                                                                                                                           |
| Swap strategies    | `SwapStrategy`, `SwapInnerHTML`, `SwapOuterHTML`, `SwapBeforeBegin`, `SwapAfterBegin`, `SwapBeforeEnd`, `SwapAfterEnd`, `SwapDelete`, `SwapNone`                                                                                                                                                                                                      |
| Response builder   | `NewResponse`, `Response.Trigger`, `Response.TriggerWithDetail`, `Response.PushURL`, `Response.ReplaceURL`, `Response.Redirect`, `Response.Location`, `Response.Refresh`, `Response.Retarget`, `Response.Reswap`, `Response.Reselect`, `Response.Status`, `Response.JSON`, `Response.Apply`                                                           |
| Notifications      | `NotificationLevel`, `LevelInfo`, `LevelSuccess`, `LevelWarning`, `LevelError`, `ToastDetail`, `Response.NotifyInfo`, `Response.NotifySuccess`, `Response.NotifyWarning`, `Response.NotifyError`                                                                                                                                                      |
| Redirect guard     | `SafeRedirectPath`, `Redirect`                                                                                                                                                                                                                                                                                                                        |
| Render seam        | `Renderer`, `Render`, `RenderOption`, `WithStatus`, `OOB`, `OOBHTML`, `CodeRenderFailed`                                                                                                                                                                                                                                                              |
| Error contract     | `ErrorConfig`, `ErrorHandler`, `IsAuthError`, `ErrorStatus`, `SafeDetail`, `Refresh`, `CodeUnauthorized`, `CodeForbidden`                                                                                                                                                                                                                             |
| Runtime and assets | `ScriptHandler`, `ScriptHandler4`, `ScriptHandlerWith`, `ScriptTag`, `ScriptTagVersioned`, `ScriptTagVersioned4`, `CDNBaseURL`, `CDNScriptTag`, `Version`, `HTMX4Version`, `ExtensionHandler`, `ExtensionsHandler`, `ExtensionVersion`, `ExtensionNames`, `ExtensionCDNScriptTag`, `ExtSSE`, `ExtIdiomorph`, `AssetETag`, `ServeAsset`, `AssetFromFS` |

Every templ component satisfies `htmx.Renderer`.

## Module layout

| Module                                    | Path            | Depends on                  |
| ----------------------------------------- | --------------- | --------------------------- |
| `github.com/larsartmann/go-htmx/static`   | `static/`       | nothing                     |
| `github.com/larsartmann/go-htmx`          | repository root | `static`, `go-error-family` |
| `github.com/larsartmann/go-htmx/htmxtest` | `htmxtest/`     | the root, `go-error-family` |

The root never requires `templ`, `httputil` or `go-etag`. A test in `module_boundary_test.go` enforces the DAG, and it fails on a sibling require that does not name the release version, because a consumer resolves that version from the module proxy. Provenance and licenses of the vendored JavaScript are in [docs/static-js.md](docs/static-js.md).

## Migrating from `cqrs-htmx/v4/htmx`

| Change              | Detail                                                                                                                                             |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| Import path         | `github.com/larsartmann/cqrs-htmx/v4/htmx` becomes `github.com/larsartmann/go-htmx`                                                                |
| `ScriptHandlerWith` | takes only the JavaScript; the version argument is gone because the ETag is the content hash                                                       |
| `AssetETag`         | takes only the data                                                                                                                                |
| Cache headers       | `public, max-age=86400` with a content-hash ETag instead of a year of `immutable`                                                                  |
| Redirect guard      | one guard, `SafeRedirectPath`: keeps the query string, rejects backslashes                                                                         |
| Render selection    | `Render` uses `LoadScopeFor`; a boosted navigation gets the page                                                                                   |
| Errors              | `ErrorHandler`, `ErrorConfig`, `SafeDetail`, `ErrorStatus` move into the package; `IsAuthError` walks the whole error chain                        |
| Asset 405 and Range | a 405 carries `Allow: GET, HEAD` and a short body; `Range` requests are served (cqrs-htmx wrote a bare 405 and ignored `Range`)                    |
| Not ported          | `CSRFToken`, `ExtCQRSQuery`, `ContentTypeProblem`, the JSON error envelope keys; the handler options and the `Notify*` options stay in `cqrs-htmx` |

## What stays elsewhere

| Stays elsewhere                              | Where                                                    |
| -------------------------------------------- | -------------------------------------------------------- |
| Markup templates (loading, toasts, confirm): | `templ-components/htmx`                                  |
| The `hx-*` attribute builder and page shell  | `templ-components/utils/wire`, `templ-components/layout` |
| CSRF and nonce middleware                    | `httputil`                                               |
| SSE transport                                | `go-sse`, `go-appkit/realtime`                           |
| CQRS handler options                         | `cqrs-htmx` root                                         |
| Form binding and validation                  | `go-appkit/httpx`, `templ-components/forms`              |

## Documentation

The [docs index](docs/index.md) lists every document. Start with the [design record](docs/design/render-and-error-contract.md) and the [domain language](docs/DOMAIN_LANGUAGE.md); the [versions page](docs/version.md) explains the tags a consumer pins.

## Related

| Library                                                               | Role                                                                  |
| --------------------------------------------------------------------- | --------------------------------------------------------------------- |
| [`cqrs-htmx`](https://github.com/LarsArtmann/cqrs-htmx)               | Where this package came from; the domain layer for event-sourced apps |
| [`go-datastar`](https://github.com/LarsArtmann/go-datastar)           | The DataStar sibling and the shape this repository follows            |
| [`templ-components`](https://github.com/LarsArtmann/templ-components) | templ markup for HTMX and DataStar                                    |
| [`go-appkit`](https://github.com/LarsArtmann/go-appkit)               | The generic HTTP spine                                                |
| [`go-error-family`](https://github.com/LarsArtmann/go-error-family)   | The error types `Render` and `ErrorHandler` speak                     |

## License

MIT. The vendored JavaScript keeps its own licenses, recorded in `static/LICENSE`.
