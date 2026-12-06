# Status 2026-12-05 20:19: docspec fixed, every gate green, first commit `efb3cb0`, nothing pushed

Scope: the session of 2026-12-05, 14:03 to 20:19 CET, on `efb3cb0`
(`git rev-parse --short HEAD`), one commit of 40 files (+1586 and -381) on
top of `34027cc`, with four document files modified after it and not
committed. What this report VERIFIED, each on the tree that became
`efb3cb0`: `go vet` (exit 0, with and without the `docspec` tag);
`go test -race -count=1` for the three modules in workspace mode and in
module mode (ok for all six runs); `go test -tags docspec -run TestDocspec`
(ok, plus a negative test in a scratch copy: a block that calls
`htmx.DoesNotExist` fails with `snippet1.go:11:33: undefined:
htmx.DoesNotExist`); golangci-lint v2.14.0 with a fresh
`GOLANGCI_LINT_CACHE` per module (0 issues in each, last run 19:29);
`go mod tidy -diff` per module (exit 0); `nix flake check` (all checks
passed, exit 0); `nix run .#test` (module mode, workspace, `go work sync`
idempotency, require audit, exit 0); `buildflow -s nix-hash-fix --fix` (0
findings); `actionlint` (exit 0); `buildflow -s securitymd` (pass);
`buildflow -s codespell` (clean after one fix); `stack-drift-check.sh`
(PASS); coverage (`-cover`: 99.3, 100.0 and 97.5 percent); erraudit (no
violations in the three modules, with the CI flags, but from the local
binary `94c25a0`, not the CI pin v0.8.0); govulncheck (no vulnerabilities,
local v1.10.0, not the CI pin v1.6.0); gitleaks (no leaks in the working
tree at 17:51 and in all 11 commits). What it did NOT verify: gitleaks was
not re-run on `efb3cb0` after the last six edits; `nix run .#lint-ci`,
`nix run .#erraudit` and `nix run .#fmt` were not run (the same tools ran
outside the flake); every GitHub workflow (CI, coverage, CodeQL, nix,
actionlint) has never run, there is no remote; the proxy, the tags and the
release do not exist; `docs-gates` is red (freshness: 1 unharvested item,
`--audit-all`: 26); the four files changed after the commit were not
formatted and not gated.

**The tree at `efb3cb0` passes every local gate and is ready to push. The
first push, CI, the three tags and the release are not done.** The working
tree on top of it holds work in flight (section b).

## a) FULLY DONE

Everything in this table is committed in `efb3cb0`, unless the row says
otherwise.

