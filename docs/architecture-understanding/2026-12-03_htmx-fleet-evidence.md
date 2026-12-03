# HTMX/templ abstraction inventory: evidence ledger (2026-12-03)

Raw evidence behind the candidate brief
[`2026-12-03_12-15_htmx-centralization-deepening.html`](./2026-12-03_12-15_htmx-centralization-deepening.html).
Snapshot, write-once; amendments are dated at the bottom. Every `file:line` was
read from the working tree at scan time. Paths are relative to `/home/lars/projects/`.

## 1. Scope and method

- **Question:** which HTMX-in-Go and templ abstractions are duplicated across
  the fleet and worth centralizing in `go-htmx`.
- **In scope:** every project in `meta list --sort-by importance --tags app`
  that has `.templ` files (34 apps; `crm` counted once, its four
  `crm-stage-*` worktrees are byte-identical for the reusable layer), plus the
  four named libraries: `templ-components`, `cqrs-htmx`, `go-appkit`,
  `go-service-template`. `go-datastar` was read as the shape precedent only.
- **Method:** 13 read-only scanner passes (4 libraries, 9 app batches) returned
  `file:line` inventories under one 18-category protocol (R request detection,
  S response vocabulary, D redirect, P partial render, F forms, A assets,
  E SSE, T templ templates for HTMX, N trigger names, U URL state, X error
  handling, C CSP nonce, Q tests, V view model, O other). The lead re-ran every
  fleet-wide count in section 2 by grep and spot-opened each `file:line` that a
  card cites.
- **Not scanned:** the 17 templ-using repos outside the `app` tag (InboxClean,
  browser-history, DiscordSync, Zlota44, CreditReformBilanzampel, bank-sync,
  plugmarket, sperrmuell-direct, go-website-template, website-template,
  business-networking, company-master-data, Code-To-CV-Agent, bimi-lens,
  german-business-contract-automation, go-credentials-store, index) and the
  `cqrs-htmx` product modules (`adminui`, `dashboardui`, `loginpage`,
  `usermgmt`) beyond their HTMX-facing helpers.

## 2. Fleet-wide counts (reproducible)

Counted over the 34 app directories, non-test, non-generated Go and templ
sources, excluding `vendor/`, `node_modules/`, `testdata/`.

| # | Signal | Repos | Value |
| - | ------ | ----- | ----- |
| 1 | App defines a render helper that takes `templ.Component` | 21 | `media-atlas`, `nsfw-classifier`, `Rolls-Royce-mtuGoHelpCenter-golang`, `go-taskqueue`, `audiblesync`, `dynamic-markdown-site`, `CV`, `PapDashboard`, `GmbH`, `dnsblockd`, `desire-secrets`, `ChastityAPI`, `journal`, `crm`, `webphone`, `crush-daily`, `summit-planner`, `pbx-lens`, `accountability-system`, `darknet-monitor`, `Cyberdom`; five more under another type (`testing`, `overview`, `storbi`, `Kernovia`, `standard-bug-tracking-schema`) |
| 2 | App reads `Hx-Request` by hand in Go | 10 | `standard-bug-tracking-schema`, `Rolls-Royce-mtuGoHelpCenter-golang`, `testing`, `desire-secrets`, `ChastityAPI`, `webphone`, `storbi`, `crush-daily`, `pbx-lens`, `accountability-system` |
| 3 | App writes an `HX-*` response header by hand | 8 | `standard-bug-tracking-schema`, `audiblesync`, `dnsblockd`, `testing`, `desire-secrets`, `ChastityAPI`, `webphone`, `storbi` |
| 4 | App ships its own `htmx:responseError` listener | 10 | `standard-bug-tracking-schema`, `Rolls-Royce-mtuGoHelpCenter-golang`, `CV`, `PapDashboard`, `testing`, `overview`, `desire-secrets`, `ChastityAPI`, `webphone`, `ksef-sandbox` (`media-atlas` carries one only inside its Go `vendor/` copy, not counted) |
| 5 | App hand-builds `<meta name="htmx-config">` | 5 | `nsfw-classifier`, `ChastityAPI`, `journal`, `webphone`, `summit-planner` |
| 6 | App injects CSRF through `htmx:configRequest` | 5 | `standard-bug-tracking-schema`, `CV`, `testing`, `overview`, `desire-secrets` |
| 7 | App defines its own nonce generator | 8 | `media-atlas`, `Rolls-Royce-mtuGoHelpCenter-golang`, `go-taskqueue`, `CV`, `PapDashboard`, `GmbH`, `dnsblockd`, `desire-secrets`; three more copy the bridge (`crm`, `crush-daily`, `file-and-image-renamer`) |
| 8 | App vendors `htmx.min.js` itself | 12 | 5 versions, see section 4.4 |
| 9 | Apps using `hx-ext="sse"` / `hx-sse` / `hx-swap-oob` / `every Ns` polling | 8 / 9 / 6 / 6 | |
| 10 | Apps writing `text/event-stream` / importing `go-sse` | 12 / 15 | five hand-roll SSE without go-sse: `Rolls-Royce-mtuGoHelpCenter-golang`, `dynamic-markdown-site`, `desire-secrets`, `ChastityAPI`, `Kernovia` |
| 11 | Apps hand-writing an HTMX request factory in tests (`Header.Set("Hx-Request", "true")`) | 11 | `standard-bug-tracking-schema`, `quotaboard`, `Rolls-Royce-mtuGoHelpCenter-golang`, `audiblesync`, `dnsblockd`, `testing`, `overview`, `desire-secrets`, `KeyHolderAI`, `crush-daily`, `pbx-lens` |
| 12 | Apps with a private test-side render helper (`renderComponent(t, c) string` and kin) | 12 | `crm`, `webphone`, `media-atlas`, `Rolls-Royce-mtuGoHelpCenter-golang`, `PapDashboard`, `ChastityAPI` (2 copies), `dnsblockd`, `nsfw-classifier`, `CV`, `standard-bug-tracking-schema`, `quotaboard` (inline, about 12 sites), `journal` |
| 13 | Distinct htmx runtime versions in scope | 8 | 1.9.10, 1.9.12, 2.0.3, 2.0.4, 2.0.7, 2.0.10, 2.0.11, 4.0.1 |
| 14 | Apps defining their own CSRF middleware function | 10 | `accountability-system`, `audiblesync`, `ChastityAPI`, `CV`, `desire-secrets`, `dnsblockd`, `pbx-lens`, `standard-bug-tracking-schema`, `storbi`, `testing` (some wrap httputil) |
| 15 | Apps defining a page-shell template (`templ Layout|Base|Page|Shell`) | 21 | some wrap `templ-components/layout`, others are hand-rolled |

