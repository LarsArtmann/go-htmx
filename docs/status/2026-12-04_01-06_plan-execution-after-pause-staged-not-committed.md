# Status: go-htmx, plan execution after the pause

Written 2026-12-04 01:06 CET (from `date`), on the owner's request, after the
second stretch of the plan execution. The owner asked for this report and then
to wait.

Plan being executed:
[2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md](../planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md)
(21 tasks, 100 value points, 1215 minutes estimated). The first pause is
recorded in
[2026-12-03_17-25_plan-execution-pause-1-foundation-done-protocol-cut-in-flight.md](2026-12-03_17-25_plan-execution-pause-1-foundation-done-protocol-cut-in-flight.md).

## Update written right after the report

While the report was being harvested into `TODO_LIST.md`, commit `d6581a1`
("feat: land go-htmx 0.1.0, the standalone HTMX library for Go servers")
appeared on `master`. This session did not create it (the auto-commit daemon
or the owner). Everything the scope line calls "staged, not committed" is
therefore in that commit, except four files that changed after it:
`TODO_LIST.md`, the plan log, this report and `go.work` (still staged, and
the BuildFlow-managed `.gitignore` now ignores it). No tag exists.

## Scope line: what this report verified, and what it did not

Verified at report time, in the working tree (nothing is committed):

- `go test -count=1 -cover ./... ./static/... ./htmxtest/...`: green, root
  99.5 percent, static 100 percent, htmxtest 97.5 percent.
- `GOWORK=off go test -count=1 -cover ./...` inside `htmxtest/`: green,
  97.5 percent, so the module resolves without the workspace.
- `buildflow --fix` (23:32): passes with warnings; golangci-lint 0 findings
  with the installed 2.15.0; `securitymd` green after a rewrite (23:39).
- `nix flake check` (21:57): all checks passed, before the last lint edits.
  Not re-run after them.
- `erraudit` with the CI flags, `govulncheck`, `gitleaks` (22:28): clean,
  before the last lint edits. Not re-run.
- `docs-gates run` (23:20): all ten gates green.
- `go test -race` (23:40): green for the three modules.
- sbts: `go build`, `go vet`, `go test ./internal/webapp/...` green after the
  deletion (18:40); CHANGELOG row added later (22:30), not re-tested because
  it is a Markdown edit.

Not verified, and why:

- A line-by-line review of the ported code against `cqrs-htmx/v4/htmx`. Only
  the identifiers named in the ADRs, `STACK.md` and the glossary were checked
  against `go doc`. The port agent's own final report never arrived (provider
  limit), so nobody read `response.go`, `redirect.go`, `notify.go` against the
  original line by line.
- golangci-lint v2.14.0, the CI pin, with a fresh cache. Only the installed
  2.15.0 ran.
- The five workflows: never executed, no remote. `actionlint` was clean at
  17:45 (agent report, not re-run by me).
- Renovate: config checked against the schema by the agent, never run.
- The proxy: `go list -m github.com/larsartmann/go-htmx@v0.1.0` cannot
  resolve, the repo is not on GitHub.
- The stack drift check after `go-error-family` became a direct require.
- `meta enrich`: no tag exists, so no version recorded.
- The README quick-start snippets: not every one has an example test.

HEAD at report time: `e97905b` (the auto-commit daemon's last commit, 14:02
on 2026-12-03). Everything since is staged, 89 files, 9268 insertions.

## a) FULLY DONE

