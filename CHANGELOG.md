# Changelog

All notable changes to this project are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com), versions follow
[SemVer](https://semver.org).

## [Unreleased]

## [0.1.0] - 2026-12-03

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
- Render seam: `Renderer`, `Render`, `WithStatus`, `WithErrorHandler`, `OOB`,
  `OOBHTML`, `CodeRenderFailed`.
- Error contract: `ErrorConfig`, `ErrorHandler`, `IsAuthError`,
  `ErrorStatus`, `SafeDetail`, `Refresh`, `CodeUnauthorized`,
  `CodeForbidden`.
- Assets: `ScriptHandler`, `ScriptHandler4`, `ScriptHandlerWith`,
  `ScriptTag`, `ScriptTagVersioned`, `CDNBaseURL`, `CDNScriptTag`, `Version`,
  `HTMX4Version`, `ExtensionHandler`, `ExtensionsHandler`, `ExtensionVersion`,
  `ExtensionNames`, `ExtensionCDNScriptTag`, `ExtSSE`, `ExtIdiomorph`,
  `AssetETag`, `ServeAsset`, `AssetFromFS`.
- Test kit `htmxtest`: request factories, render to string, header
  assertions.

### Added (static, `github.com/larsartmann/go-htmx/static`)

- `htmx.min.js` 2.0.11, `htmx4.min.js` 4.0.1, `ext/sse.min.js` 2.2.4,
  `ext/idiomorph.min.js` 0.8.0, embedded, with version constants, accessor
  functions and sha256 pins in the tests.

### Changed against `cqrs-htmx/v4/htmx`

- Cache headers of every asset handler: content-hash ETag and
  `public, max-age=86400` instead of a year of `immutable`.
- `ScriptHandlerWith` takes only the JavaScript. `AssetETag` takes only the
  data.
- Asset handlers answer GET and HEAD only, 405 with `Allow` otherwise.
- One redirect guard, `SafeRedirectPath`: the query string is kept and
  backslashes are rejected.
- `IsAuthError` walks the whole error chain.
- `CSRFToken` and `ExtCQRSQuery` are not ported.