`hx-*` attribute literals across the 34 apps' templ sources (top 10):
`hx-target` 241, `hx-swap` 229, `hx-get` 160, `hx-post` 149, `hx-trigger` 105,
`hx-push-url` 42, `hx-include` 40, `hx-indicator` 33, `hx-vals` 31,
`hx-confirm` 30. DataStar attributes in the same corpus: `data-on` 47,
`data-show` 26, `data-text` 23.

## 3. Where HTMX knowledge lives today

| Home | What it owns | What it lacks | Notes |
| ---- | ------------ | ------------- | ----- |
| `cqrs-htmx/v4/htmx` | Header constants (`htmx/htmx.go:11-32`), `SwapStrategy` (`:42`), `Request` + `ParseRequest`/`FromContext` (`:69-111`), `IsRequest`/`IsBoosted`/`IsHistoryRestore`/`RenderPartial`/`Target`/`Trigger`/`Prompt`/`CurrentURL` (`:149-204`), runtime + extension handlers (`serve.go:15-50`, `extensions.go:74-182`) | Any templ awareness; a public home for `internal/hx.ServeJS` | Only non-stdlib import is `internal/hx`. Documented as "a self-contained concern with no dependency on the CQRS handler machinery" (`htmx_reexport.go:7-9`) |
| `cqrs-htmx/v4` (root) | `Response` builder (`response.go:22-134`), `HTMXRedirect`/`SafeRedirectPath` (`redirect.go:14,36`), `RenderTemplComponent`/`OOBHTML`/`OOBTempl` (`partial.go:28,55,81`), `Views`/`Page`/`Region`/`OOB` (`views.go:46-143`), `Notify*` (`notify.go:30-84`), `MethodOverrideMiddleware` (`method_override.go:50`), `httperr.FlashErrorHandler` (`httperr/errors.go:488`) | Importable without the CQRS closure | Everything returning `HandlerOption` needs the unexported `handlerConfig` |
| `templ-components/htmx` | `SwapStyle` (`helpers.templ:6`), `ConfirmDelete` (`:53`), `SwapOOB` (`:89`), `CSRFToken` (`:112`), loading templates (`loading.templ:16-52`), `PolledRegion` (`polled_region.templ:88`), `GlobalErrorHandling` (`error_handling.templ:50`), `ViewTransitions` | The runtime, any `HX-*` writer, any `htmx-config` meta | Markup only; depends on `utils` |
| `templ-components/utils/wire` | `Action` attribute builder (`wire.go:143-287`), `HeaderHXRequest` (`wire.go:23`), `IsHTMX`/`IsDatastar` (`handler.go:75-83`), `PatchMode` (`handler.go:9`), `DecodeForm[T]` (`form.go:30`) | HTMX-only features (ADR-0036 keeps them out) | Leaf module by decision; cannot import `htmx` (ADR-0038) |
| `templ-components/layout` | Embedded runtime 2.0.11 inline (`embed.go:14`), CDN + SRI opt-in (`sri.go:8-25`), `HTMXSelfHost`/`HTMXNone` (`embed.go:30,39`) | `htmx-config` meta, extension bytes | Sits in the root module, not in `htmx` |
| `templ-components/errorpage` | `ErrorHandler`/`WriteError`/`WriteNotFound404` (`handler.go:67-224`) | Any `HX-*` branch | Doc-only mention at `handler.go:34-35` |
| `go-appkit` | `httpx` (JSON `ResultHandler`, `Conditional`, `Negotiate`, `WriteError`), `errorpages`, `realtime`, nonce primitives in `security` | Every HTMX category: no `Hx-*` identifier anywhere in non-test code | Posture: "no DI/templ/cron/WebSocket/storage-engine in core" (`AGENTS.md:39`) |
| Apps | `htmx-config` meta, CSRF injection, `responseError` listener, render helpers, nonce bridge, URL list state, test helpers | | See sections 4 and 5 |

## 4. Candidate evidence