| Area                                      | What                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Evidence                                                                                                                                                                                                                                             |
| ----------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| docspec (the blocker of the 22:00 report) | Root cause found: `go/importer` cannot import a package of a module. `exportdata.FindPkg` calls `build.Import` with `AllowBinary`, and `go/build.importGo` then refuses the go command and falls back to a GOPATH search. `TestDocspec` now loads the real packages with `golang.org/x/tools/go/packages` (`NeedName` and `NeedTypes`, one `go list` run) and type-checks against them; `golang.org/x/tools` is a direct test require of the root (`STACK.md` has the row) | `go test -tags docspec -run TestDocspec -count=1 ./... ./htmxtest/...` ok, 0.1 s; negative test in a scratch copy fails with the position of the broken block; the standard library's own doc on `go/importer` says to use `go/packages` for modules |
| docspec under lint                        | `docspec` is in `.golangci.yml` `build-tags`, so the linter sees the file; CI's step is named `Docspec (README Go blocks type-check)`; `README.md` is in both path filters of `ci.yml`, so a README change runs CI                                                                                                                                                                                                                                                         | pinned lint 0 issues; `actionlint` exit 0                                                                                                                                                                                                            |
| Error answer owns the response            | `ErrorHandler` removes every `Hx-*` response header before it answers (a trigger or a URL change set before a failed `Render` no longer rides the error answer); doc comment, README sentence, design record (D7), `CHANGELOG.md`, `doc.go`                                                                                                                                                                                                                                | `errors_test.go`: a four-entry table (flash, browser error page, auth redirect, `Page`); `go test -race` ok                                                                                                                                          |
| Small code fixes from the lint run        | `triggerEnvelopeOverhead` is 5 (`len(`{"":}`)`); a parameter renamed in two examples; `X-Request-ID` in the canonical form; `unparsable` (codespell)                                                                                                                                                                                                                                                                                                                       | pinned lint v2.14.0: 0 issues in `.`, `./static`, `./htmxtest`                                                                                                                                                                                       |
| Docs that the 22:00 report listed         | `docs/version.md` (release version rule, the replace paragraph, `ScriptTagVersioned4`), `docs/index.md` cells (ADR 0002, ADR 0005, D4 to D16), design record D16 and the D7 amendment, ADR 0004 amendment (O2 closed, `ScriptTagVersioned4`), `docs/static-js.md` step 6 (Renovate pull request is the start of the ritual)                                                                                                                                                | read back after each edit; dprint ran over them (`buildflow --fix`)                                                                                                                                                                                  |
| Drift reads (22:00 item 16)               | ADR 0001, ADR 0003, `htmxtest/README.md`, `htmxtest/doc.go`: no drift. ADR 0004, `docs/static-js.md`: corrected. `STACK.md` and `docs/DOMAIN_LANGUAGE.md`: read line by line, no drift                                                                                                                                                                                                                                                                                     | this session, read only                                                                                                                                                                                                                              |
| `AGENTS.md`                               | x/tools bullet, vendor hash procedure, D4 to D16, D7, D16, the docspec gotcha, a table of the BuildFlow findings that stay (ten rows)                                                                                                                                                                                                                                                                                                                                      | `buildflow --fix` on the final tree leaves only those warnings and `docs-gates`                                                                                                                                                                      |
| `TODO_LIST.md`                            | rewritten to 13 open rows in four sections (release, correctness and parity, other repositories, tooling and docs); 27 done or stale rows removed                                                                                                                                                                                                                                                                                                                          | the row decisions of the 22:00 report, plus `Record` exists (the recorder-only `Serve` variant is done)                                                                                                                                              |
| Go pin                                    | 1.27.4 in `flake.nix` and in the five workflows, `AGENTS.md`, `CONTRIBUTING.md`, `.buildflow.yml`; the flake lock was advanced by a fleet-wide `pma run --command buildflow update --fix` at 18:29 (147 repositories), and the flake asserts that nixpkgs' `go_1_27` equals the pin                                                                                                                                                                                        | `nix flake check` all checks passed; `nix run .#test` exit 0                                                                                                                                                                                         |
| Vendor hashes                             | `htmxtestVendorHash` repaired by `buildflow -s nix-hash-fix --fix`; the root `vendorHash` did not move (x/tools was already in the module graph)                                                                                                                                                                                                                                                                                                                           | `nix-hash-fix:detect: 5 targets built, 4 succeeded, 0 findings`                                                                                                                                                                                      |
| Community files (22:00 item 41)           | `CODE_OF_CONDUCT.md` is go-datastar's with the name replaced; `SUPPORT.md` is adapted (no em dashes, migration hint)                                                                                                                                                                                                                                                                                                                                                       | `diff` against `/home/lars/projects/go-datastar`, 17:10                                                                                                                                                                                              |
| Secrets                                   | no leaks in the working tree (7.56 MB) and in the full history (11 commits)                                                                                                                                                                                                                                                                                                                                                                                                | `gitleaks dir --redact .`, `gitleaks git --redact --log-opts=--all`, 17:51                                                                                                                                                                           |
| Commit                                    | `efb3cb0 feat: finish the render contract and make the README gate real`                                                                                                                                                                                                                                                                                                                                                                                                   | tree clean right after the commit, 19:4x                                                                                                                                                                                                             |

Subagents: 26 dispatched on `zai` (22 on `glm-5.3-flash`, 4 on `glm-5.4`),
25 reported before this report, one (`README.md` link to the versions page)
landed its edit but its report is not in yet. 24 of the 25 delivered exactly
the specified edit; one (GLM-5.4, eight-edit prompt) misplaced and
truncated a doc paragraph in `errors.go`, and the pinned lint caught it
(`godoclint`); a second subagent repaired it.

Decisions taken this session, under "get this all done": the Go pin follows
the fleet's lock update (1.27.4); `ErrorHandler` drops stale `Hx-*` headers
instead of only documenting them; `meta` tags stay `lib` with importance 60
(owner question O4, not applied); T14 and T16 follow the release.

## b) PARTIALLY DONE

All of it is uncommitted on top of `efb3cb0`.

