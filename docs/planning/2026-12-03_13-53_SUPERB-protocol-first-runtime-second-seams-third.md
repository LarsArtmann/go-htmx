# SUPERB plan: go-htmx — protocol first, runtime second, seams third

> STATUS: PLAN, not started. Created 2026-12-03 13:53 CET at HEAD `dbdfb5c`
> (auto-committed by the daemon; working tree holds only the amendments to the
> brief and ledger listed in §1).
> Inputs: the candidate brief
> [docs/architecture-understanding/2026-12-03_12-15_htmx-centralization-deepening.html](../architecture-understanding/2026-12-03_12-15_htmx-centralization-deepening.html),
> its evidence ledger
> [2026-12-03_htmx-fleet-evidence.md](../architecture-understanding/2026-12-03_htmx-fleet-evidence.md),
> [README.md](../../README.md), and this session's source reads (§0). Living
> backlog stays `TODO_LIST.md`; this file is the snapshot and the execution log
> (§10).
> Format: Markdown with a mermaid execution graph (§6), as requested.

## 0. Facts the plan rests on

Every claim was read in source or observed live on 2026-12-03.

1. **The protocol package is already deep and already self-contained.** The
   only non-stdlib import of `cqrs-htmx/htmx` is `internal/hx`
   (`htmx/serve.go:7`, `htmx/extensions.go:11`), used for one function,
   `ServeJS` (`internal/hx/immutable.go:79-102`). The first cut is a move, not
   a design.
2. **Today's runtime caching pins stale clients.** `ServeJS` sends
   `Cache-Control: public, max-age=31536000, immutable` with a version-keyed
   ETag at whatever stable path the app mounts. Nine apps mount it at a stable
   path (audiblesync, crush-daily, darknet-monitor, journal, overview,
   PapDashboard, quotaboard, timesheets, webphone; locations in ledger §4.1).
   After an upgrade a returning browser keeps the old runtime for a year.
3. **The sibling precedent solved that.** `go-datastar/script_handler.go:37-86`
   serves a content-hash ETag with `max-age=86400`, and `ScriptTagVersioned`
   (`:108`) is "the recommended JS-serving pattern" in its AGENTS.md.
4. **The templ-free root symbols exist and are free of CQRS coupling:**
   `Response` (`cqrs-htmx/response.go:22`), `HTMXRedirect` and
   `SafeRedirectPath` (`redirect.go:14,36`), `RenderTemplComponent`, `OOBHTML`,
   `OOBTempl` (`partial.go:28,55,81`), `MethodOverrideMiddleware`
   (`method_override.go:50`), `LoadScopeFor` (`views.go:425`), and the
   structural `TemplComponent` (`options_types.go:26-31`). Everything returning
   `HandlerOption` stays in cqrs-htmx (unexported `handlerConfig`).
5. **Two redirect guards coexist in cqrs-htmx:** `sanitizeRedirectURL`
   (`response.go:277-300`, scheme and depth checks) and a prefix-only
   `SafeRedirectPath` (`redirect.go:36-42`). The port unifies them.
6. **ADR-0062** (`docs/adr/0062-direct-imports-only.md:46,51,53`): "A
   cross-package alias is never the supported API", "No new alias file, ever. A
   move ships with repointed consumers, not a shim", "Exactly one breaking
   window per major version. v5 is the only cut".
7. **ADR-0068 amendment 3** (`docs/adr/0068-props-seam-query-set-to-view-set.md:131`)
   parks the render family in cqrs-htmx "until the v5 breaking window, when the
   WHOLE render family can move to one package".
8. **ADR-0001** keeps the cqrs-htmx root off `templ` (duck-typed component),
   "which is a feature".
9. **cqrs-htmx asked for this extraction twice.**
   `docs/modularization/PROPOSAL.md:154` lists "Extracting `htmx` as a
   standalone library for non-CQRS use cases" as a revisit trigger;
   `ROADMAP.md:321` (f26) holds an asset-only install path until "a concrete
   adopter blocked by closure size" appears.
10. **That adopter exists and wrote down why.**
    `dnsblockd/internal/server/admin/admin.go:120-125` re-implements
    `RenderTemplComponent` locally because the root module "dragged its whole
    private dependency closure (... 11 repos) into the hermetic flake for a
    helper this size".
11. **A full copy of the builder is stranded.**
    `standard-bug-tracking-schema/internal/webapp/handlers/htmx_response.go:55-275`
    has zero call sites outside its own file (grep over non-test Go).
12. **Fleet counts** (ledger §2, all re-run by grep): 26 render helpers in 7
    failure behaviours; 10 apps read `Hx-Request` by hand; 8 write `HX-*`
    headers by hand; 9 answers to "what does a 4xx swap to"; 10 hand-written
    `htmx:responseError` listeners; 12 apps vendor `htmx.min.js` in 5 versions;
    8 runtime versions in play; 16 URL list-state builders; 14 nonce bridges.
13. **The port carries no test debt.** `cqrs-htmx/htmx/suite_test.go` is
    already Ginkgo/Gomega, and how-to-golang bans testify (minimum 80 %
    coverage, Ginkgo/Gomega for BDD).
14. **go-datastar is the template to mirror:** one flat root package, module
    DAG `static → root → datastartest` (ADR 002), one flat tag per release
    covering every module (`v0.7.0`), workflows ci/coverage/nix/actionlint/
    codeql, a Renovate regex manager on the embedded bundle, a release
    checklist with stateful gates.
15. **No GitHub repo exists.** `gh repo view LarsArtmann/go-htmx` returns "Could
    not resolve to a Repository" (13:27 CET). Every push in this plan is
    blocked on O1.
16. **BuildFlow already manages this repo's `dprint.json` and `.gitignore`**
    (both appeared 2026-12-03 12:52; neither was authored by this session).
17. **Bytes and pins to copy:** sha256 for htmx 2.0.11 (52182 B), htmx 4.0.1
    (37448 B), sse 2.2.4 (2853 B), idiomorph 0.8.0 (11037 B) at
    `cqrs-htmx/htmx/asset_pins_test.go:33-51`.
18. **A fourth extension exists in the wild.**
    `accountability-system/internal/ui/templates/base.templ:19` uses
    `hx-ext="loading-states"`; no shared home ships it (backlog B10).

## 1. Errata (read before trusting the earlier documents)