### 4.1 C1: one HTMX protocol vocabulary

| Fact | Locations |
| ---- | --------- |
| Swap enum defined four times | `cqrs-htmx/htmx/htmx.go:42` (`SwapStrategy`), `templ-components/htmx/helpers.templ:6` (`SwapStyle`), `templ-components/utils/wire/handler.go:9` (`PatchMode`), `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:34` (`SwapStrategy`) |
| Request header constant defined three times | `cqrs-htmx/htmx/htmx.go:11`, `templ-components/utils/wire/wire.go:23`, `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:17`; raw literals at `dnsblockd/internal/server/admin/admin.go:36`, `cqrs-htmx/adminui/handler_import.go:180` |
| Full response-header constant set copied | `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:16-28` mirrors `cqrs-htmx/htmx/htmx.go:19-32` |
| Response builder copied, never called | `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:55-275` (`HTMXResponse`, 0 external call sites) vs `cqrs-htmx/response.go:22` |
| `IsHTMXRequest` one-liner, home-grown | `standard-bug-tracking-schema/internal/webapp/handlers/response.go:568`, `dnsblockd/internal/server/admin/admin.go:45`, `testing/internal/errors/types.go:281` and `testing/internal/handlers/error_pages.go:26` (two copies, plus five inline in `web_handler.go:44,90`, `analytics_handler.go:48,142,212`), `desire-secrets/internal/handlers/shared_utils.go:296`, `storbi/internal/ui/respond.go:39`; raw `Header.Get("Hx-Request") == "true"` six times in `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/handler.go:174,350,397` and `assistant.go:220,322,340`; two spellings in one repo at `crush-daily/internal/server/errors.go:90` (`!= ""`) and `insight_judge.go:47` (`== "true"`) |
| HTMX-aware redirect, home-grown | `storbi/internal/ui/respond.go:45` (`goTo`, 50 call sites), `desire-secrets/internal/middleware/auth.go:113`, `ChastityAPI/internal/dashboard/auth_handler.go:186`, `dnsblockd/internal/server/admin/admin.go:60` (401 + `HX-Refresh`), `testing/internal/errors/types.go:285` (403 + `Hx-Redirect`) |
| Trigger merge implemented three times inside one repo | `cqrs-htmx/response.go:338-387`, `cqrs-htmx/adminui/render.go:48-64`, `cqrs-htmx/dashboardui/render.go:45-61`; a fourth in `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:292-321` |
| Documented avoidance because of the module closure | `dnsblockd/internal/server/admin/admin.go:120-125`: "requiring the root module dragged its whole private dependency closure (go-cqrs-lite v4 family, httputil, go-codec, go-etag, go-idempotency: 11 repos) into the hermetic flake for a helper this size" |
| Slim fork by design | `Kernovia/pkg/cqrshttp/handler.go:74`: "a slim alternative to importing cqrs-htmx: it does not pull in HTMX, templ, CSRF, or Casbin dependencies" |
| Per-app re-wrapper | `KeyHolderAI/httputil/adapter.go:17-38` wraps `cqrshtmx.NewResponse`, `IsHTMXRequest`, `RenderPartial` |
| Adoption of the existing package | `htmx.ScriptHandler()`/`HTMXScriptHandler()` mounted by 9 apps: `audiblesync/internal/web/server.go:142`, `crush-daily/internal/server/server.go:329`, `darknet-monitor/internal/dashboard/dashboard.go:163`, `journal/internal/server/server.go:207`, `overview/internal/server/server.go:185`, `PapDashboard/cmd/server/main.go:895`, `quotaboard/internal/dashboard/routes.go:207`, `timesheets/internal/server/routes.go:36`, `webphone/internal/server/server.go:707` |

### 4.2 C2: one render seam

Seven failure behaviours for "write a templ template to the response":

| Behaviour | Locations |
| --------- | --------- |
| Leaks the render error text | `GmbH/server/web/routes.go:90` |
| Generic text and a log line | `crm/internal/httpapi/helpers.go:82`, `journal/internal/server/handlers.go:20` (logs only, status stays 200), `crush-daily/internal/server/response_helpers.go:58`, `summit-planner/internal/server/server.go:262` (status parameter) |
| Buffer first, then status and headers | `pbx-lens/internal/web/render.go:23` (sets `Content-Length`, `no-cache`), `nsfw-classifier/internal/server/errors.go:150` (falls back to a styled 500), `overview/internal/server/handlers.go:117` |
| Renders into the error-page module | `darknet-monitor/internal/dashboard/dashboard.go:492` |
| Ignores the error | `desire-secrets/internal/handlers/shared_utils.go:300`, `Cyberdom/webui/handlers.go:264` |
| Delegates to `templ.Handler` | `ChastityAPI/internal/dashboard/templ_handler.go:71`, `Kernovia/presentation-server/internal/handlers/presentations.go:89` |
| Library path | `CV/internal/features/agent/handlers/console.go:262` |