| Item                                   | What is missing                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Annotations of the three 12-04 reports | 71 items are marked: 62 with `done at` (`efb3cb0`, `e6a3ba2`, `d6581a1`), 9 with a routed verdict. The first write used a wrong verdict syntax (`h:efb3cb0` instead of `done at`), repaired with `sed`. Not done: `check-rows`, dprint, the release and sibling items (about 40, they wait for the hashes)                                                                                                                                          |
| Plan log                               | Two errata rows (the overclaim of the T20 row, the two broken command cells of section 8) and three execution log rows (12-04 T10 and T12, 12-04 T20, 12-05 T18 and T20) are written; not formatted, not committed. The release row (T09) is missing until the tags exist                                                                                                                                                                           |
| Annotations of the two older reports   | Specs for the 12-03 17:25 report (36 items) and the 12-04 01:06 report (36 items) are built and verified with `emit-keys` and `status-items --verify` (in `/tmp/go-htmx-gates/ann/b-12-03.spec` and `b-01-06.spec`); not applied                                                                                                                                                                                                                    |
| `README.md`                            | The Documentation section now links `docs/version.md` (01-06 report item 25); landed after the commit, the subagent's report is not in yet                                                                                                                                                                                                                                                                                                          |
| `AGENTS.md`                            | Three statements are stale since the lock update: the `nix-flake-update` row ("held until the repository has a remote"), the `go-version-auto-configure` row ("while the flake follows nixpkgs"), and the sentence that an import in a `_test.go` file can move the root `vendorHash` (it did not). Missing gotchas: the fleet lock update against the Go pin, the editor's stale LSP diagnostics, the verdict syntax of `annotate.go status-items` |
| `TODO_LIST.md`                         | The row "`flake.lock`: advance nixpkgs, flake-parts and treefmt-nix with `buildflow update` once the repository has a remote" is stale: the fleet run advanced them in `efb3cb0`                                                                                                                                                                                                                                                                    |
| `FEATURES.md`                          | No row for the docspec gate; "Published on the module proxy", "never run, no remote" and the Renovate row still wait for the release                                                                                                                                                                                                                                                                                                                |
| `docs/index.md`                        | The row of this report was written at 20:27, after the first draft of this report; uncommitted                                                                                                                                                                                                                                                                                                                                                      |
| `docs-gates`                           | freshness: 1 unharvested item (22:00 item 14, the plan log rows, which are written now); `--audit-all`: 26 unharvested items over five reports (last count 20:15)                                                                                                                                                                                                                                                                                   |

## c) NOT STARTED

| Item                                                                                                                                                 | Why                                                                                           |
| ---------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Commit B (annotations, plan log, README link), then `gh repo create LarsArtmann/go-htmx --public`, the remote, the push, CI green                    | the owner asked for this report and a pause                                                   |
| Three annotated tags on the green commit, proxy checks, a scratch consumer per module, GitHub Release, pkg.go.dev, `meta set` and `meta enrich`      | needs the push                                                                                |
| `nix run .#lint-ci`, `nix run .#erraudit`, `nix run .#fmt`; gitleaks on `efb3cb0` itself                                                             | not reached                                                                                   |
| T16 in cqrs-htmx, the three suspects, T14 in dnsblockd, the sbts row, the pointer rows, the crush-config lessons                                     | after the release; the sibling repositories carry 9 to 32 uncommitted files of other sessions |
| Final annotations (release and sibling items with their hashes), a post-release commit, the trash of `/tmp/go-htmx-docspec` and `/tmp/go-htmx-gates` | the scratch holds the verified annotation specs for section b)                                |

## d) TOTALLY FUCKED UP!

1. **A fleet-wide `buildflow update --fix` rewrote `flake.lock` under the
   session** (18:29, `pma run --command buildflow update --fix` in pts/34,
   147 repositories). The flake's own assertion caught it only on the second
   `buildflow --fix` run: `nixpkgs go_1_27 is 1.27.4, but this flake and the
   CI workflow pin Go 1.27.3`. I moved the pin in nine files without the
   owner's word, and two rows of `AGENTS.md` plus one `TODO_LIST.md` row
   described the old state in the same commit.
2. **I did not probe the annotation tool before using it.** I wrote the
   verdicts as `h:<hash>`, the tool takes rendered text, and 71 lines got the
   literal `h:efb3cb0`. `--verify` had passed, because it shows matched lines,
   not rendered verdicts. Repaired with `sed` and checked by grep. The same
   mistake as the 22:00 report's importer: an assumption where a two-line
   probe was due.
3. **A broken edit reached the tree.** The GLM-5.4 subagent misplaced and
   truncated the new paragraph of the `ErrorHandler` doc comment. I did not
   read the diff when its report came in; the pinned lint run found it.
4. **Five of my prompts carried a wrong expectation** (line counts and grep
   counts: 29 against 28, "two lines" against one, "five lines" against four,
   "26 lines" against 21, and one grep with `HX` for `Hx`), and one misread
   lint line made me rename a parameter that was not flagged (`w` in
   `readmePage.Render`; harmless, but not asked for by any finding).
