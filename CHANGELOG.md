# Changelog

All notable changes to this project are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com), versions follow
[SemVer](https://semver.org).

## [Unreleased]

### Fixed

- `SafeRedirectPath`: the check for a leading slash and the check for a second slash or backslash read as one expression. Behaviour is unchanged; the two-step form raised CodeQL's `go/bad-redirect-check` alert on v0.1.0.


## [0.1.0] - 2026-12-06

First cut. Three modules on one commit, tagged `v0.1.0`,
`static/v0.1.0` and `htmxtest/v0.1.0`.

### Added (root, `github.com/larsartmann/go-htmx`)

- Request facts: `Request`, `ParseRequest`, `Middleware`, `FromContext`, the
  header constants, `IsRequest`, `IsBoosted`, `IsHistoryRestore`,
  `RenderPartial`, `Target`, `Trigger`, `TriggerName`, `Prompt`,
  `CurrentURL`.
- Load scope: `LoadScope`, `ScopePage`, `ScopeFragment`, `LoadScopeFor`.
- QUERY fallback: `MethodOverrideHeader`, `MethodQuery`,
  `MethodOverrideMiddleware`.
- Swap strategy enum: `SwapStrategy` and its eight constants.
- Response builder: `Response`, `NewResponse`, trigger methods with JSON
  detail merging, URL, redirect, refresh, retarget, reswap, reselect, status,
  body and JSON writers, `Apply`.
- Notifications: `NotificationLevel`, the level constants, `ToastDetail`,
  the `Notify*` methods.
- Redirect guard: `SafeRedirectPath`, `Redirect`.
- Render seam: `Renderer`, `Render`, `WithStatus`, `OOB`, `OOBHTML`,
  `CodeRenderFailed`. A failed render writes nothing at all and returns the
  error coded `htmx_render_failed`; the handler answers it with `ErrorHandler`.
- Error contract: `ErrorConfig`, `ErrorHandler`, `IsAuthError`,
  `ErrorStatus`, `SafeDetail`, `Refresh`, `CodeUnauthorized`,
  `CodeForbidden`. `ErrorConfig.Detail` chooses the text a reader sees; by
  default a client fault shows its own message and a failed render shows
  `The page could not be displayed. Reload the page.`. `ErrorHandler` removes
  every `Hx-*` response header set before the failure.
- Assets: `ScriptHandler`, `ScriptHandler4`, `ScriptHandlerWith`,
  `ScriptTag`, `ScriptTagVersioned`, `ScriptTagVersioned4`, `CDNBaseURL`, `CDNScriptTag`, `Version`,
  `HTMX4Version`, `ExtensionHandler`, `ExtensionsHandler`, `ExtensionVersion`,
  `ExtensionNames`, `ExtensionCDNScriptTag`, `ExtSSE`, `ExtIdiomorph`,
  `AssetETag`, `ServeAsset`, `AssetFromFS`.
- Test kit `htmxtest`: request factories, render to string, header
  assertions.

### Added (static, `github.com/larsartmann/go-htmx/static`)

- `htmx.min.js` 2.0.11, `htmx4.min.js` 4.0.1, `ext/sse.min.js` 2.2.4,
  `ext/idiomorph.min.js` 0.8.0, embedded, with version constants, accessor
  functions and sha256 pins in the tests.

### Added (test kit, `github.com/larsartmann/go-htmx/htmxtest`)

- Request factories: `Request`, `PageRequest` and the `With*` options.
- Render helpers: `StringRenderer`, `FailingRenderer`, `Render`,
  `MustRender`.
- `Serve(t, h, r)` and `Record(h, r)` run a handler and return the recorder.
- Header inspection: `TriggerNames`, `HasTrigger`, `TriggerDetail`, `HasOOB`,
  `HasScript`.
- Assertions: `AssertStatus`, `AssertBody`, `AssertHeader`, `AssertTrigger`,
  `AssertTriggerIn`, `AssertNoTrigger`, `AssertRedirect`, `AssertNoRedirect`,
  `AssertRefresh`, `AssertNoRefresh`, `AssertRetarget`, `AssertOOB`,
  `AssertNoScripts`, `AssertScope`.

### Changed against `cqrs-htmx/v4/htmx`

- Cache headers of every asset handler: content-hash ETag and
  `public, max-age=86400` instead of a year of `immutable`.
- `ScriptHandlerWith` takes only the JavaScript. `AssetETag` takes only the
  data.
- Asset handlers answer GET and HEAD only, 405 with `Allow` otherwise.
- Asset handlers serve `Range` requests (206, 416) through
  `http.ServeContent`.
- One redirect guard, `SafeRedirectPath`: the query string is kept and
  backslashes are rejected.
- `IsAuthError` walks the whole error chain.
- The flash shows a client fault as its own message, without the
  `[family:code]` prefix, and a server fault as a public sentence.
- `CSRFToken`, `ExtCQRSQuery`, `ContentTypeProblem`, the JSON error envelope
  keys and the `Notify*` handler options are not ported; they stay in
  `cqrs-htmx`.
- The CI and flake erraudit pin is v0.8.0: v0.3.0 predates
  `--enforce-go-error-family`.