More render helpers: `media-atlas/internal/cli/serve_ui.go:286`, `go-taskqueue/internal/webui/render.go:1355`, `audiblesync/internal/web/handlers.go:185,313`, `dynamic-markdown-site/internal/server/errors.go:64`, `CV/internal/features/ats/handlers/dashboard.go:78` and `pipeline/handlers/sse.go:145`, `PapDashboard/internal/fragments/fragments.go:338`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/admin.go:60` and `handler.go:459`, `testing/internal/handlers/helpers.go:16`, `storbi/internal/ui/respond.go:59`, `accountability-system/pkg/handlers/web_handler.go:235`, `webphone/internal/server/pages.go:187`.

Partial-vs-full branch, re-derived per app: `dnsblockd/internal/server/admin/admin.go:126` (local re-implementation), `testing/internal/handlers/web_handler.go:44,90` (inline), `overview/internal/server/handlers.go:277-300` (three-way), `standard-bug-tracking-schema/internal/webapp/handlers/response.go:645` (about 30 call sites) and `:580` (`ResponseAdaptive`), `webphone/internal/server/pages.go:106,169` (`renderShell`, `partial`), `desire-secrets/internal/handlers/shared_utils.go:305`, `GmbH/server/web/diagram.templ:79` (`hx-select` region carving), `quotaboard/internal/dashboard/routes.go:231` (partial-endpoint guard).

Out-of-band envelope with two defaults: `cqrs-htmx/partial.go:55,81` (default `hx-swap-oob="true"`, innerHTML) vs `templ-components/htmx/helpers.templ:89` (`SwapOOB`, default outerHTML). App spellings: `audiblesync/internal/web/templates.templ:738,776,822,830`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/articles.templ:324`, `nsfw-classifier/internal/server/views/stats_oob.templ:13`, `file-and-image-renamer/healthd/handlers_deadletter.go:57`.

Fragment rule rediscovered: fragments carry no scripts because their nonce cannot match the page CSP: `dnsblockd/internal/server/admin/admin.go:98-115` (strips `<script>` with a regex), `CV/internal/features/agent/handlers/console.go:270`.

### 4.3 C3: one error-and-feedback contract

"htmx does not swap error-status bodies" is rediscovered per app:

| App answer | Location |
| ---------- | -------- |
| 200 + `HX-Retarget: #flash` + flash template | `audiblesync/internal/web/handlers.go:248-251`, rule stated at `audiblesync/AGENTS.md:83-85` |
| 422 + `Hx-Retarget: #modal-content` re-render | `testing/internal/handlers/web_handler.go:286-288` |
| `responseHandling` config retargeting 4xx into `#wp-tab-error` | `webphone/internal/web/views/layout.templ:424` |
| 200 + out-of-band error toast | `file-and-image-renamer/healthd/handlers_deadletter.go:57`, rule at `file-and-image-renamer/AGENTS.md:75` |
| Always 200 with the re-rendered panel | `ChastityAPI/internal/dashboard/actions_handler.go:59-175`, rule at `ChastityAPI/AGENTS.md:160` |
| HTMX 200 fragment vs no-JS 400 + page | `storbi/internal/ui/respond.go:19-31`, rule at `storbi/AGENTS.md` gotcha 25 |
| Empty body with the real status | `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/assistant.go:339` |
| JSON error, client refetches | `nsfw-classifier/internal/server/room.go:431` |
| Library: 200 + `Hx-Retarget`/`Hx-Reswap` into `#flash` | `cqrs-htmx/httperr/errors.go:467-510` (`FlashErrorHandler`) |

Hand-written `htmx:responseError` listeners: `standard-bug-tracking-schema/internal/webapp/templates/htmx_error_handling.templ:512,664` (`HTMXGlobalErrorHandling` at `:255`), `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/pages.templ:64`, `CV/internal/ui/ats_dashboard_scripts.go:43` and `CV/assets/js/ateam_form.js:397`, `PapDashboard/internal/templates/static/dashboard.js:1921`, `testing/web/static/js/main.js:25`, `overview/internal/server/static/infinite-scroll.js:44`, `desire-secrets/web/static/js/app.js:13`, `ChastityAPI/internal/dashboard/templ/layout.templ:386`, `webphone/internal/web/assets/shell.js`, `ksef-sandbox/demo-poland/web/static/js/app.js`. The shared one: `templ-components/htmx/error_handling.templ:50`.

Server side has no HTMX branch: `templ-components/errorpage` (`handler.go:34-35`, doc only), `go-appkit/errorpages/doc.go:8-12` promises a JSON contract "that htmx GlobalErrorHandling turns into toasts" with no `Hx-*` code.

Toast vocabulary split: event `showMessage` with `{level, message}` at `cqrs-htmx/notify.go:3,10-27`, `showMessage` again at `webphone/internal/server/toast.go:20` (re-wrapped), `showNotification` with `{level, message, title}` at `standard-bug-tracking-schema/internal/webapp/handlers/response.go:676-699`, `adminui:toast` at `cqrs-htmx/adminui/render.go:58`, `dashboardui:toast` at `cqrs-htmx/dashboardui/render.go:60`.

### 4.4 C4: runtime and extensions from one place