| Where                                                               | Said                                                                                                          | Truth                                                                                                                                                                                                                                                                                  | Fixed                                                                                                                                                                                |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Ledger and brief, first issue                                       | 11 apps ship their own `htmx:responseError` listener                                                          | 10: the `media-atlas` hit is its Go `vendor/` copy                                                                                                                                                                                                                                     | ledger amendment 13:45; brief card 03                                                                                                                                                |
| Brief card 07                                                       | templ-components' exported test helper is unused                                                              | `file-and-image-renamer` uses it (4 test files)                                                                                                                                                                                                                                        | brief corrected in place before first publish                                                                                                                                        |
| Brief scope note                                                    | the six smallest apps were covered by greps only                                                              | their scan landed at 13:40                                                                                                                                                                                                                                                             | ledger §4 amended; brief counts moved to 9 laws, 16 builders, 14 bridges                                                                                                             |
| README                                                              | "Apps with a hand-rolled render helper: 26"                                                                   | holds: 21 by signature plus 5 under another type                                                                                                                                                                                                                                       | none                                                                                                                                                                                 |
| Fact 14, D1, T09.3, T13.9 (found 2026-12-03 during execution)       | one flat tag per release covers every module, "as go-datastar does"                                           | go-datastar cuts one annotated tag PER MODULE on the same commit (`v0.7.0`, `static/v0.7.0`, `datastartest/v0.7.0`, `broadcast/v0.7.0`; its `docs/release-checklist.md` section 3). A submodule resolves only from its own prefixed tag, so a flat tag cannot version `go-htmx/static` | lockstep per-module tags everywhere: `vX.Y.Z`, `static/vX.Y.Z`, `htmxtest/vX.Y.Z` on one commit; D1 carries a note, `docs/version.md` states the rule                                |
| T02.1 (2026-12-03)                                                  | copy `AUTHORS` from go-datastar                                                                               | go-datastar has no `AUTHORS` file; it has `CODE_OF_CONDUCT.md` and `SUPPORT.md`                                                                                                                                                                                                        | T02 copies what exists                                                                                                                                                               |
| T07.3 (2026-12-03)                                                  | `ScriptHandlerWith` is ported as is                                                                           | its `version` argument is dropped (the go-datastar shape, `ScriptHandlerWith(js)`): the ETag is the content hash, so a version argument that nothing reads would be a lie                                                                                                              | design doc, D8; migration table in the README                                                                                                                                        |
| Section 10, row `12-03 19:10 T09, T17, T18, T20` (found 2026-12-04) | "nix flake check, CI-flag erraudit, govulncheck, race tests green, each last run before the final lint edits" | "before the final lint edits" is no verdict on the final tree: that tree also carried sibling requires at a placeholder version, which would have broken every consumer `go get`                                                                                                       | every gate was re-run on the committed tree on 2026-12-05 (commit `efb3cb0`); `TestSiblingRequiresNameAReleaseVersion` and the require audits fail on a placeholder since 2026-12-04 |
| Section 8, rows T06 and T04/T07 (found 2026-12-05)                  | the command cell ends at `-run 'Response` and at `-run 'Script`                                               | a pipe inside the code span split the cells in the first format pass (commit `d6581a1`) and the rest of each command was lost; the commands are `go test . -race -count=1 -run 'Response\|Redirect'` and `go test ./static/... . -race -count=1 -run 'Script\|Extension\|Asset'`       | erratum only; the full-suite gate of T20 supersedes both commands                                                                                                                    |
| T14.2 (found 2026-12-06)                                            | "In dnsblockd: `go get github.com/larsartmann/go-htmx@v0.2.0`; the go.mod diff is one require line"           | "dnsblockd wires every larsartmann repository as a flake input pinned to a tag, then refreshes the vendor hash and runs `check-lockstep`; nothing there moves with `go get`. The release is v0.1.0; v0.2.0 is not cut."                                                                |                                                                                                                                                                                      |
| Section 10, row `12-05 19:30 T18, T20` (found 2026-12-06)           | "`nix flake check` green" on the tree of `efb3cb0`                                                            | "The `htmxtestVendorHash` in `efb3cb0` did not match its own tree: a fresh build of that commit reports the mismatch. A full `buildflow --fix` repaired it in `cc7f3f4`."                                                                                                              |                                                                                                                                                                                      |

## 2. What we should really do (the Pareto cut)

### 2.1 Value model

100 points across the deliverables, weighted by what an app author feels: one
import that works without a CQRS closure, one runtime version, one render call
that cannot half-write a page, one answer to the 4xx question, and a test kit
that makes all of it cheap to keep. Customer = the developer of the next HTMX
app and the maintainer of one of the 26 that hand-roll today.

| Rank      | ID  | Delivers                                                       | Value   | Effort                   | Value per hour |
| --------- | --- | -------------------------------------------------------------- | ------- | ------------------------ | -------------- |
| 1         | T05 | Protocol core ported verbatim, importable without the closure  | 14      | 70 min                   | 12.0           |
| 2         | T11 | Render seam: one call, one failure behaviour, page or fragment | 12      | 90 min                   | 8.0            |
| 3         | T06 | Response builder, one redirect guard, trigger merge            | 11      | 60 min                   | 11.0           |
| 4         | T04 | `static` module: runtime and extensions, one pin               | 8       | 60 min                   | 8.0            |
| 5         | T07 | Asset handlers, versioned script tag, honest caching           | 8       | 60 min                   | 8.0            |
| 6         | T12 | Error contract, server half                                    | 7       | 75 min                   | 5.6            |
| 7         | T13 | `htmxtest` kit, release v0.2.0                                 | 6       | 80 min                   | 4.5            |
| 8         | T09 | Docs, pins, release v0.1.0                                     | 5       | 60 min                   | 5.0            |
| 9         | T14 | dnsblockd moved onto go-htmx, the worked example               | 5       | 100 min                  | 3.0            |
| 10        | T08 | Middleware, method override, load scope                        | 3       | 30 min                   | 6.0            |
| 11        | T16 | cqrs-htmx frozen with a parity test                            | 3       | 60 min                   | 3.0            |
| 12        | T03 | BuildFlow, flake, CI                                           | 3       | 90 min                   | 2.0            |
| 13        | T10 | Design gate: D4 to D7 answered                                 | 2       | 30 min                   | 4.0            |
| 14        | T15 | Stranded builder deleted in sbts                               | 2       | 30 min                   | 4.0            |
| 15        | T01 | STACK.md                                                       | 2       | 40 min                   | 3.0            |
| 16        | T02 | Skeleton: go.work, three go.mod, boundary test                 | 2       | 45 min                   | 2.7            |
| 17        | T17 | ADRs and glossary                                              | 2       | 60 min                   | 2.0            |
| 18        | T20 | Verification tail                                              | 2       | 75 min                   | 1.6            |
| 19        | T21 | Renovate manager for the embedded runtime                      | 1       | 30 min                   | 2.0            |
| 20        | T19 | meta registration and fleet pointers                           | 1       | 30 min                   | 2.0            |
| 21        | T18 | AGENTS, TODO_LIST, ROADMAP, FEATURES                           | 1       | 40 min                   | 1.5            |
| **Total** |     |                                                                | **100** | **1215 min (20 h 15 m)** |                |

### 2.2 The tiers (cut by value; effort shares are the real ones, not the textbook's)

| Tier                     | Work packages                                    | Cumulative value | Effort   | Share of effort |
| ------------------------ | ------------------------------------------------ | ---------------- | -------- | --------------- |
| **The 1% → 51%**         | T05, T11, T06, T04, T07                          | 53               | 340 min  | 28 %            |
| **The 4% → 64%**         | + T12, T13                                       | 66               | 495 min  | 41 %            |
| **The 20% → 80%**        | + T09, T14, T08, T16                             | 82               | 745 min  | 61 %            |
| **The other 80% → 100%** | T03, T10, T15, T01, T02, T17, T20, T21, T19, T18 | 100              | 1215 min | 100 %           |

The textbook 1/4/20 effort shares are not reachable because the review already
did the funnel: of 8 candidates, 4 are Strong and all 4 land here, 3 are next
plans (§2.3), 1 is declined. What IS the textbook "1%": reading the import
block of `cqrs-htmx/htmx` (fact 1). That one look turned the top candidate
from "design an HTMX library" into "move a finished package and fix its
caching". Five tasks, five and a half hours, hand 53 of the 100 points to every
app that hand-rolls today.

Execution order is NOT the rank order: the foundation tasks sit in the last
tier by value but must run first, and the design gate (T10) precedes the two
tasks whose shape depends on it. Waves in §6.

### 2.3 NOT doing in this plan (the other half of "smart")

| Item                                                               | Verdict      | Reason                                                                                          | Reopen trigger                        |
| ------------------------------------------------------------------ | ------------ | ----------------------------------------------------------------------------------------------- | ------------------------------------- |
| `templ` submodule and page-head templates (card 05)                | NEXT PLAN B4 | needs templ-components/layout coordination (cqrs-htmx ADR-0053); the root stays templ-free (D3) | v0.2.0 shipped                        |
| URL list state (card 06)                                           | NEXT PLAN B5 | shape is contested: cqrs-htmx `QuerySet` (ADR-0068) against a small URL value                   | B4 done                               |
| Unifying the 10 `htmx:responseError` listeners and the toast names | NEXT PLAN B8 | client side lives in templ-components/htmx; a cross-repo contract change                        | templ-components v2 window (O3)       |
| Moving templ-components/htmx markup into go-htmx                   | DECLINED     | 26 repository directories import it; templ-components ADR-0034 and ADR-0040                     | never, unless templ-components splits |
| CSRF or nonce middleware in the root                               | DECLINED     | httputil owns them; `Response.CSRFToken` is dropped in the port                                 | B4 needs it                           |
| `go-etag/server` in the root                                       | DECLINED     | stdlib covers single-asset conditional GET; go-datastar does the same                           | conditional GET grows past one asset  |
| An alias file in cqrs-htmx v4                                      | FORBIDDEN    | ADR-0062: "No new alias file, ever"                                                             | never                                 |
| Deleting `cqrs-htmx/htmx` now                                      | DEFERRED     | one breaking window per major (ADR-0062): v5                                                    | v5 window opens (O3)                  |
| `cqrs-query` extension in `static`                                 | DECLINED     | domain extension; stays in cqrs-htmx                                                            | never                                 |
| CDN and SRI delivery                                               | DECLINED     | templ-components/layout owns it; self-host is the default                                       | a consumer needs a CDN                |
| Fragment script-stripping option                                   | DECLINED     | "fragments carry no scripts" is an app rule (CV, dnsblockd); an option would bless the opposite | two more apps ask                     |
| Website, demo video, skill authoring                               | AFTER v0.2.0 | launch ritual needs a stable API (B9)                                                           | v0.2.0 shipped                        |
| SSE loops                                                          | NOT HERE     | go-sse and go-appkit/realtime own them (card 08)                                                | never                                 |

