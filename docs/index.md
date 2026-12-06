# go-htmx documentation

Entry point for the docs folder. It holds the architecture decision records
(`adr/`), the design gate record (`design/`), the SUPERB execution plan
(`planning/`), the cross-repo evidence (`architecture-understanding/`), the
domain glossary, and the runtime provenance page (`static-js.md`).

| Document                                                                                                | What it records                                                                                      |
| ------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| [ADR 0001: A standalone module](adr/0001-standalone-module.md)                                          | Why go-htmx is its own module, not a package of go-appkit or templ-components                        |
| [ADR 0002: Three modules, one DAG](adr/0002-module-dag.md)                                              | `static -> root -> htmxtest`, relative replaces on top of release versions, lockstep per-module tags |
| [ADR 0003: The root's dependency boundary](adr/0003-root-dependency-boundary.md)                        | The root never imports templ, httputil or go-etag; the structural `Renderer`                         |
| [ADR 0004: Redirect guard and cache semantics](adr/0004-cache-and-redirect-guard.md)                    | `SafeRedirectPath` and the content-hash ETag, 24 hours, versioned script tag                         |
| [ADR 0005: The error contract](adr/0005-error-contract.md)                                              | What an HTMX request gets on auth and other errors; the flash branch and the detail text             |
| [Render and error contract](design/render-and-error-contract.md)                                        | Design gate decisions D4 to D16, with flip costs                                                     |
| [Versions](version.md)                                                                                  | The lockstep per-module tags and how a consumer pins them                                            |
| [SUPERB plan 2026-12-03](planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md) | Facts, errata, the Pareto cut, decisions D1 to D12, task breakdown                                   |
| [Candidate brief](architecture-understanding/2026-12-03_12-15_htmx-centralization-deepening.html)       | Ranked centralization candidates behind the library                                                  |
| [Evidence ledger](architecture-understanding/2026-12-03_htmx-fleet-evidence.md)                         | The `file:line` evidence behind every finding                                                        |
| [Domain language](DOMAIN_LANGUAGE.md)                                                                   | The ubiquitous language of this repo, with a "say this, not that" table                              |
| [Static JavaScript provenance](static-js.md)                                                            | Source URL, version, sha256 and license of each vendored bundle                                      |

## Status reports

A plan gets a status report when it pauses or ends. Each one is a snapshot
and is not rewritten later, except for a dated update section at its end.

| Date             | Report                                                                                                                                          | What it records                                                                                                                             |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-03 17:25 | [Plan execution, pause 1](status/2026-12-03_17-25_plan-execution-pause-1-foundation-done-protocol-cut-in-flight.md)                             | Foundation done, the protocol cut in flight                                                                                                 |
| 2026-12-04 01:06 | [Plan execution after pause](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md)                                        | Staged, uncommitted, 18 of 21 tasks, the rest on owner questions                                                                            |
| 2026-12-04 11:51 | [Verification tail and doc drift](status/2026-12-04_11-51_verification-tail-and-doc-drift-fixed-staged-uncommitted.md)                          | Gates re-run, erraudit pin fixed, docs corrected, still staged and uncommitted                                                              |
| 2026-12-04 15:55 | [O1 answered, release blocker found](status/2026-12-04_15-55_o1-public-answered-release-blocker-found-render-change-mid-edit.md)                | Tree red mid-edit: placeholder sibling versions would break every consumer, Render contract change half done                                |
| 2026-12-04 22:00 | [Render contract finished, Z.ai limit](status/2026-12-04_22-00_render-contract-finished-release-blocker-fixed-zai-limit-stops-the-last-wave.md) | Contract change and release blocker fixed, uncommitted; the docspec harness fails its importer; subagent provider limited until 12-05 04:51 |
| 2026-12-05 20:19 | [docspec fixed, first commit, nothing pushed](status/2026-12-05_20-19_docspec-fixed-gates-green-first-commit-nothing-pushed.md)                 | Every local gate green on `efb3cb0`, the README gate is real; annotations in flight; no remote, no push, no tags yet                        |
| 2026-12-06 13:50 | [v0.1.0 released, T16 landed, three bugs filed, T14 open](status/2026-12-06_13-50_v0.1.0-released-t16-landed-three-bugs-filed-t14-open.md)      | Release, sibling commits and the open T14                                                                                                   |
| 2026-12-06 18:35 | [v0.1.0 out, gates green, session review, T14 open](status/2026-12-06_18-35_release-done-gates-green-session-review-t14-open.md)                | Review of the release session and the open items                                                                                            |