| Channel | Apps and versions |
| ------- | ----------------- |
| App-vendored `htmx.min.js` (12 repos, 5 versions) | 1.9.10 `accountability-system/static/js/htmx.min.js`; 1.9.12 `testing/web/static/js/htmx.min.js`, `standard-bug-tracking-schema/cmd/webapp/static/htmx.min.js`; 2.0.3 `CV/assets/js/htmx.min.js`; 2.0.4 `storbi/public/htmx.min.js`, `ksef-sandbox/demo-poland/web/js/lib/htmx.min.js`; 2.0.10 `pbx-lens/internal/web/static/htmx.min.js`, `file-and-image-renamer/healthd/static/htmx.min.js`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/static/js/htmx.min.js`, `nsfw-classifier/internal/server/htmx.min.js`, `crm/web/static/htmx.min.js`, `ChastityAPI/assets/vendor/htmx.min.js` |
| CDN pin without SRI | 1.9.10 `Kernovia/web/templates/layout.templ:24` (+ CDN `sse.js`, `ws.js` at `realtime.templ:18-19`); 2.0.4 `standard-bug-tracking-schema/internal/webapp/templates/base_enhanced.templ:11-12` (+ `htmx-ext-sse@2.2.2`); 2.0.7 `desire-secrets/web/templates/layout.templ:11` |
| Library-embedded, served by handler | 2.0.11 `cqrs-htmx/htmx/embed.go:6` + `htmx4.min.js` 4.0.1 (`embed4.go:9`) + `extensions/sse.min.js` 2.2.4, `idiomorph-ext.min.js` 0.8.0 (`extensions.go:55-56`) |
| Library-embedded, inlined by the layout | 2.0.11 `templ-components/layout/static/htmx.min.js` (`embed.go:14`, pin `sri.go:20`): `GmbH`, `dnsblockd`, `summit-planner/internal/web/views/layout.templ:21` |
| Extension re-vendored | `journal/internal/server/assets/sse.min.js` (`embed.go:33`), `nsfw-classifier/internal/server/sse.js`, `ChastityAPI/assets/vendor/htmx-ext-sse.js` |
| Supply-chain gates, one per app | `testing/web/static/js/VENDORED.md` + `test/supply_chain_test.go:92`; `CV/assets/js/README.md` + `scripts/verify-vendored-htmx.sh`; `file-and-image-renamer` byte-equality test (`AGENTS.md:107`); `storbi/main.go:175` content-hashed URL |
| Two runtimes in one app | `CV`: vendored 2.0.3 and library 2.0.11 at `internal/routes/paths.go:127`; `standard-bug-tracking-schema`: vendored 1.9.12 and CDN 2.0.4 |

- `hx-ext="sse"` in 8 apps; `hx-sse`/`sse-connect` in 9; vanilla `new EventSource(...)` inline scripts in `standard-bug-tracking-schema`, `Rolls-Royce-mtuGoHelpCenter-golang`, `dynamic-markdown-site/templates/layout.templ:66`, `dnsblockd` (three pages), `PapDashboard/internal/templates/static/sse.js`.
- Stale pin with no watcher: `templ-components/TODO_LIST.md:554` (TODO 518: "2.0.11 had been out for four weeks before a consumer review found the stale pin").
- Precedent: `go-datastar/static/static.go:21` (`Version`, embedded bundle, zero deps), `go-datastar/script_handler.go:37,108` (`ScriptHandler`, `ScriptTagVersioned`).

### 4.5 C5: one page-head bootstrap

- `htmx-config` meta: `nsfw-classifier/internal/server/views/htmx_config.go:15` + `head.templ:21` (`inlineStyleNonce`), `ChastityAPI/internal/dashboard/templ/layout.templ:92` (`{"includeIndicatorStyles": false}`), `journal/internal/server/layout.templ:40,46` (same JSON, same CSP rationale), `webphone/internal/web/views/layout.templ:424` (`responseHandling`), `summit-planner/internal/web/views/layout.templ:49` (`responseHandling`).
- Ordering invariant pinned by a contract test: the meta must precede the script or htmx ignores it: `webphone/internal/server/contract_test.go:106`.
- CSP conflict rediscovered: htmx injects an inline indicator `<style>` unless told not to: `webphone/internal/server/server_test.go:607`, `ChastityAPI/internal/dashboard/templ/layout.templ:92`, `journal/internal/server/layout.templ:40`.
- CSRF delivery to htmx, three mechanisms: meta tag + `htmx:configRequest` (`standard-bug-tracking-schema/internal/webapp/templates/layout.templ:49`, `desire-secrets/web/static/js/app.js:5`, `testing/web/static/js/main.js:15`, `CV/internal/ui/components/layout/csrf_meta.templ:7`, `overview/internal/server/filter.templ:122`); inherited `hx-headers` (`ChastityAPI/internal/dashboard/templ/layout.templ:52`, `webphone/internal/web/views/layout.templ:437`); hidden input per form (`journal/internal/server/components.templ:45`, `dnsblockd` via `htmx.CSRFToken`).
- Header name spelled two ways: `X-CSRF-Token` (`CV/internal/server/middleware_chain.go`, `desire-secrets/internal/middleware/csrf.go`) and `X-Csrf-Token` (`dnsblockd/internal/middleware/csrf.go:13`, `standard-bug-tracking-schema/internal/webapp/middleware/csrf.go`).
- templ-components ships no `htmx-config` meta and its `Base` injects the runtime by default (`layout/base.templ:277-304`); `cqrs-htmx/docs/adr/0053-dashboardui-templ-components-divergences.md:22` records "`Base` auto-injects CDN htmx".

### 4.6 C6: one nonce, one context key

- Hand-rolled nonce middleware: `crm/internal/httpapi/csp.go:39`, `crush-daily/internal/server/csp.go:40`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/csp.go:17`, `go-taskqueue/internal/webui/webui.go:468-501`, `CV/platform/middleware/csp_nonce.go`, `GmbH/server/infrastructure/http/handlers/middleware.go:47-91`, `desire-secrets/internal/middleware/csp.go:22`, `dnsblockd/internal/middleware/security.go:19`, `PapDashboard/internal/middleware/csp.go:22`, `media-atlas`.
- The copy is documented: `crm/internal/httpapi/csp.go:19-20` "Middleware shape copied from crush-daily's internal/server/csp.go (itself the cqrs-htmx/httputil.Nonce pattern)".
- Bridge that exists only because two keys differ: `quotaboard/internal/dashboard/middleware.go:25` (`NonceBridge`, httputil key to templ-components key).
- Three context conventions for one value: `httputil.NonceFromRequest`, `templ-components/utils/context.go:12-28` (`ContextWithNonce`, `NonceFromContext`, `ResolveNonce`), templ's own `templ.WithNonce`/`templ.GetNonce` (used by `crm`). `utils.ScriptComponent` falls back across two of them (`utils/script.go:64-67`).
- Prop threading: `utils.ScriptAttrs(nonce)` does not read the context, so the nonce travels as a prop through every template (`quotaboard/AGENTS.md:88-89`, `overview/AGENTS.md`).
- Two implementations in one repo: `file-and-image-renamer/healthd/nonce_attrs.go:32` (body-stamping middleware) and `healthd/views/nonce_attrs.go:11`.