| Task | What                                                                                                               | Evidence                                         |
| ---- | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------ |
| T02  | Skeleton: three `go.mod`, `go.work`, boundary test                                                                 | boundary tests green                             |
| T04  | `static` module: four bundles, version constants, sha256 pins, provenance                                          | 100 percent coverage                             |
| T01  | `STACK.md`                                                                                                         | drift check exit 0 (trivially green, see c)      |
| T10  | Design gate record, D4 to D12                                                                                      | `docs/design/render-and-error-contract.md`       |
| T07  | Asset handlers (`asset.go`): content-hash ETag, 24 hours, conditional GET, 405, `ScriptTagVersioned`, extensions   | 304, HEAD, 405, `Content-Length` tables green    |
| T11  | Render seam (`render.go`): `Renderer`, `Render`, `WithStatus`, `WithErrorHandler`, `OOB`, `OOBHTML`                | 100 percent of `render.go` before the lint edits |
| T12  | Error contract (`errors.go`): `ErrorConfig`, `ErrorHandler`, `IsAuthError`, `ErrorStatus`, `SafeDetail`, `Refresh` | every function 100 percent before the lint edits |
| T13  | `htmxtest` kit: request factories, render helpers, assertions, end-to-end test, README, examples                   | 97.5 percent, `GOWORK=off` green                 |
| T15  | sbts: `htmx_response.go` deleted, CHANGELOG row                                                                    | sbts build, vet, handler tests green             |
| T19  | `meta set --project go-htmx -t lib -i 40`                                                                          | `meta get` shows tag `lib`                       |
| T21  | `renovate.json`, four regex managers                                                                               | schema checked by the agent                      |
| T03  | `.buildflow.yml`, `flake.nix`, `flake.lock`, `.golangci.yml`, five workflows                                       | `nix flake check` passed, `buildflow` passes     |
| T09  | `README.md`, `doc.go`, `CHANGELOG.md`, `docs/index.md`                                                             | identifiers checked against `go doc`             |
| T17  | ADR 0001 to 0005, `docs/DOMAIN_LANGUAGE.md`                                                                        | backticked identifiers resolve                   |
| T18  | `AGENTS.md`, `TODO_LIST.md`, `ROADMAP.md`, `FEATURES.md`, `SECURITY.md`                                            | `docs-gates run` all green                       |
| T20  | Verification tail, the parts that can run here                                                                     | see the scope line                               |

## b) PARTIALLY DONE

| Task               | What is missing                                                                                                                                                                                                                                        |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| T05, T06, T08      | Code and tests are in and green. The parity review against `cqrs-htmx/v4/htmx` (symbol diff and line-by-line read) is not done. The port agent was interrupted mid-task; its last listed step, the `htmx.go` doc cleanups, may or may not be complete. |
| T09                | No `v0.1.0` tags (need a commit), no proxy check (needs O1), `docs/version.md` not written, README snippets without example tests.                                                                                                                     |
| T13                | No `v0.2.0` release. `htmxtest/go.mod` still requires the root at `v0.0.0`.                                                                                                                                                                            |
| T19                | Pointer rows in templ-components, go-appkit and go-service-template are not written (O5). Tags are `lib` only; the plan suggested `lib,go,http,htmx,templ,sdk`; importance 40 is a guess (O4).                                                         |
| T03                | Never run in CI. `buildflow` reports the nixpkgs, flake-parts and treefmt-nix inputs behind their refs, and the flake vendor hash moves with every root source edit (see d).                                                                           |
| T20                | golangci-lint v2.14.0 not run; `nix flake check` not re-run after the last edits.                                                                                                                                                                      |
| Plan execution log | 12 rows written. The row for T20 claims more than the scope line above can back (erraudit and `nix flake check` ran before the last edits).                                                                                                            |

## c) NOT STARTED

| Task                           | Why                                                                               |
| ------------------------------ | --------------------------------------------------------------------------------- |
| T14                            | dnsblockd migration: needs `v0.2.0` on the proxy, so O1 and O5                    |
| T16                            | cqrs-htmx freeze note, parity test, roadmap row, ADR-0062 errata: needs O1 and O5 |
| T09.5, T13.9                   | proxy checks for both tags: O1                                                    |
| Any push, any CI run           | O1                                                                                |
| `docs/version.md`              | forgotten until this report                                                       |
| CODE_OF_CONDUCT, SUPPORT files | not done, in `TODO_LIST.md`                                                       |

## d) TOTALLY FUCKED UP!