### 2.4 Beyond this plan (so nothing is forgotten)

| ID  | Wave                                           | Scope                                                                                                                      | Rough size            |
| --- | ---------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| B1  | Protocol wave                                  | 10 apps replace raw `Hx-Request` reads; 8 replace hand-written `HX-*` writes                                               | 30 to 60 min each     |
| B2  | Runtime wave                                   | 12 vendored and 3 CDN apps move to `ScriptHandler` + `ScriptTagVersioned`; templ-components/layout embeds `go-htmx/static` | 45 min each           |
| B3  | Render wave                                    | 26 apps move to `htmx.Render` + `ErrorHandler`                                                                             | 45 to 90 min each     |
| B4  | Page-head plan (card 05) with templ-components | `htmx-config`, CSRF injection, script order                                                                                | own SUPERB plan       |
| B5  | URL list-state plan (card 06)                  | one value for href, `hx-vals`, `hx-push-url`                                                                               | own SUPERB plan       |
| B6  | cqrs-htmx v5 cutover                           | delete `htmx/` and `htmx_reexport.go`; port the render family (ADR-0068 amendment 3)                                       | own plan in that repo |
| B7  | templ-components v2 repointing                 | `SwapStyle` → `htmx.SwapStrategy`; `wire` imports the protocol enum                                                        | with its v2 window    |
| B8  | Client error listener and toast vocabulary     | one listener, one event name, one payload                                                                                  | with B7               |
| B9  | Launch ritual                                  | website + demo video (website-launch), `go-htmx` skill                                                                     | after v0.2.0          |
| B10 | `loading-states` extension                     | decide whether `static` ships it (fact 18)                                                                                 | 15 min decision       |

## 3. Design decisions (the spec each task implements)

Names are recommended and become final at T10. Ported names stay identical to
`cqrs-htmx/v4/htmx` so that migration is an import-path change.

- **D1 — Three modules, strict DAG, flat tags.** `static` (zero dependencies)
  → root `htmx` (requires `go-htmx/static` and `go-error-family`) → `htmxtest`
  (requires root and gomega). One flat tag per release covers all three, as
  go-datastar does. Mutual `replace` for local development; `require` lines
  carry real published versions.
  _Correction (2026-12-03, section 1): "flat tags" means lockstep per-module
  tags on one commit, `vX.Y.Z` plus `static/vX.Y.Z` plus `htmxtest/vX.Y.Z`,
  which is what go-datastar really does._
- **D2 — Package `htmx`, path `github.com/larsartmann/go-htmx`.** Root-package
  symbols drop the redundant prefix, as the subpackage already did
  (`htmx_reexport.go:7-9`): `HTMXRedirect` → `Redirect`, `HTMXMiddleware` →
  `Middleware`.
- **D3 — The root never imports templ.** `Renderer` is the structural
  interface `Render(context.Context, io.Writer) error`; every templ component
  satisfies it (cqrs-htmx ADR-0001 parity).
- **D4 — Cache semantics (owner call O2 at T10).** Recommended: content-hash
  ETag, `Cache-Control: public, max-age=86400`, and `ScriptTagVersioned(path)`
  as the documented way to mount (the go-datastar model). Alternative: keep the
  cqrs-htmx headers (fact 2). One constant holds the choice; one test pins it.
- **D5 — One redirect guard.** `SafeRedirectPath(raw) (string, bool)` rejects a
  scheme, host or opaque form, backslashes, and any path that escapes the root
  after cleaning. `Redirect` and `Response.Redirect` both call it. Test vectors
  are the union of both existing test sets.
- **D6 — The render seam.** `Render(w, r, page, fragment Renderer, opts ...RenderOption) error`.
  Fragment iff `RenderPartial(r)`; boosted and history-restore requests get
  the page. Render into a buffer first; only on success set
  `Content-Type: text/html; charset=utf-8`, `X-Content-Type-Options: nosniff`,
  the status (default 200) and the body. On failure no page byte is written:
  the `WithErrorHandler` hook runs if set, else the honest line
  `failed to render page` with 500; the classified error is returned for the
  caller's log. `WithStatus(code)`. Out-of-band: `OOB(id, r Renderer, swap ...SwapStrategy) Renderer`
  and `OOBHTML`, default `hx-swap-oob="true"` (cqrs-htmx semantics), id
  escaped.
- **D7 — The error contract, server half.** `ErrorHandler(cfg ErrorConfig) func(w, r, err)`.
  HTMX request + auth-family error → `HX-Redirect: cfg.LoginURL`. Any other
  HTMX error → status 200 + `HX-Retarget: cfg.FlashTarget` (default `#flash`)
  - `HX-Reswap: innerHTML` + the safe detail. A browser → `cfg.Page(w, r, err)`,
    so it keeps the real status and its styled page. Auth detection is
    caller-supplied (`cfg.IsAuthError`), which keeps httputil out of the root.
    `Refresh(w, on)` is exported for the expired-session variant (401 +
    `HX-Refresh: true`, the dnsblockd answer).
- **D8 — cqrs-htmx v4 is frozen, not forked.** Its `htmx` package gets a
  comment-only pointer and a test-only parity test against go-htmx. No alias
  file (ADR-0062). Deletion happens in the v5 window (B6).
- **D9 — Bytes are copied, never regenerated.** The four files and their
  sha256 pins come from `cqrs-htmx/htmx` (fact 17). A formatter never touches
  them.
- **D10 — No go-etag in the root.** stdlib covers single-asset conditional GET.
- **D11 — Test policy.** Ginkgo/Gomega specs for the contracts (request
  parsing, render seam, error contract, asset serving), table-driven tests for
  pure functions, no testify, at least 80 % coverage per module, no goquery
  (string assertions).