### 4.7 C7: URL-carried list state

Hand-rolled filter/sort/page builders: `overview/internal/server/view.go:625-1074` (`filterParams.toURLValues` at `:758`, `paginate` at `:1046`), `nsfw-classifier/internal/server/views/history_query.templ:22,95` (`boardQuery.href`), `go-taskqueue/internal/webui/render.go:139,861`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/handler.go` (cursor at about `:180`, `listPagination` at `:517`), `audiblesync/internal/web/helpers.go:95,181` (`hx-vals`), `crm/internal/httpapi/pagination.go:17-73` (`pageURLValues` at `:58`), `storbi/internal/ui/order_page_queries.go:19` and `order_components.templ:198`, `file-and-image-renamer/healthd/views/filters.go:17-183` (`PartialURL` at `:125`), `ChastityAPI/internal/dashboard/templ_handler.go:215,228`, `journal/internal/server/views.go:200`, `testing/internal/handlers/web_handler.go:426,440`, `dnsblockd/internal/pagination/pagination.go:107`, `standard-bug-tracking-schema/internal/webapp/handlers/query_params.go:5`, `quotaboard/internal/history/analyze.go:11-23`. Custom sentinel header: `overview/internal/server/view.go:1089` (`X-Infinite-Scroll`).

Existing neighbours: `templ-components/utils/wire` renders the attributes (`wire.go:287`); `cqrs-htmx/query_set.go:217` (`QuerySet[T]`) loads them. Nothing owns the state value between the two.

### 4.8 C8: test kit

- Private render helpers in tests: `crm/internal/httpapi/library_contract_test.go:18`, `webphone/internal/web/views/panels_test.go:29`, `media-atlas/internal/ui/ui_test.go:13`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/handler_test.go:197`, `PapDashboard/internal/templates/services_render_test.go:229`, `ChastityAPI/internal/dashboard/golden_html_test.go:18` and `templ/registry_pins_test.go:17`, `dnsblockd/internal/server/sidebar_test.go:15`, `nsfw-classifier/internal/server/views/card_test.go:15`, `CV/internal/ui/equivalence_test.go:28`.
- Already exported, barely adopted: `templ-components/utils/test_helpers.go:27-104` (`Render`, `RenderAll`, `AssertContains`, `AssertContainsClass`, production package, no `testing` import) and `utils/golden/golden.go:58-77`; one app uses them (`file-and-image-renamer`, 4 test files).
- HTMX request factories hand-written in 11 repos (count 11): e.g. `overview/internal/server/e2e_filters_test.go:277`, `desire-secrets/test/csrf_comprehensive_test.go:267`, `Rolls-Royce-mtuGoHelpCenter-golang/internal/web/htmx_test.go:21`, `quotaboard/internal/dashboard/headers_test.go:68`.
- Header assertions: `desire-secrets/test/test_helpers.go:467` (`ExpectHTMXRedirect`), `storbi/internal/ui/forms_test.go:61`.
- URL-drift guard written after a production bug: `KeyHolderAI/routes/templ_url_guard_test.go:20`.
- Neighbours: `go-datastar/datastartest`, `go-sse/ssetest`, `go-appkit/testkit/httptest.go:22` (GET only, no custom headers).

### 4.9 C9: SSE live regions (speculative)

- Client wiring hand-rolled: `standard-bug-tracking-schema/internal/webapp/templates/export_progress.templ:16-17`, `overview/internal/server/project_card.templ:13`, `ChastityAPI/internal/dashboard/templ/components.templ:233` (poll fallback), `journal/internal/server/exceptions.templ:46-59`.
- Server loops: 12 apps write `text/event-stream`, 15 import go-sse; `go-appkit/realtime/handler.go:79` and `cqrs-htmx/sse_broadcaster.go:35` already exist. This is go-sse and realtime territory, not go-htmx's.

### 4.10 C10: home of the templ-side HTMX templates (verdict: stays)