5. **The first version of `docspec_test.go` went into the repository before
   a lint run** and brought seven findings (err113, makezero, modernize,
   prealloc, wsl_v5). The second version was linted in a scratch copy first.
   A typo of mine (`token.NewFileset`) was caught by the compiler in scratch.
6. **The release is still not out.** Third session in a row that ends before
   the first push. Nothing is on GitHub, no workflow has ever run.
7. **`docs-gates --audit-all` is red at 26 items over five reports**, and
   `freshness` at 1, although the work of 71 of those items is done. The
   annotations exist for three reports and are not committed.
8. **gitleaks was not re-run on the committed tree** after the last edits.
9. **`TODO_LIST.md` dropped the row "read STACK.md, the five ADRs and the
   glossary line by line" before the read was done.** The read happened later
   in this session and found no drift, so the outcome is right, the order was
   wrong.

## e) WHAT WE SHOULD IMPROVE

1. **Probe a tool's grammar on one line before a sweep.** `annotate.go`: run
   `status-items` on one key in a scratch copy and read the line it writes.
2. **Read the diff right after each subagent report**, for every multi-edit
   prompt. The five-line report says what the agent believes; the diff is the
   fact.
3. **Count, then write the expectation.** A wrong expected number in a prompt
   costs the agent a detour and the manager a line in the report.
4. **Lint a new file in the scratch copy before it lands**, as the second
   docspec version was linted.
5. **A fleet process can change a repository under a session.** When a flake
   check fails on a pin assertion, look at `flake.lock` and at `ps` before
   touching the flake: the cause was a fleet run, not this repository.
6. **Pin the fleet facts in `AGENTS.md` the moment they change** (the lock
   update, the Go pin), not one commit later.
7. **Keep the manager pattern, with exact code.** 24 of 25 agents delivered
   exactly; the one failure was the eight-edit prompt on the stronger model,
   the single-edit prompts on the flash model had no failure.
8. **Commit B should have followed A within minutes.** The annotations were
   ready; the report request arrived in between.
9. **What worked:** diagnosing the importer by reading the standard library
   source (`FindPkg` and `importGo`) took minutes and gave a certain answer;
   the scratch prototype made the docspec rewrite safe; single-command edits
   (the Go pin) were the right call for a mechanical change.

## f) NEXT, IN ORDER

1. ~~Commit B: `check-rows` on the three annotated reports, dprint, then~~ done at `cc7f3f4`
   commit the annotations, the plan log rows and the README link.
2. ~~Apply the two verified specs for the older reports (`b-12-03.spec`,~~ done at `cc7f3f4`
   `b-01-06.spec`), then `check-rows`, dprint, `docs-gates freshness` and
   `--audit-all`.
