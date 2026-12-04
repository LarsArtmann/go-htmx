| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |# go-htmx documentation
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |Entry point for the docs folder. It holds the architecture decision records
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |(`adr/`), the design gate record (`design/`), the SUPERB execution plan
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |(`planning/`), the cross-repo evidence (`architecture-understanding/`), the
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |domain glossary, and the runtime provenance page (`static-js.md`).
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || Document                                                                                                            | What it records                                                                    |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [ADR 0001: A standalone module](adr/0001-standalone-module.md)                                                      | Why go-htmx is its own module, not a package of go-appkit or templ-components      |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [ADR 0002: Three modules, one DAG](adr/0002-module-dag.md)                                                          | `static -> root -> htmxtest`, relative replaces, lockstep per-module tags          |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [ADR 0003: The root's dependency boundary](adr/0003-root-dependency-boundary.md)                                    | The root never imports templ, httputil or go-etag; the structural `Renderer`       |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [ADR 0004: Redirect guard and cache semantics](adr/0004-cache-and-redirect-guard.md)                                | `SafeRedirectPath` and the content-hash ETag, 24 hours, versioned script tag       |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [ADR 0005: The error contract](adr/0005-error-contract.md)                                                          | What an HTMX request gets on auth and other errors; the flash branch               |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Render and error contract](design/render-and-error-contract.md)                                                    | Design gate decisions D4 to D7 and D8 to D12, with flip costs                      |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [SUPERB plan 2026-12-03](planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md)             | Facts, errata, the Pareto cut, decisions D1 to D12, task breakdown                 |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Candidate brief](architecture-understanding/2026-12-03_12-15_htmx-centralization-deepening.html)                   | Ranked centralization candidates behind the library                                |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Evidence ledger](architecture-understanding/2026-12-03_htmx-fleet-evidence.md)                                     | The `file:line` evidence behind every finding                                      |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Domain language](DOMAIN_LANGUAGE.md)                                                                               | The ubiquitous language of this repo, with a "say this, not that" table            |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Static JavaScript provenance](static-js.md)                                                                        | Source URL, version, sha256 and license of each vendored bundle                    |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 || [Status 2026-12-03 17:25](status/2026-12-03_17-25_plan-execution-pause-1-foundation-done-protocol-cut-in-flight.md) | Where the plan execution stood at its first pause, with an update written after it |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |The living documents sit in the repository root: `README.md` (what this is
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |and how to start), `AGENTS.md` (context for AI sessions), `FEATURES.md`
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |(inventory by status), `TODO_LIST.md` (open work), `ROADMAP.md` (direction),
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |`CHANGELOG.md`, `STACK.md` (the dependency record). The execution log of the
| [Status 2026-12-04 01:06](status/2026-12-04_01-06_plan-execution-after-pause-staged-not-committed.md) | Where the plan execution stands after the second stretch: staged, uncommitted, 18 of 21 tasks |
| Status 2026-12-03 17:25 |plan is its last section.