1. **The flash agents died five times and I lost about an hour.** `zai` hit
   its 5-hour usage limit at about 18:55; the move to `synthetic` hit a
   subscription rate limit; the move to `hyper` hit "no credits". Five
   sessions ended mid-task. Three of them (port, nix, workflows) had produced
   files but never sent a report, so nobody read their final state. Lesson:
   one provider move is worth a try, three is not; switch to doing the work
   after the first failure.
2. **The `htmxtest` nix vendor hash was wrong and I spent about 25 minutes on
   nix internals before using the obvious lever** (`lib.fakeHash`, let the
   tool repair). The symptom, "inconsistent vendoring", pointed everywhere
   but at a stale hash.
3. **A scripted edit broke `asset.go` and left a broken file on disk** while
   another script run died half way (an `index()` on a missing string). No
   test ran between the two steps. Rule for next time: one scripted edit, one
   build, per step.
4. **I wrote `testingiliatedTB` into an example file.** Nonsense out of a
   tired generation, caught by the compiler. The example now carries a
   `noopTB` stand-in, which is a smell in itself.
5. **The buildflow runs were noisy with false leads**: SQLITE_BUSY retries, a
   dead cache mount, a 1.2 GB state DB. Not this repo's fault, but it cost
   time on every run.
6. **The flake's `htmxtest` vendor hash depends on root source files.**
   Because `htmxtest` requires the root through a directory replace, every
   edit to a root non-test file can move the vendor hash, so `nix flake check`
   will fail on ordinary commits until `buildflow -s nix-hash-fix --fix` runs.
   The nix agent documented this in `flake.nix`; it is a real maintenance tax
   and nobody has decided whether to accept it.
7. **The coverage number I reported for `htmxtest` was wrong.** I said 98.4
   percent; after the lint edits it is 97.5 percent. Small, but it shows the
   number was taken before the last change.

## e) WHAT WE SHOULD IMPROVE!

- **Review the port before anyone adopts it.** The whole point of the move is
  "same names, same behaviour". That is asserted, not checked.
- **`SafeDetail` on a failed render** puts "Data appears to be corrupted. This
  requires manual intervention." into the user's flash region. A render fault
  is not data corruption from the user's view. Give it its own public
  sentence, or make the flash branch use `DefaultMessage` of a softer class.