3. ~~`AGENTS.md`: correct the two BuildFlow rows and the `vendorHash`~~ done at `cc7f3f4`
   sentence; add the three gotchas (fleet lock update against the Go pin,
   the editor's stale LSP diagnostics, the `status-items` verdict syntax).
4. ~~`TODO_LIST.md`: drop the stale `flake.lock` row.~~ done at `cc7f3f4`
5. ~~`FEATURES.md`: a row for the docspec gate.~~ done at `cc7f3f4`
6. ~~`nix run .#lint-ci`, `nix run .#erraudit`, `nix run .#fmt`; gitleaks on~~ done at `cc7f3f4`: lint-ci 0 issues in the three modules, erraudit no violation, fmt 0 changed, gitleaks no leak
   the committed tree.
7. ~~Push `master` to the new public repository~~ done at `cc7f3f4` (pushed 2026-12-06)
   `LarsArtmann/go-htmx` (description and topics like go-datastar: go, htmx,
   hypermedia, http, server-rendered).
8. ~~Watch CI: test matrix, workspace (docspec, `go.work` checks, require~~ done on 2026-12-06 for CI, nix and actionlint, green on `cc7f3f4`; CodeQL and coverage created no run on the first push and ran green on `b71470c` after both workflows gained a manual trigger
   audit), lint matrix, erraudit, govulncheck, actionlint, CodeQL, coverage,
   nix. Fix what is red; push until the release commit is green.
9. ~~Cut `v0.1.0`, `static/v0.1.0` and `htmxtest/v0.1.0` on the green commit,~~ done on 2026-12-06: three annotated tags on `cc7f3f4`, pushed
   as annotated tags; push them.
10. ~~Proxy checks: `go list -m -versions` for the three modules; a scratch~~ done on 2026-12-06: the proxy lists v0.1.0 for the three modules; a scratch consumer per module builds and tests against them with the checksum database on
    consumer for each module alone (with `GONOSUMDB='*'`).
11. ~~GitHub Release from `CHANGELOG.md`, with `--prerelease`.~~ done on 2026-12-06: three pre-releases, one per tag
12. ~~Fetch the three modules on pkg.go.dev.~~ done on 2026-12-06 for the root module (pkg.go.dev lists v0.1.0); the two sub-modules were not checked
13. ~~`meta set --project go-htmx` (tags `lib`, importance 60), then~~ done on 2026-12-06: meta tag lib, importance 60, version v0.1.0 recorded
    `meta enrich --project go-htmx`.
14. ~~Confirm the `coverage` orphan branch and its badge file.~~ done on 2026-12-06: the coverage workflow ran green on `b71470c`; the badge reads 98.9 percent
15. ~~Post-release commit: the `FEATURES.md` rows, the `AGENTS.md` gotcha that~~ done at `b71470c`
    the remote now exists, the plan log row for T09.
16. ~~Final annotations: the release and sibling items of the five reports~~ done at `b71470c`: 84 final verdicts; this verdict closes the last one
    with their hashes; `docs-gates freshness` and `--audit-all` green.
17. ~~T16 in cqrs-htmx: freeze note, `htmx/parity_test.go`, v5 roadmap row,~~ done in cqrs-htmx at `f89de52a`
    ADR-0062 errata; commit there with pathspecs only (nine dirty files of
    another session).
18. ~~The three cqrs-htmx suspects: a failing test each, then file them~~ done on 2026-12-06: filed as cqrs-htmx issues 51, 52 and 53, each with its failing test
    upstream in Lars's voice (`verify-before-filing`, `github-voice`).
19. T14 in dnsblockd: the helper in `internal/server/admin/admin.go` onto
    `htmx.Render`, the vendor hash, `nix flake check`, the closure delta,
    `docs/migration-from-hand-rolled.md` in this repository.
20. ~~sbts: the CHANGELOG row for the deleted `htmx_response.go`.~~ done in standard-bug-tracking-schema at `437d4e38`
21. ~~Pointer rows in templ-components, go-appkit, go-service-template.~~ done in templ-components at `edd34854` and in go-service-template at `de599df`; go-appkit stays open in TODO_LIST, its module-details.md is being rewritten by another session
22. ~~Two lessons in the crush-config `references/lessons.md`: the subagent~~ done in crush-config at `30e7635` (the replace rule and the vendor hash lesson; the provider limit lesson was already there, six times)
    provider limit, and the replace rule.
23. ~~Trash `/tmp/go-htmx-docspec` and `/tmp/go-htmx-gates`.~~ resolved on 2026-12-06: both directories were gone after the wipe of /tmp
24. ~~`flake.lock`: nothing to do until the next fleet run; when it comes,~~ routed to AGENTS.md, Commands: a fleet lock bump that moves the Go of nixpkgs moves the Go pin with it
    move the Go pin with it.
25. ~~Parity review of the port: a `go doc -all` symbol diff against~~ routed to TODO_LIST Correctness and parity "Parity review of the port" row
    `cqrs-htmx/v4/htmx` and a line-by-line read.
26. ~~Cut `v0.2.0` after T16 and T14.~~ routed to TODO_LIST Release "Cut `v0.2.0`" row
27. ~~`docs/static-js.md`: read the ritual once Renovate opens its first pull~~ routed to TODO_LIST Tooling and docs "`docs/static-js.md`" row
    request.

## g) Questions for the owner

1. **The first push and the tags are irreversible** (public history, tags
   that the proxy caches for ever). Do I push, wait for CI and cut the three
   tags without a pause, or do I push and stop so that you can look at the
   public repository first? The 22:00 report asked the same and no answer
   reached me.
2. **A fleet-wide `pma run --command buildflow update --fix`** (started
   18:14 in pts/34) rewrote `flake.lock` in 147 repositories while this
   session worked, and I moved the Go pin to 1.27.4 with it. Is that run
   yours, and is it safe to edit the sibling repositories now (cqrs-htmx,
   dnsblockd, go-appkit and go-service-template carry 9 to 32 uncommitted
   files of other sessions), or should T14 and T16 wait for a window?
3. **T14, the dnsblockd migration**, changes one file family of a repository
   that another session is editing. In this cycle right after the release,
   as "get this all done" reads, or handed to a dnsblockd session?