- `templ-components/htmx` surface: `helpers.templ:6-112`, `loading.templ:16-52`, `polled_region.templ:88`, `error_handling.templ:50`, `view_transitions.templ:12`.
- Imported from 26 repository directories by grep of non-generated Go (25 others plus templ-components itself): heaviest: `dnsblockd` (15 files), `cqrs-htmx` (10), `Cyberdom` (5), `pbx-lens`, `crush-daily`, `overview`, `CV`, `crm` family; the count includes templ repos outside the `app` tag (InboxClean, browser-history, DiscordSync, Zlota44, plugmarket, bank-sync, bimi-lens, index).
- Pulled in transitively and never used: `templ-components/display/card.templ:6` imports `htmx` for `SwapStyle`, so `go-service-template` and `media-atlas` carry the module graph-only.
- Decisions: ADR-0034 (module map), ADR-0036 (`wire` covers only the common subset), ADR-0038 (two swap enums coexist because `wire` is a leaf), ADR-0040 (extraction trigger-gated: unique dependency, consumer demand, or own pipeline), `cqrs-htmx` ADR-0053 (dashboardui hand-rolls its shell because `Base` injects the runtime).

## 5. Documented decisions that constrain the cut

| Decision | Quote | Consequence for go-htmx |
| -------- | ----- | ----------------------- |
| `cqrs-htmx` ADR-0062 direct imports only | `docs/adr/0062-direct-imports-only.md:46,51,53`: "A cross-package alias is never the supported API", "No new alias file, ever. A move ships with repointed consumers, not a shim", "Exactly one breaking window per major version. v5 is the only cut" | A move lands in the v5 window with consumers repointed in the same cut |
| `cqrs-htmx` ADR-0068 amendment 3 | `docs/adr/0068-props-seam-query-set-to-view-set.md:131`: "Revisit trigger: the v5 breaking window, when the WHOLE render family can move to one package" | The render family is parked until v5; go-htmx is a candidate for that one package |
| `cqrs-htmx` ADR-0001 | `docs/adr/0001-htmx-go-decision.md`: root "don't depend on `templ` directly (duck-typing), which is a feature" | A templ bridge must be an optional submodule, never the protocol package's dependency |
| `cqrs-htmx` modularization proposal | `docs/modularization/PROPOSAL.md:154`: "Extracting `htmx` as a standalone library for non-CQRS use cases" (revisit trigger) | This scan is that trigger firing |
| `cqrs-htmx` roadmap f26 | `ROADMAP.md:321`: "decide at v5 planning whether a dedicated asset-only install path ... is worth the fragmentation. Trigger: a third audit repeating the complaint, or a concrete adopter blocked by closure size" | `dnsblockd/internal/server/admin/admin.go:120-125` is the concrete adopter |
| `templ-components` ADR-0038 | `docs/adr/0038-common-subset-extensions.md:131-134`: "`utils/wire` is a leaf module and cannot import the htmx module's `SwapStyle`" | A leaf protocol module gives both a single enum to import (design question) |
| `templ-components` ADR-0040 | extraction "trigger-gated": unique dependency, consumer demand, or own pipeline | Moving markup out needs a trigger; none of the three applies to markup |
| `go-appkit` posture | `AGENTS.md:39`: "no DI/templ/cron/WebSocket/storage-engine in core"; `docs/planning/design-decisions.md:233`: "appkit never grows session/CSRF concerns" | go-htmx is a sibling library; appkit consumes, never hosts |
| Fleet finding | `go-appkit/docs/review/apps/2026-11-06_integration-burden-audit.md:84`: "Presets get adopted; parts catalogs don't." | Whatever lands must mount in one call |

## 6. Per-repo facts