- **`htmx.Render` returns `error` and also writes the response.** Two channels
  for one failure. Callers will double-handle. The erraudit warning ("Render
  returns bare error interface") points at the same spot. Decide: either
  `Render` writes and returns nothing, or it returns and never writes.
- **The `htmxtest` kit grew without gomega** while the root tests use
  Ginkgo. Two test styles in one repo. Pick one for consumers.
- **`noopTB` in the example** exists only because `Serve` and `MustRender`
  demand a `testing.TB`. Give them a recorder-only sibling that needs no
  testing type.
- **`embeddedExtensions()` allocates a map on every call** (it was a global
  until `gochecknoglobals` objected). Four call sites per request in the
  worst case. Fine for now, wrong shape: the lint pushed a constant into a
  function.
- **The design defaults (D4 to D7) are still unconfirmed.** Every line of the
  render and asset code rests on them.
- **`htmxtest/go.mod`'s `v0.0.0` require** will break the first real consumer
  if someone tags without bumping it. Make the release checklist say so.
- **Warning noise in `buildflow`**: 72 findings passed with warnings. Nobody
  will read them. Triage once: fix, or record as a deliberate non-fix in
  `AGENTS.md`.
- **Subagent briefs were too long and too late.** The port agent ran 80
  minutes and 73 tool calls on a task the plan estimated at 70 minutes for
  all of wave 1. Smaller scopes, one file group per agent, would have
  limited the damage when providers died.

## f) Up to 50 things we should get done next

Sorted by impact first.

~~1. Commit the tree with a detailed message (the owner's word).~~ done at `d6581a1`
~~2. Review the port line by line against `cqrs-htmx/v4/htmx`: `htmx.go`,~~ → routed to TODO_LIST Correctness and parity "Parity review of the port" row
`response.go`, `redirect.go`, `notify.go`, `middleware.go`,
`method_override.go`, `scope.go`; write the symbol diff into the plan log.
~~3. Confirm or flip the four design defaults (O2).~~ done at `efb3cb0`
4. ~~Cut local tags `v0.1.0`, `static/v0.1.0`, `htmxtest/v0.1.0` on the commit.~~ done on 2026-12-06: three annotated tags on `cc7f3f4`, pushed
~~5. Decide the `Render` contract: writes or returns, not both.~~ done at `efb3cb0`
~~6. Give the render failure its own public sentence in `SafeDetail`.~~ done at `efb3cb0`
~~7. Decide whether the `htmxtest` vendor hash tax is accepted, or the flake~~ decided on 2026-12-04: accepted; buildflow -s nix-hash-fix --fix repairs the hash (AGENTS.md)
vendors differently (O5 for the BuildFlow side).
~~8. Triage the 72 buildflow warnings: fix or record.~~ done at `efb3cb0`
9. ~~Create the remote (O1), push, watch the first CI run.~~ done on 2026-12-06: the repository exists and `cc7f3f4` is pushed
10. ~~`go list -m` for both tags on the proxy; build a scratch consumer.~~ done on 2026-12-06: the proxy lists v0.1.0 for the three modules; a scratch consumer per module builds and tests against them
~~11. Bump `htmxtest/go.mod` to the real root version; write the release~~ done at `efb3cb0`
checklist line that says so.
~~12. Write `docs/version.md` (lockstep per-module tags).~~ done at `e6a3ba2`
~~13. Run golangci-lint v2.14.0 with a fresh cache.~~ done at `e6a3ba2`
~~14. Re-run `nix flake check` and the CI-flag erraudit after the last edits.~~ done at `e6a3ba2`, `34027cc`
15. ~~`meta enrich --project go-htmx` once the tags exist.~~ done on 2026-12-06: meta enrich recorded version v0.1.0
16. ~~Decide the `meta` tags and importance (O4).~~ decided on 2026-12-05: meta tag lib, importance 60
17. ~~Pointer rows in templ-components, go-appkit, go-service-template (O5).~~ done in templ-components at `edd34854` and in go-service-template at `de599df`; go-appkit stays open in TODO_LIST
18. ~~T16: parity test in cqrs-htmx (O1, O5).~~ done in cqrs-htmx at `f89de52a`
19. ~~T14: dnsblockd migration (O1, O5).~~ → routed to TODO_LIST Other repositories "(repo: dnsblockd) T14" row
20. ~~Verify the three cqrs-htmx suspects with a failing test each, then file.~~ done on 2026-12-06: filed as cqrs-htmx issues 51, 52 and 53, each with its failing test
~~21. Example test for every README snippet.~~ done at `efb3cb0`
~~22. Recorder-only `Serve` variant so examples need no `noopTB`.~~ done at `e6a3ba2`
~~23. Decide Ginkgo or stdlib for `htmxtest` consumers.~~ decided on 2026-12-04: htmxtest stays on the standard library (AGENTS.md, Conventions)
~~24. Turn `embeddedExtensions()` back into a package-level value behind a~~ done at `e6a3ba2`
documented `nolint`, or a `sync.OnceValue`.
25. ~~`docs/version.md` link from the README install section.~~ done at `cc7f3f4`
~~26. `CODE_OF_CONDUCT` and `SUPPORT` files.~~ done at `e6a3ba2`
~~27. Update `docs/static-js.md` step 6 after the first Renovate run.~~ done at `efb3cb0`
28. ~~Coverage badge: confirm the workflow's output path once CI runs.~~ done on 2026-12-06: the coverage workflow ran green on `b71470c`; the badge reads 98.9 percent
29. ~~Add a CHANGELOG entry for v0.1.0 on the release (the file has it under~~ done at `cc7f3f4` (the date follows the tag day)
0.1.0 already; check the date when the tag is cut).
~~30. `go mod tidy` in all three modules once more before the tag, then the~~ done at `efb3cb0`
drift check.
~~31. Decide B10: ship `loading-states` in `static`?~~ → routed to ROADMAP Waves B10 row
~~32. Add a fuzz target for `SafeRedirectPath` and `ParseRequest`.~~ → routed to ROADMAP Raw ideas row (the fuzzing workflow)
~~33. Render the HTML brief in a browser once one is available.~~ not done: needs a browser; the brief is a dated artifact and nothing depends on it
~~34. Decide on the dead build cache mounts (`GOCACHE` under `/mnt`) that~~ not a task of this repository: a machine setting; buildflow doctor reports the cache mounts
buildflow warns about; not this repo, but it slows every gate run.
~~35. Website, demo video, `go-htmx` skill after v0.2.0 (B9).~~ → routed to ROADMAP Waves B9 row
~~36. B1 to B3 adoption waves: 10 apps off raw `Hx-Request`, 15 apps onto~~ → routed to ROADMAP Waves rows B1 to B3
`ScriptHandler`, 26 apps onto `Render`.
~~37. B4 page-head plan with templ-components.~~ → routed to ROADMAP Waves B4 row
~~38. B5 URL list-state plan.~~ → routed to ROADMAP Waves B5 row
~~39. B6: the cqrs-htmx v5 cutover (delete `htmx/` and `htmx_reexport.go`, port the render family; ROADMAP row B6).~~ → routed to ROADMAP Waves B6 row
~~40. B7, B8 templ-components v2 and the client error listener.~~ → routed to ROADMAP Waves rows B7 and B8
41. ~~Correct the T20 row in the plan log to match what was actually re-run.~~ done at `cc7f3f4`
~~42. Reduce the plan's mermaid artifacts or drop them.~~ kept: the plan carries one mermaid block, its execution graph; there is no image file to drop
~~43. Add the stack drift check to CI so T01 stays true.~~ resolved: TestRootModuleRequiresOnlyApprovedFirstPartyModules is the CI gate of the dependency policy; the skill script stays a local check
44. ~~Record the flash-provider lesson in the crush-config lessons file.~~ resolved on 2026-12-06: the lessons file already carried that lesson six times, nothing was added
~~45. A `CONTRIBUTING.md` written for this repo (the buildflow-generated one~~ done at `e6a3ba2`
names the wrong commands: `golangci-lint run` directly).
~~46. Decide the `htmxtest` module's license header and `meta license` entry.~~ decided: no license header comments (the MIT LICENSE file is the license); meta get has no license field
~~47. Check that `.config/metadata.yaml` belongs in git (go-datastar keeps it).~~ decided on 2026-12-04: tracked, like go-datastar
~~48. Confirm the coverage workflow's `go1.27.1` cache-key literal against the~~ resolved: the coverage workflow has no cache key (setup-go caches); the lint cache key names go1.27.4
1.27.3 pin.
~~49. Add `Allow` header to the 405 test table for `ServeAsset` if not there.~~ verified on 2026-12-05: the 405 table has asserted Allow since `d6581a1`
50. ~~Close O5 for sbts: the deletion is staged there, uncommitted.~~ → routed to TODO_LIST Other repositories "(repo: sbts) CHANGELOG row" row

## g) Questions I cannot answer myself

1. **O1:** Should `LarsArtmann/go-htmx` be created on GitHub, and private or
   public? Everything from item 9 on in section f waits on it.
2. **O2:** Keep the four defaults (24-hour cache with `?v=`, one redirect
   guard, plain 500 on a failed render, `ErrorHandler(cfg)` closure), and
   should `Render` keep both writing the response and returning the error?
3. **O5, widened:** May this session edit the sibling repositories: commit the
   staged sbts deletion, write the pointer rows in templ-components,
   go-appkit and go-service-template, and change the cqrs-htmx and BuildFlow
   sides of the vendor hash problem?