- **D12 — Pins.** `go 1.27`, CI on Go 1.27.3, golangci-lint v2.14.0 (the
  fleet pin in go-datastar's CI), Ginkgo v2 and Gomega at the versions
  cqrs-htmx uses when the task runs.

## 4. Comprehensive plan (30–100 min per task), sorted by importance / impact / effort / customer value

| Rank | ID  | Task                                                                                  | Wave | Value | Effort  | Customer value                             | Depends on    | Proof (the command or fact that shows it is done)                                    |
| ---- | --- | ------------------------------------------------------------------------------------- | ---- | ----- | ------- | ------------------------------------------ | ------------- | ------------------------------------------------------------------------------------ |
| 1    | T05 | Port `htmx.go` verbatim: headers, swap enum, `Request`, accessors                     | 1    | 14    | 70 min  | the import exists without the CQRS closure | T02           | `go doc -all` diff against `cqrs-htmx/htmx` is the package clause only               |
| 2    | T11 | Render seam: `Renderer`, `Render`, status option, OOB envelope                        | 2    | 12    | 90 min  | no app can half-write a page again         | T09, T10      | behaviour tables and the "no half page" spec green                                   |
| 3    | T06 | `Response`, trigger merge, one redirect guard, notify levels                          | 1    | 11    | 60 min  | one builder, one guard, one trigger merge  | T05, T10      | redirect vector union green; coverage of the two files ≥ 90 %                        |
| 4    | T04 | `static` module: four files, version consts, sha256 pins, provenance doc              | 0    | 8     | 60 min  | one runtime pin for the fleet              | T02           | `GOWORK=off go test ./...` green in `static/`                                        |
| 5    | T07 | Asset handlers, `ScriptTagVersioned`, extension handlers, generic asset handler       | 1    | 8     | 60 min  | stale-client bug closed for new adopters   | T04, T10      | 405, HEAD, 304 and `Content-Length` tests green                                      |
| 6    | T12 | Error contract, server half: `ErrorHandler`, auth redirect, flash, `Refresh`          | 2    | 7     | 75 min  | one answer to the 4xx question             | T11, T10      | the three contract specs green                                                       |
| 7    | T13 | `htmxtest`: request factory, render, assertions, dogfood E2E; release v0.2.0          | 2    | 6     | 80 min  | testing an HTMX handler is one import      | T11, T12      | dogfood E2E green; all three modules resolve at v0.2.0                               |
| 8    | T09 | README, doc roles, CHANGELOG, release pins, tag v0.1.0                                | 1    | 5     | 60 min  | `go get` works for everyone                | T03, T05-T08  | `go list -m github.com/larsartmann/go-htmx@v0.1.0` resolves; scratch consumer builds |
| 9    | T14 | dnsblockd proof migration, nix hashes, worked-example doc                             | 3    | 5     | 100 min | the documented avoider becomes the example | T13           | dnsblockd `-race` tests and `nix flake check` green; closure delta recorded          |
| 10   | T08 | `Middleware`, `MethodOverrideMiddleware`, `LoadScopeFor`                              | 1    | 3     | 30 min  | request facts land in the context          | T05           | middleware, override and scope tables green                                          |
| 11   | T16 | cqrs-htmx: freeze note, parity test, v5 roadmap row, ADR-0062 errata                  | 3    | 3     | 60 min  | the two copies cannot drift silently       | T13           | parity test green in cqrs-htmx; layer gate green                                     |
| 12   | T03 | BuildFlow config, flake.nix, golangci, five workflows                                 | 0    | 3     | 90 min  | every gate runs locally and in CI          | T02           | `nix flake check` green; lint v2.14.0: 0 issues, fresh cache                         |
| 13   | T10 | Design gate: D4 to D7 answered by the owner, recorded                                 | 0    | 2     | 30 min  | no seam is built on a guess                | —             | answers recorded in §10 and the design doc                                           |
| 14   | T15 | sbts: delete the stranded `htmx_response.go`                                          | 3    | 2     | 30 min  | one full duplicate gone today              | —             | file deleted; sbts build, vet and handler tests green                                |
| 15   | T01 | STACK.md via stack-selection, drift check green                                       | 0    | 2     | 40 min  | every dependency is a recorded decision    | —             | `stack-drift-check.sh .` exits 0                                                     |
| 16   | T02 | Skeleton: fleet files, go.work, three go.mod, boundary test                           | 0    | 2     | 45 min  | the repo builds before any feature         | T01           | `go work sync` no-op; `go build ./... ./static/... ./htmxtest/...` green             |
| 17   | T17 | ADR 0001 to 0005 and `docs/DOMAIN_LANGUAGE.md`                                        | 4    | 2     | 60 min  | future sessions inherit the reasons        | T10, T11, T12 | `docs/index.md` links resolve                                                        |
| 18   | T20 | Verification tail: test, vet, lint, erraudit, nix, coverage, docs                     | 4    | 2     | 75 min  | shipped green, counted, not assumed        | all           | every gate green in one run; coverage ≥ 80 % per module                              |
| 19   | T21 | Renovate regex manager on the embedded runtime and extensions                         | 4    | 1     | 30 min  | the pin can no longer go stale unnoticed   | T04           | config validates; `actionlint` clean                                                 |
| 20   | T19 | `meta` registration; pointer rows in templ-components, go-appkit, go-service-template | 4    | 1     | 30 min  | the next project's discovery finds it      | T09           | `meta get --project go-htmx` shows the tags                                          |
| 21   | T18 | AGENTS.md, TODO_LIST.md, ROADMAP.md, FEATURES.md                                      | 4    | 1     | 40 min  | the living docs match the product          | all           | docs-gates VERIFY clean                                                              |

## 5. Detailed breakdown (each step at most 12 minutes), same sort order

| ID     | Step                                                                                                                                                                                                | Min                                                                      |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| T05.1  | Copy `cqrs-htmx/htmx/htmx.go` to root `htmx.go` verbatim (package `htmx`); no renames                                                                                                               | 9                                                                        |
| T05.2  | Copy `core_test.go`, `swap_test.go`, `request_coverage_test.go`, `suite_test.go`; fix the import path to the new module                                                                             | 9                                                                        |
| T05.3  | `go doc -all` for both packages; the only allowed difference is the package clause                                                                                                                  | 9                                                                        |
| T05.4  | `go test . -race -count=1 -run TestHTMX`; fix failures (expect none)                                                                                                                                | 9                                                                        |
| T05.5  | Coverage of `htmx.go` ≥ 95 % (`go test -coverprofile`, `go tool cover -func`)                                                                                                                       | 9                                                                        |
| T05.6  | Table cases for `ParseRequest`: empty, `true`, boosted, history restore, prompt, trigger name; doc note that only `Header.Get` canonicalizes                                                        | 9                                                                        |
| T05.7  | `example_test.go`: `ExampleRequest`, `ExampleIsRequest`, `ExampleRenderPartial` with `// Output:` comments                                                                                          | 8                                                                        |
| T05.8  | Commit; CHANGELOG "Added" rows per symbol group                                                                                                                                                     | 8                                                                        |
| T11.1  | `render.go`: `type Renderer interface { Render(context.Context, io.Writer) error }` with a doc comment                                                                                              | 9                                                                        |
| T11.2  | `Render(w, r, page, fragment Renderer, opts ...RenderOption) error`: `RenderPartial(r)` picks the fragment; boosted and history-restore get the page                                                | 9                                                                        |
| T11.3  | Buffer-first body: render into `bytes.Buffer`; on success content type, `nosniff`, status, write                                                                                                    | 9                                                                        |
| T11.4  | Failure path (D6): no page bytes written; `WithErrorHandler` hook or the honest 500 line; return the classified error                                                                               | 9                                                                        |
| T11.5  | `WithStatus(code)` option and its doc ("2xx only on the fragment path")                                                                                                                             | 9                                                                        |
| T11.6  | `OOB(id, r Renderer, swap ...SwapStrategy) Renderer` and `OOBHTML`; default `true`; escaped id                                                                                                      | 9                                                                        |
| T11.7  | Table test: page vs fragment × plain, boosted, history restore, boosted partial                                                                                                                     | 9                                                                        |
| T11.8  | Failure table: renderer errors at byte 0 and mid-body; hook invoked; recorder holds no page bytes                                                                                                   | 9                                                                        |
| T11.9  | Ginkgo spec: "a fragment carries no `<html>`", "a failed render never leaks a half page", "OOB ids are escaped"                                                                                     | 10                                                                       |
| T11.10 | README section, `ExampleRender`, `ExampleOOB`; commit; CHANGELOG rows                                                                                                                               | 8                                                                        |
| T06.1  | Copy `cqrs-htmx/response.go` to root; drop `CSRFToken`; inline the two `internal/hx` helpers; `encoding/json/v2`                                                                                    | 8                                                                        |
| T06.2  | Port the trigger merge (`setTriggerHeader`, `setTriggerWithDetail`) with `ToastDetail`, `NotificationLevel`, default event `showMessage`                                                            | 9                                                                        |
| T06.3  | `redirect.go`: `Redirect(w, r, path)` (was `HTMXRedirect`); the single guard `SafeRedirectPath` (D5)                                                                                                | 9                                                                        |
| T06.4  | `Response.Redirect` calls the same guard; the prefix-only check is deleted                                                                                                                          | 8                                                                        |
| T06.5  | `NotifySuccess`, `NotifyError`, `NotifyWarning`, `NotifyInfo` methods on `Response` (the non-HandlerOption half of `notify.go`)                                                                     | 9                                                                        |
| T06.6  | Tests: trigger merge across repeated calls (object and string form); redirect vectors = union of both old test sets                                                                                 | 9                                                                        |
| T06.7  | Lint and erraudit on the three files; coverage ≥ 90 %; commit; CHANGELOG rows                                                                                                                       | 8                                                                        |
| T04.1  | `mkdir -p static/ext`; copy the four files byte-for-byte from `cqrs-htmx/htmx` (htmx 2.0.11, htmx 4.0.1, sse 2.2.4, idiomorph 0.8.0)                                                                | 8                                                                        |
| T04.2  | `static/go.mod` (`go 1.27`, zero requires) and `static.go`: `//go:embed`, four version consts, `HTMX()`, `HTMX4()`, `SSEExtension()`, `IdiomorphExtension()`                                        | 8                                                                        |
| T04.3  | `static_test.go`: the four sha256 pins from `asset_pins_test.go:33-51` and a version-marker check per file                                                                                          | 10                                                                       |
| T04.4  | Boundary test: `static/go.mod` contains no `require` line                                                                                                                                           | 8                                                                        |
| T04.5  | `docs/static-js.md`: provenance table (upstream repo, tag, URL, sha256, license per file) and the upgrade ritual                                                                                    | 8                                                                        |
| T04.6  | In `static/`: `GOWORK=off go test ./...` and `go mod tidy -diff` prints nothing                                                                                                                     | 10                                                                       |
| T04.7  | README "Runtime" section (install `go-htmx/static`, the four accessors); commit                                                                                                                     | 8                                                                        |
| T07.1  | `assets.go`: `serveJS(js, tag)`: GET and HEAD only else 405; javascript content type; explicit `Content-Length`; `If-None-Match` → 304 with stdlib only                                             | 8                                                                        |
| T07.2  | Headers per the D4 answer: content-hash ETag + `max-age=86400` (default) or the cqrs-htmx set; one constant, one pinning test                                                                       | 9                                                                        |
| T07.3  | `serve.go`: `ScriptHandler`, `ScriptHandlerWith`, `Version`, `ScriptTag`, `ScriptTagVersioned` (port `appendVersionQuery` and its tests from go-datastar)                                           | 9                                                                        |
| T07.4  | `serve4.go`: `ScriptHandler4`; `extensions.go`: `ExtSSE`, `ExtIdiomorph`, `ExtensionHandler`, `ExtensionsHandler`, `ExtensionVersion`, `ExtensionNames`, `ExtensionCDNScriptTag`                    | 8                                                                        |
| T07.5  | `AssetETag`, `ServeAsset(name, contentType, data)`, `AssetFromFS` on the same stdlib 304 path                                                                                                       | 9                                                                        |
| T07.6  | Tests: 405, HEAD, 304 round trip, `Content-Length`, two-extension bundle order, unknown extension panics                                                                                            | 9                                                                        |
| T07.7  | `ExampleScriptHandler`, `ExampleExtensionsHandler`; README "Serve the runtime"; commit; CHANGELOG rows                                                                                              | 8                                                                        |
| T12.1  | `errors.go`: `ErrorConfig{LoginURL, FlashTarget, FlashSwap, IsAuthError, Page}` and `ErrorHandler(cfg) func(w, r, err)`                                                                             | 9                                                                        |
| T12.2  | Auth branch: HTMX request + auth-family error → `HX-Redirect: LoginURL` (port `httperr.writeHTMXAuthRedirect`)                                                                                      | 9                                                                        |
| T12.3  | Flash branch: any other HTMX error → 200 + `HX-Retarget` + `HX-Reswap` + safe detail (port `FlashErrorHandler`)                                                                                     | 10                                                                       |
| T12.4  | `Refresh(w, on)`; doc: refresh beats redirect when the expired session should keep its URL                                                                                                          | 9                                                                        |
| T12.5  | Safe detail: port `httperr.SafeDetail`; never echo a 5xx error text                                                                                                                                 | 10                                                                       |
| T12.6  | Browser branch: delegate to `cfg.Page`; a nil `Page` gets `http.Error` with the mapped status                                                                                                       | 10                                                                       |
| T12.7  | Ginkgo spec: "htmx never gets a bare 4xx it cannot swap", "a browser keeps the real status", "auth on htmx redirects"                                                                               | 9                                                                        |
| T12.8  | README "The error contract" (the law and one example); commit; CHANGELOG rows                                                                                                                       | 9                                                                        |
| T13.1  | `htmxtest/go.mod` (requires root and gomega; replace to `..`) and `doc.go`                                                                                                                          | 9                                                                        |
| T13.2  | `request.go`: `Request(opts ...RequestOption) *http.Request` with `WithTarget`, `WithTrigger`, `WithTriggerName`, `WithBoosted`, `WithHistoryRestore`, `WithCurrentURL`, `WithPrompt`               | 9                                                                        |
| T13.3  | `render.go`: `Render(r Renderer) string` and `MustRender(t, r)`; no `testing` import in non-test files                                                                                              | 9                                                                        |
| T13.4  | `assert.go`: `AssertTrigger`, `AssertRedirect`, `AssertRefresh`, `AssertRetarget`, `AssertOOB`, `AssertNoScripts`, all string-based                                                                 | 9                                                                        |
| T13.5  | Table-driven unit tests for every helper                                                                                                                                                            | 9                                                                        |
| T13.6  | Dogfood E2E (`e2e_test.go`): a handler with `Render` and `ErrorHandler`, exercised only through the kit                                                                                             | 9                                                                        |
| T13.7  | `GOWORK=off go test ./...` in `htmxtest/`; `module_boundary_test` proves the root never requires it                                                                                                 | 9                                                                        |
| T13.8  | README for `htmxtest` and an `example_test.go` that mirrors it                                                                                                                                      | 9                                                                        |
| T13.9  | Release v0.2.0: CHANGELOG, FEATURES, one flat tag for three modules, proxy check, release notes                                                                                                     | 8                                                                        |
| T09.1  | README "Getting started": protocol, runtime mount, page or fragment; every snippet backed by an example test                                                                                        | 9                                                                        |
| T09.2  | `doc.go` full roles: request, response, redirect, assets, middleware, modules map                                                                                                                   | 9                                                                        |
| T09.3  | CHANGELOG 0.1.0, FEATURES.md (DONE rows), `docs/version.md` (the lockstep flat-tag rule)                                                                                                            | 9                                                                        |
| T09.4  | Release pins: root requires `go-htmx/static` and `go-error-family` at published versions; `go mod tidy`; `go work sync` no-op                                                                       | 8                                                                        |
| T09.5  | Load go-release; annotated tag `v0.1.0`; push the tag (blocked on O1); `go list -m github.com/larsartmann/go-htmx@v0.1.0`                                                                           | 9                                                                        |
| T09.6  | Scratch consumer in a temp dir: `go get ...@v0.1.0`, build a handler with `ScriptHandler` and `RenderPartial`                                                                                       | 8                                                                        |
| T09.7  | Ledger amendment: cards 01 and 04 "cut in v0.1.0"; commit                                                                                                                                           | 8                                                                        |
| T14.1  | Read `dnsblockd/internal/server/admin/admin.go:36-135` and its tests; list the four local symbols and every call site                                                                               | 9                                                                        |
| T14.2  | In dnsblockd: `go get github.com/larsartmann/go-htmx@v0.2.0`; the go.mod diff is one require line                                                                                                   | 9                                                                        |
| T14.3  | `IsHTMXRequest` → `htmx.IsRequest`; `HXRequestHeader` and `HXRefreshHeader` → `htmx.HeaderRequest`, `htmx.HeaderRefresh`                                                                            | 10                                                                       |
| T14.4  | Local `RenderTemplComponent(w, r, partial, full)` → `htmx.Render(w, r, full, partial)` at the 11 call sites (argument order flips)                                                                  | 9                                                                        |
| T14.5  | Keep `renderFragment` script-stripping as an app-local wrapper around the fragment; no library option                                                                                               | 9                                                                        |
| T14.6  | Replace the "deliberate LOCAL re-implementation" paragraph with one line pointing at go-htmx                                                                                                        | 9                                                                        |
| T14.7  | Regenerate `nix/vendor-hash.nix` (and the templ hash if touched) per dnsblockd's one-writer regen discipline                                                                                        | 9                                                                        |
| T14.8  | `go test ./internal/server/... -race -count=1`; fix regressions                                                                                                                                     | 9                                                                        |
| T14.9  | `nix flake check` in dnsblockd; record the verdict                                                                                                                                                  | 9                                                                        |
| T14.10 | Record the closure delta (`go mod graph                                                                                                                                                             | wc -l` before and after); CHANGELOG and AGENTS note; commit in dnsblockd |
| T14.11 | Write `docs/migration-from-hand-rolled.md` (≤ 40 lines) with dnsblockd as the worked example                                                                                                        | 9                                                                        |
| T08.1  | `middleware.go`: `Middleware` (was `HTMXMiddleware`): `ParseRequest` → `WithRequest`; chain test                                                                                                    | 7                                                                        |
| T08.2  | `method_override.go` verbatim with its tests (`MethodOverrideHeader`, `MethodQuery`, `MethodOverrideMiddleware`)                                                                                    | 8                                                                        |
| T08.3  | `scope.go`: `LoadScope`, `ScopePage`, `ScopeFragment`, `LoadScopeFor` and a table test                                                                                                              | 8                                                                        |
| T08.4  | Commit; CHANGELOG rows                                                                                                                                                                              | 7                                                                        |
| T16.1  | cqrs-htmx: package-doc comment on `htmx/htmx.go`: frozen, canonical in go-htmx, deleted in v5 (comment only)                                                                                        | 8                                                                        |
| T16.2  | `htmx/parity_test.go` (external test package): every header and swap constant is equal in both packages                                                                                             | 9                                                                        |
| T16.3  | Behaviour parity: `ParseRequest` on identical requests yields identical structs; `IsRequest` and `RenderPartial` agree on six requests                                                              | 9                                                                        |
| T16.4  | Run the `htmx` package tests and the module-layer gate from its AGENTS.md; document any exemption a test-only import needs                                                                          | 8                                                                        |
| T16.5  | ROADMAP v5 row: delete `htmx/` and `htmx_reexport.go`, import go-htmx, port the render family                                                                                                       | 9                                                                        |
| T16.6  | Dated errata paragraph on ADR-0062: the parity test is a test-only import, not an alias file                                                                                                        | 9                                                                        |
| T16.7  | Commit in cqrs-htmx; go-htmx README "Coming from cqrs-htmx/v4/htmx" table; record the commit hash                                                                                                   | 8                                                                        |
| T03.1  | Load buildflow; inventory what it already manages here; write `.buildflow.yml` modeled on go-datastar's with the same documented skips (vendored JS is never formatted)                             | 9                                                                        |
| T03.2  | `flake.nix`: three `buildGoModule` derivations plus a workspace check; apps `test`, `lint-ci`, `erraudit`, `fmt`; devShell with Go 1.27.3, golangci-lint v2.14.0, erraudit                          | 9                                                                        |
| T03.3  | `.golangci.yml` from go-datastar; `ci.yml` on Go 1.27.3: build, `-race` tests per module and workspace, lint, erraudit, govulncheck                                                                 | 9                                                                        |
| T03.4  | `coverage.yml` (badge JSON under `coverage/`), `nix.yml`, `actionlint.yml`, `codeql.yml`: copy from go-datastar and rename                                                                          | 9                                                                        |
| T03.5  | `nix flake check` locally; fix what it finds                                                                                                                                                        | 9                                                                        |
| T03.6  | golangci-lint v2.14.0 with the shared cache and with a fresh `GOLANGCI_LINT_CACHE=$(mktemp -d)`: 0 issues                                                                                           | 9                                                                        |
| T03.7  | erraudit loop over three modules with the CI flags: no violations                                                                                                                                   | 9                                                                        |
| T03.8  | `govulncheck ./...` and `gitleaks detect`: clean                                                                                                                                                    | 9                                                                        |
| T03.9  | Draft the AGENTS.md command block (finalized in T18)                                                                                                                                                | 9                                                                        |
| T03.10 | Commit; if the remote exists (O1 answered), confirm CI is green on push                                                                                                                             | 9                                                                        |
| T10.1  | Write `docs/design/render-and-error-contract.md` (≤ 120 lines): D4, D5, D6, D7 each with its recommended answer                                                                                     | 7                                                                        |
| T10.2  | Owner round (numbered yes/no): cache headers, one redirect guard, render failure default, OOB default, error adapter shape                                                                          | 8                                                                        |
| T10.3  | Record the answers in the design doc and in §10 of this plan                                                                                                                                        | 8                                                                        |
| T10.4  | If a default flips, amend the affected steps of T06, T07, T11 and T12 before they start; no seam code before this gate closes                                                                       | 7                                                                        |
| T15.1  | Confirm stranded: `NewHTMXResponse` and `HTMXResponse` in sbts non-test Go hit only `htmx_response.go`                                                                                              | 9                                                                        |
| T15.2  | Delete `internal/webapp/handlers/htmx_response.go` and its test file, if any                                                                                                                        | 8                                                                        |
| T15.3  | In sbts: `go build ./... && go vet ./...` and `go test ./internal/webapp/handlers/ -race`                                                                                                           | 8                                                                        |
| T15.4  | CHANGELOG row in sbts; commit; record the hash in §10                                                                                                                                               | 7                                                                        |
| T01.1  | Load stack-selection; write the profile (library, HTTP + HTMX, no persistence, nix, single repo)                                                                                                    | 8                                                                        |
| T01.2  | `meta list --format json -q`; verify each candidate (README, go.mod, `git describe --tags`): go-error-family, httputil, templ, go-etag/server, go-sse                                               | 8                                                                        |
| T01.3  | STACK.md from the template: chosen = go-error-family and the own `static`; excluded = templ, httputil, go-etag/server, goquery, testify, each with its reason                                       | 8                                                                        |
| T01.4  | Wiring order and revisit triggers (templ submodule when B4 starts; go-etag when conditional GET grows)                                                                                              | 8                                                                        |
| T01.5  | `go mod init github.com/larsartmann/go-htmx`; `stack-drift-check.sh .` exits 0; commit                                                                                                              | 8                                                                        |
| T02.1  | Copy the fleet skeleton files from go-datastar (LICENSE, AUTHORS, CONTRIBUTING.md, SECURITY.md, .gitattributes, .editorconfig, .codespellrc, .go-structure-linter.yaml, .prettierignore) and rename | 9                                                                        |
| T02.2  | `go.work` with `.`, `./static`, `./htmxtest`; the two submodule go.mod files with mutual `replace`                                                                                                  | 9                                                                        |
| T02.3  | `doc.go` stubs for root, static and htmxtest (one paragraph each)                                                                                                                                   | 9                                                                        |
| T02.4  | `module_boundary_test.go`: the root never requires htmxtest; static has zero requires                                                                                                               | 9                                                                        |
| T02.5  | README status line → "v0.1.0 in progress"; `go work sync` no-op; `go build ./...` green; commit                                                                                                     | 9                                                                        |
| T17.1  | ADR 0001: a separate module (why not appkit core, why not templ-components/htmx; cites the brief's counts)                                                                                          | 8                                                                        |
| T17.2  | ADR 0002: module DAG static → root → htmxtest, flat lockstep tags (mirrors go-datastar ADR 002)                                                                                                     | 9                                                                        |
| T17.3  | ADR 0003: templ-free root, structural `Renderer` (cqrs-htmx ADR-0001 parity)                                                                                                                        | 9                                                                        |
| T17.4  | ADR 0004: one redirect guard and the cache semantics chosen at T10                                                                                                                                  | 8                                                                        |
| T17.5  | ADR 0005: the error contract (flash for HTMX, real status for browsers)                                                                                                                             | 9                                                                        |
| T17.6  | `docs/DOMAIN_LANGUAGE.md`: request, boosted, history restore, page, fragment, region, swap strategy, out-of-band, trigger, flash, runtime, extension                                                | 9                                                                        |
| T17.7  | `docs/index.md` linking the ADRs, design doc, ledger and brief; commit                                                                                                                              | 8                                                                        |
| T20.1  | `go test ./... ./static/... ./htmxtest/... -race -count=1`                                                                                                                                          | 9                                                                        |
| T20.2  | `go vet` for three modules; `go work sync` no-op; `GOWORK=off` build, test and `go mod tidy -diff` per module                                                                                       | 9                                                                        |
| T20.3  | golangci-lint v2.14.0: shared cache and fresh cache, 0 issues                                                                                                                                       | 10                                                                       |
| T20.4  | erraudit loop for three modules; govulncheck; gitleaks                                                                                                                                              | 9                                                                        |
| T20.5  | `nix flake check`                                                                                                                                                                                   | 10                                                                       |
| T20.6  | Coverage recount per module (≥ 80 % each) and the badge JSON regenerated                                                                                                                            | 10                                                                       |
| T20.7  | Docs: link check; CHANGELOG, FEATURES and README agree with the tags; `stack-drift-check.sh .` exits 0                                                                                              | 9                                                                        |
| T20.8  | Final commit; CI verdict for every pushed commit; close the execution log                                                                                                                           | 9                                                                        |
| T21.1  | `renovate.json`: a regex manager on `static/static.go` for the three version consts; datasource and dep names verified against upstream when the task runs                                          | 7                                                                        |
| T21.2  | Validate the config (`renovate-config-validator` if present, else a dry run); `actionlint` on the workflows                                                                                         | 8                                                                        |
| T21.3  | `docs/static-js.md`: the upgrade ritual starts from the Renovate PR                                                                                                                                 | 8                                                                        |
| T21.4  | Commit; note that it closes the "no watcher for the embedded runtime" gap (templ-components TODO 518 class)                                                                                         | 7                                                                        |
| T19.1  | `meta set --project go-htmx --tags lib,go,http,htmx,templ,sdk --importance 70` (importance is O4)                                                                                                   | 7                                                                        |
| T19.2  | templ-components TODO row: `SwapStyle` → go-htmx swap type at v2; `layout` embeds `go-htmx/static`                                                                                                  | 8                                                                        |
| T19.3  | go-appkit `docs/review/libs/` row draft for go-htmx (for the next libs refresh)                                                                                                                     | 8                                                                        |
| T19.4  | go-service-template `docs/review/libs/` note: its `templ-components/htmx` require is graph-only                                                                                                     | 7                                                                        |
| T18.1  | AGENTS.md: module table, per-module commands, release ritual pointer, gotchas met so far                                                                                                            | 8                                                                        |
| T18.2  | TODO_LIST.md: refresh statuses; backlog waves B1 to B10 as rows                                                                                                                                     | 8                                                                        |
| T18.3  | ROADMAP.md: v5 cutover, templ-components v2, page-head plan, URL list-state plan, launch ritual, skill                                                                                              | 8                                                                        |
| T18.4  | FEATURES.md with honest statuses (DONE, PLANNED, WORTH CONSIDERING)                                                                                                                                 | 8                                                                        |
| T18.5  | docs-gates VERIFY pass (load docs-health); commit                                                                                                                                                   | 8                                                                        |

Counts: 21 tasks, 141 steps, 1215 minutes. Each task's steps sum to its
effort in §4; no step exceeds 12 minutes.

## 6. Execution graph

```mermaid
flowchart TD
    S([Start: README, evidence ledger and brief on master]) --> W0
    subgraph W0["Wave 0 — foundation and the design gate, value 17 of 100"]
        T01["T01 STACK.md"]
        T02["T02 skeleton: go.work, three go.mod, boundary test"]
        T03["T03 BuildFlow, flake.nix, CI workflows"]
        T04["T04 static module: four files, version consts, sha256 pins"]
        T10["T10 design gate: D4 to D7 answered"]
        T01 --> T02 --> T03
        T02 --> T04
    end
    W0 --> G0{"STACK.md drift check 0? nix flake check green? design answers recorded?"}
    G0 -- "no" --> T03
    G0 -- "yes" --> W1
    subgraph W1["Wave 1 — the protocol module, value 41 of 100"]
        T05["T05 port htmx.go verbatim"]
        T06["T06 Response, one redirect guard, trigger merge"]
        T07["T07 asset handlers, ScriptTagVersioned"]
        T08["T08 Middleware, method override, LoadScope"]
        T09["T09 docs, pins, release v0.1.0"]
        T05 --> T06
        T05 --> T08
        T04 --> T07
        T06 --> T09
        T07 --> T09
        T08 --> T09
    end
    W1 --> G1{"v0.1.0 resolves on the proxy? scratch consumer builds?"}
    G1 -- "no" --> T09
    G1 -- "yes" --> W2
    subgraph W2["Wave 2 — the seams, value 25 of 100"]
        T11["T11 render seam: page or fragment, OOB"]
        T12["T12 error contract, server half"]
        T13["T13 htmxtest, release v0.2.0"]
        T11 --> T12 --> T13
    end
    W2 --> G2{"dogfood E2E green? three modules resolve at v0.2.0?"}
    G2 -- "no" --> T13
    G2 -- "yes" --> W3
    subgraph W3["Wave 3 — adoption proofs, value 10 of 100"]
        T14["T14 dnsblockd on go-htmx"]
        T15["T15 sbts stranded builder deleted"]
        T16["T16 cqrs-htmx frozen + parity test"]
    end
    W3 --> G3{"dnsblockd race tests and nix flake check green? parity green?"}
    G3 -- "no" --> T14
    G3 -- "yes" --> W4
    subgraph W4["Wave 4 — memory, watchers, verification, value 7 of 100"]
        T17["T17 ADRs and glossary"]
        T21["T21 Renovate manager for the embedded runtime"]
        T19["T19 meta registration and fleet pointers"]
        T18["T18 AGENTS, TODO_LIST, ROADMAP, FEATURES"]
        T20["T20 verification tail"]
        T17 --> T18 --> T20
        T21 --> T20
        T19 --> T18
    end
    W4 --> E([Done: go-htmx v0.2.0, one home, first adopters moved])
    O1[/"Owner call: GitHub repo and visibility"/] -.-> T03
    O1 -.-> T09
    O2[/"Owner call: cache headers for the runtime, D4"/] -.-> T10
    O3[/"Owner call: cqrs-htmx v5 and templ-components v2 windows"/] -.-> T16
    O5[/"Owner call: cross-repo tasks run here or are handed off"/] -.-> T14
```

## 7. Guardrails (how this does not get verschlimmbessert)

1. **Port before design.** T05, T06 and T08 copy names and behaviour. The
   only intentional changes are the two the facts force: one redirect guard
   (fact 5) and the cache headers (facts 2 and 3), and both wait for T10.
2. **No alias, ever.** Nothing in cqrs-htmx v4 re-exports go-htmx (ADR-0062).
   The parity test is a test file.
3. **The root stays templ-free and httputil-free.** `module_boundary_test` and
   `stack-drift-check.sh` fail the build on the first `templ`, `httputil` or
   `go-etag` require in the root go.mod.
4. **Bytes are never edited or formatted.** sha256 pins (T04.3) fail on any
   drift; `.prettierignore` and the BuildFlow skips keep formatters away.
5. **Every claim about today's API is grep-verified before it enters a doc.**
   A sketch of proposed API says "proposed" in place.
6. **No dependency without a STACK.md row.** The drift check is the gate.
7. **One plan, one execution log.** Annotate this file; never rewrite a
   shipped section. Corrections go to §1 with a date.
8. **Cross-repo tasks are small and reversible.** T14 changes one file family
   in dnsblockd; T15 deletes a file with zero call sites; T16 adds comments,
   one test and one roadmap row. Each lands as its own commit in its own repo.

## 8. Verification matrix

| Deliverable                   | Gate                                    | Command                                                                                                               |
| ----------------------------- | --------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| Protocol core (T05)           | tests green, names identical            | `go test . -race -count=1 -run TestHTMX`; `go doc -all` diff                                                          |
| Response and redirect (T06)   | vector union green                      | `go test . -race -count=1 -run 'Response                                                                              |
| Assets (T04, T07)             | pins, 405/HEAD/304, content length      | `go test ./static/... . -race -count=1 -run 'Script                                                                   |
| Render seam (T11)             | behaviour tables and BDD specs          | `go test . -race -count=1 -run TestHTMX`                                                                              |
| Error contract (T12)          | three contract specs                    | `go test . -race -count=1 -run TestHTMX`                                                                              |
| Test kit (T13)                | dogfood E2E green                       | `go test ./htmxtest/... -race -count=1`                                                                               |
| Module boundaries (T02)       | root never requires htmxtest            | `go test . -run TestModuleBoundary`                                                                                   |
| Dependency policy (T01)       | first-party requires ⊆ STACK.md         | `stack-drift-check.sh .`                                                                                              |
| Whole repo (T03, T20)         | every gate in one run                   | `go test ./... ./static/... ./htmxtest/... -race`; `go vet`; lint v2.14.0; erraudit; `govulncheck`; `nix flake check` |
| Release (T09, T13)            | proxy resolves, scratch consumer builds | `go list -m github.com/larsartmann/go-htmx@vX.Y.Z`                                                                    |
| Adoption (T14)                | the adopter is green                    | dnsblockd `go test ./internal/server/... -race`; `nix flake check`                                                    |
| No drift between copies (T16) | parity test green                       | cqrs-htmx `go test ./htmx/... -race -count=1`                                                                         |
| Docs (T17, T18, T20)          | links resolve, statuses honest          | link check; docs-gates VERIFY                                                                                         |

## 9. Owner questions (cannot be answered from the repo)

| ID | Question                                                                                                              | Blocks                           |
| -- | --------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| O1 | Create `LarsArtmann/go-htmx`? Private or public? (the ledger names 38 repos, some private)                            | every push, T03.10, T09.5, T13.9 |
| O2 | Cache headers for the runtime: content ETag + 24 h + versioned tag (D4), or keep 1-year immutable at a stable path?   | T07, T10                         |
| O3 | When do the cqrs-htmx v5 and templ-components v2 windows open?                                                        | B6, B7, B8, T16.5                |
| O4 | Importance for `meta` (70 proposed) and the tag list                                                                  | T19.1                            |
| O5 | Do the cross-repo tasks (T14, T15, T16, T19.2 to T19.4) run from this session or get handed to those repos' sessions? | Wave 3 and T19                   |

## 10. Execution log

Execution started 2026-12-03 16:10 CET on the owner's instruction to execute
the plan. One row per finished task: date, task, commit, gate verdict,
deviation from the plan if any. Blocked tasks carry the owner question that
unblocks them.

| Date        | Task               | Commit                                                                                                      | Gate verdict                                                                                                                                                                                                                                                    | Deviation, reason                                                                                                                                                                                                                                                                |
| ----------- | ------------------ | ----------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 12-03 16:25 | T02                | see git log (auto-commit daemon)                                                                            | `go build`, `go vet`, `go test` green for all three modules; `go work sync` no-op; boundary tests green                                                                                                                                                         | `AUTHORS` not copied (does not exist in go-datastar, section 1); `go` directive pinned to the minor form `1.27` (fleet convention; `go mod init` wrote `1.27.4`)                                                                                                                 |
| 12-03 17:25 | T01, T04, T10, T21 | uncommitted (daemon gated)                                                                                  | T04 `GOWORK=off go test` green, sha256 pins; T21 `actionlint` clean, Renovate fields checked against the schema                                                                                                                                                 | T10 taken as the plan's defaults, marked `default`, owner question O2 open; tags are per module, not one flat tag (erratum)                                                                                                                                                      |
| 12-03 19:10 | T03                | uncommitted                                                                                                 | `nix flake check` builds the three packages; the format check failed until `buildflow --fix`                                                                                                                                                                    | CI pins Go 1.27.3 and golangci-lint v2.14.0; workflows never ran, no remote                                                                                                                                                                                                      |
| 12-03 19:10 | T05, T06, T08      | uncommitted                                                                                                 | `go test -count=1 -cover .` 99.5 percent, boundary tests green                                                                                                                                                                                                  | `AssetETag` and `ScriptHandlerWith` drop arguments nothing reads (D4, D8)                                                                                                                                                                                                        |
| 12-03 18:35 | T07                | uncommitted                                                                                                 | `asset.go` 98.9 percent; 304, HEAD, 405, `Content-Length` tables green                                                                                                                                                                                          | `AssetETag(data)` takes only the data; `ServeAsset` answers GET and HEAD only                                                                                                                                                                                                    |
| 12-03 18:30 | T11                | uncommitted                                                                                                 | `render.go` 100 percent; selection table, no-half-page spec green                                                                                                                                                                                               | `Renderer.Render(ctx, io.Writer)` as templ needs; the hook receives the wrapped error                                                                                                                                                                                            |
| 12-03 18:40 | T12                | uncommitted                                                                                                 | `errors.go` 100 percent per function                                                                                                                                                                                                                            | `HX-Redirect` is honoured on any status by both vendored runtimes, so the redirect keeps 401 or 403, not 303                                                                                                                                                                     |
| 12-03 18:40 | T15                | staged in sbts                                                                                              | sbts build, vet and handler tests green; the file had no caller and no test                                                                                                                                                                                     | done under O5, which is still open                                                                                                                                                                                                                                               |
| 12-03 18:45 | T19                | n/a (meta)                                                                                                  | `meta get --project go-htmx` shows tag `lib`                                                                                                                                                                                                                    | pointer rows in sibling repos wait on O5                                                                                                                                                                                                                                         |
| 12-03 19:10 | T13                | uncommitted                                                                                                 | `GOWORK=off go test` green in `htmxtest/`, 98.4 percent; race green                                                                                                                                                                                             | written by the lead after the agents hit provider limits; no gomega dependency; release v0.2.0 not cut                                                                                                                                                                           |
| 12-03 19:10 | T09, T17, T18, T20 | uncommitted                                                                                                 | README, `doc.go`, CHANGELOG and living docs written; `docs-gates run` all green; `buildflow --fix` passes with warnings; `nix flake check`, CI-flag erraudit, govulncheck, race tests green, each last run before the final lint edits                          | proxy check, v0.1.0 on the remote and golangci-lint v2.14.0 not run; the line-by-line port review is open                                                                                                                                                                        |
| 12-03 19:10 | T14, T16           | none                                                                                                        | blocked                                                                                                                                                                                                                                                         | O1: no remote, nothing resolves from the proxy                                                                                                                                                                                                                                   |
| 12-04 21:40 | T10, T12           | `efb3cb0`                                                                                                   | `go vet` and `go test` green for the three modules, race green on the final tree                                                                                                                                                                                | D6 flipped: `Render` returns the error and writes nothing, `WithErrorHandler` is gone (owner question O2 closed); D14: a failed render has its own public sentence and `ErrorConfig.Detail` chooses the wording                                                                  |
| 12-04 21:45 | T20                | `efb3cb0`                                                                                                   | `TestSiblingRequiresNameAReleaseVersion`, `TestSiblingRequiresShareOneVersion` and `TestEverySiblingRequireHasItsRelativeReplace` pass; a mutation check makes a placeholder version fail two of them                                                           | release blocker found at 14:30: the sibling requires named `v0.0.0`; they name `v0.1.0` now, and the require audits of CI and of the flake fail on a placeholder (D15, the go-datastar model)                                                                                    |
| 12-05 19:30 | T18, T20           | `efb3cb0`                                                                                                   | docspec green with a negative test; pinned lint v2.14.0 clean in the three modules; erraudit, govulncheck, gitleaks, stack-drift, actionlint, codespell and securitymd clean; `nix flake check` and `nix run .#test` green; coverage 99.3, 100 and 97.5 percent | `TestDocspec` type-checks the Go blocks of `README.md` through `golang.org/x/tools/go/packages` (`go/importer` cannot import a package of a module); `ErrorHandler` drops the `Hx-*` headers set before a failure; the Go pin moved to 1.27.4 with the fleet's flake lock update |
| 12-06 06:45 | T09                | `cc7f3f4`                                                                                                   | tags `v0.1.0`, `static/v0.1.0` and `htmxtest/v0.1.0` pushed; the proxy lists the three; a scratch consumer per module builds and tests; three pre-releases; pkg.go.dev lists the root module                                                                    |                                                                                                                                                                                                                                                                                  |
| 12-06 11:00 | T16                | `f89de52a` (cqrs-htmx)                                                                                      | parity test over 39 subtests; root module race tests, `check-module-layers` and `check-reexport-policy` green                                                                                                                                                   |                                                                                                                                                                                                                                                                                  |
| 12-06 11:30 | T19                | `30e7635` (crush-config), `437d4e38` (sbts), `edd34854` (templ-components), `de599df` (go-service-template) | two lessons, the sbts deletion, two pointer rows; go-appkit open; cqrs-htmx issues 51 to 53                                                                                                                                                                     |                                                                                                                                                                                                                                                                                  |
| 12-06 13:47 | T20                | `24ddc7f`                                                                                                   | CodeQL alert on the redirect guard closed by one expression; root race tests, `nix flake check` and the pinned lint on the host green; the lint sandbox of the flake could not read a dependency's sources (build cache mount), an environment fault            |                                                                                                                                                                                                                                                                                  |