| Repo (importance) | templ | Shared HTMX/templ libraries in go.mod | htmx runtime | `.templ` files |
| ----------------- | ----- | ------------------------------------- | ------------ | -------------- |
| webphone (80) | v0.3.1118 | cqrs-htmx/v4 (+htmx), templ-components/utils, go-sse, httputil | library 2.0.11 + sse, idiomorph | 16 |
| journal (75) | v0.3.1100 | cqrs-htmx/v4, templ-components, httputil | library 2.0.11 + re-vendored sse ext | 19 |
| timesheets (75) | v0.3.1118 | cqrs-htmx/v4, go-sse, httputil | library 2.0.11 + sse ext | 1 |
| Cyberdom (69) | v0.3.1100 | templ-components, go-sse | not determined by this pass | 4 |
| dnsblockd (65) | v0.3.1100 | templ-components (+htmx), go-appkit/security, go-sse | `layout.HTMXSelfHost` | 28 |
| GmbH (65) | v0.3.1070 | templ-components | `layout.HTMXSelfHost` | 3 |
| standard-bug-tracking-schema (63) | v0.3.1070 | go-sse only | vendored 1.9.12 + CDN 2.0.4 | 40 |
| quotaboard (63) | v0.3.1100 | cqrs-htmx/v4, templ-components (+htmx), go-appkit, httputil | library 2.0.11 | 3 |
| media-atlas (63) | v0.3.1100 | templ-components, go-appkit, httputil | none (`layout.HTMXNone`) | 3 |
| darknet-monitor (63) | v0.3.1118 | go-appkit, templ-components, go-sse, httputil | library 2.0.11 | 5 |
| go-taskqueue (63) | v0.3.1100 | templ-components, go-datastar/static, go-sse | none (custom JS) | 2 |
| dynamic-markdown-site (63) | v0.3.1100 | none | none | 1 |
| audiblesync (60) | v0.3.1118 | cqrs-htmx/v4, templ-components, go-sse | library 2.0.11 + sse ext | 1 |
| summit-planner (60) | v0.3.1118 | templ-components, go-appkit, go-datastar, go-sse, httputil | `layout.HTMXSelfHost` | 7 |
| crm (58) and 4 worktrees | v0.3.1118 | cqrs-htmx/v4 (health only), templ-components (+htmx), httputil | vendored 2.0.10 | 22 |
| nsfw-classifier (58) | v0.3.1100 | templ-components, go-sse, httputil | vendored 2.0.10 + sse.js | 37 |
| pbx-lens (58) | v0.3.1100 | templ-components, go-appkit, go-sse, httputil | vendored 2.0.10 | 7 |
| crush-daily (58) | v0.3.1100 | cqrs-htmx/v4, templ-components, go-datastar, go-sse | library 2.0.11 + sse ext | 8 |
| emeet-pixyd (58) | v0.3.1100 | starfederation/datastar-go (not go-datastar) | none (DataStar) | 1 |
| mr-sync (58) | v0.3.1100 | templ-components, go-sse, httputil | none (custom JS) | 8 |
| KeyHolderAI (30) | v0.3.1070 | cqrs-htmx/v4, templ-components (+htmx, datastar), go-datastar, go-sse | none (DataStar only) | 17 |
| CV (55) | v0.3.1100 | cqrs-htmx/v4 (+htmx), templ-components, go-sse, httputil | vendored 2.0.3 + library 2.0.11 | 50 |
| file-and-image-renamer (55) | v0.3.1100 | cqrs-htmx/v4, templ-components, go-datastar, go-sse | vendored 2.0.10 | 8 |
| overview (55) | v0.3.1100 | cqrs-htmx/v4, templ-components (+htmx), go-sse, httputil | library 2.0.11 + sse ext | 8 |
| PapDashboard (55) | v0.3.1100 | cqrs-htmx/v4, go-appkit, templ-components/icons | library 2.0.11 | 4 |
| Rolls-Royce-mtuGoHelpCenter-golang (55) | v0.3.1100 | templ-components (+htmx), go-appkit, httputil | vendored 2.0.10 | 6 |
| testing (55) | v0.3.1118 | cqrs-htmx/v4, httputil, go-sse | vendored 1.9.12 | 22 |
| storbi (52) | v0.3.1100 | httputil | vendored 2.0.4 | 14 |
| ksef-sandbox (40) | v0.3.1070 | httputil | vendored 2.0.4 + `htmx-ws.js` | 7 |
| nobletary (18) | v0.3.1020 | none | dead `/htmx.min.js` reference, no file | 12 |
| Kernovia (12) | v0.3.1070 | none | CDN 1.9.10 | 14 |
| accountability-system (0) | v0.3.1070 | go-sse, httputil | vendored 1.9.10 | 7 |
| ChastityAPI (0) | v0.3.1100 | templ-components, httputil | vendored 2.0.10 + sse ext, SRI | 19 |
| desire-secrets (0) | v0.3.1070 | none direct | CDN 2.0.7 | 20 |

Commits at scan time (short HEAD): templ-components `b43dbbb3`, cqrs-htmx `c86fd468`,
go-appkit `50be41c`, go-service-template `c77027e`, go-datastar `e445198`,
standard-bug-tracking-schema `26e48801`, quotaboard `0a80f68`, media-atlas `9907bf6`,
nsfw-classifier `b4ecd2ad`, Rolls-Royce-mtuGoHelpCenter-golang `91e7d88`,
go-taskqueue `3d35d354`, audiblesync `05f16aa`, dynamic-markdown-site `7fdd2ce`,
emeet-pixyd `196decb`, timesheets `2dc0b98`, CV `b09c2f2f`, PapDashboard `a85f4e8`,
GmbH `8f6813c`, dnsblockd `9eb20cb1`, testing `ba32028`, overview `192b2645`,
desire-secrets `e50d7d5`, ChastityAPI `d09a3d4`, journal `2a8b898`, crm `2d34ffe`,
webphone `466c55b3`, KeyHolderAI `6df8106b`, Kernovia `17134316`, storbi `53df1c0`,
nobletary `b33add46`, crush-daily `10af6cb`, file-and-image-renamer `af0395af`,
mr-sync `bbbe3e4`, summit-planner `3e5c18a`, ksef-sandbox `434ca9a`, pbx-lens `304a4ed`,
accountability-system `2c274ae`, darknet-monitor `5be7791`, Cyberdom `456420e`.

## 7. Not verified

- Scanner depth for `summit-planner`, `ksef-sandbox`, `pbx-lens`,
  `accountability-system`, `darknet-monitor`, `Cyberdom` was limited to the
  lead's greps (libraries, runtime channel, render helper, `htmx-config`,
  `hx-ext`) when this ledger was written; the dedicated scan is pending.
- Whether `templ-components` releases before v1.28.0 embed a runtime older
  than 2.0.11 was not checked (the module cache had no copies to read).
- The `go-service-template` dependency closure shows `templ-components/htmx`
  only as an indirect require; nothing in the template imports it.

## Amendments

- 2026-12-03: first issue.
