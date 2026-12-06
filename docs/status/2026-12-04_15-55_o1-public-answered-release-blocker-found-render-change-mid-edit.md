# Status 2026-12-04 15:55: O1 answered (public), release blocker found, Render contract change left mid-edit

Scope: the session of 2026-12-04, 14:23 to 15:55 CET. It rests on what this
session ran and read.

**The tree is red right now.** HEAD is `34027cc` (the auto-commit daemon
committed the staged work of the 11:51 report as `e6a3ba2` at 13:50 and
`34027cc` at 14:25). On top of it three files are modified and uncommitted:
`render.go`, `errors.go`, `errors_test.go`. The library builds (`go build`
exit 0 over the three modules). The root test package and the `htmxtest` test
package do not compile, because `WithErrorHandler` was removed from the
library and four test files still use it or expect the old failure text. The
report request arrived in the middle of that change. Nothing was committed,
tagged or pushed by this session.

The owner answered O1 (public) and wrote "just do it all as superbly as you
can". Nothing of the release has happened yet: no repository, no remote, no
tag.

## a) FULLY DONE

All gates below ran on `34027cc`, before the three edits. They say nothing
about the current tree.

| Area                        | What                                                                                                                                                                                                                                                                                               | Evidence                           |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------- |
| Tree state                  | Verified clean at `34027cc`, no remote, no tags                                                                                                                                                                                                                                                    | `git status`, `git tag -l`         |
| `buildflow --fix`           | 136 steps: 136 success, 0 failed, 7 skipped by config. The `vulnix` skip is accepted. `nix-flake-check` green (68.6 s), `nix-build` green, `test-race` green (208.8 s), `test-coverage` green, `erraudit` green, `govulncheck` green. Exit 69 only because `docs-gates` reports two errors (see b) | `/tmp/go-htmx-gates/buildflow.log` |
| golangci-lint v2.14.0       | Fresh `GOLANGCI_LINT_CACHE`, `GOWORK=off`, one run per module: exit 0 in `.`, `./static`, `./htmxtest`. The warnings the editor showed on `render.go` were stale                                                                                                                                   | `/tmp/go-htmx-gates/lint-*.log`    |
| Release evidence            | go-datastar's published go.mod files fetched from the proxy: root `v0.7.0` requires `static v0.7.0` and carries `replace ... => ./static`; `datastartest v0.7.0` requires `go-datastar v0.7.0` and carries two relative replaces. `static` resolves to `v0.8.0`                                    | `go mod download -json`            |
| Fleet doctrine read         | go-release skill (multi-module reference, quick reference, `pre-release-check.sh`), go-modularize "Version Train" section, buildflow skill                                                                                                                                                         | skill files                        |
| go-error-family probed      | `Message()` gives the text without the `[family:code]` prefix that `Error()` adds; built-in message templates exist for operator codes (`timeout`, `conflict`, `db.*`, `file.*`) and are not written for web readers                                                                               | `go doc`, a scratch program        |
| O2 decided (code half done) | D4 (24 h cache, `?v=`), D5 (one guard) and D7 (`ErrorHandler(cfg)` closure) are kept. D6 is flipped: `Render` writes one complete response on success and nothing on failure, and returns the error coded `htmx_render_failed`; the `WithErrorHandler` option is gone                              | `render.go`                        |
| Flash text (code half done) | `ErrorConfig` gains `Detail func(error) string` (nil means `SafeDetail`). `SafeDetail` now answers a failed render with "The page could not be displayed. Reload the page." and a client fault with its message, without the `[family:code]` prefix                                                | `errors.go`                        |
| Tests, partly               | `errors_test.go`: flash table expects the message without prefix and has a new entry for the render failure; browser entry for an auth error expects the message; new spec "lets Detail choose the text"                                                                                           | `errors_test.go`                   |

## b) PARTIALLY DONE

| Item                               | What is missing                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `errors_test.go`                   | Lines 310 to 317: the `SafeDetail` table still expects `[rejection:decode_failed] ...` and `[rejection:unauthorized] ...`. Two block replacements failed in the edit tool on text that looked identical; not retried line by line. Three planned entries are not written: the render sentence, the render code behind another code, a render failure given a client status                                                                                                                                                                                                                                                   |
| `render_test.go`                   | Untouched. Still compiles against `WithErrorHandler` (line 233) and expects `failed to render page` in four specs (lines 182, 200, 217, 290). Planned: a writer that records `WriteHeader` and `Write` calls, one table "a failed render writes nothing and returns the classified error" with five entries, one spec that answers the returned error through `ErrorHandler`                                                                                                                                                                                                                                                 |
| `example_test.go`                  | Line 141 still passes `htmx.WithErrorHandler(itemsError)`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `htmxtest/e2e_test.go`             | Line 30 still uses `htmx.WithErrorHandler`. Also: the handler sets the `itemsLoaded` trigger after `Render` wrote the body (line 44), so in a real server the header never leaves; the recorder based test cannot see it                                                                                                                                                                                                                                                                                                                                                                                                     |
| `doc.go`                           | Line 33 still documents the hook and the plain 500                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| Docs for the contract              | README (snippet lines 63 to 67, paragraph 73, table 102), design record D6 and D7, `AGENTS.md` D6 line, `CHANGELOG.md` line 30, `FEATURES.md` line 16, `docs/DOMAIN_LANGUAGE.md`, ADR 0005: all still describe the hook and the plain 500                                                                                                                                                                                                                                                                                                                                                                                    |
| `docs-gates`                       | Red on `34027cc`. `freshness`: 8 items of the 11:51 report's section f) are not reflected in `TODO_LIST.md` or `ROADMAP.md`. `audit-all`: red, output not read yet. This report adds items of the same kind                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Buildflow warnings                 | 47 remain on `34027cc`, none recorded as a deliberate non-fix yet: go-version patch pins in the workflows (8), `brandid` swap hazards on same typed string parameters (19), `library-policy` recommending `httputil` (8, the root stays free of it by ADR 0003), `lychee` on the pkg.go.dev badge (404 until published), three flake inputs behind their refs (held because there is no remote), `art-dupl` in `method_override_test.go` (2), `nix-checker` on the two inlined vendor hashes (3), `erraudit` "bare error interface" in `htmxtest/render.go` (2), `go-auto-upgrade` on the nil guard in `wrapRenderWrite` (1) |
| `htmxtestVendorHash`, `vendorHash` | Valid for `34027cc`. Every root source edit after it can move `htmxtestVendorHash`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |

## c) NOT STARTED

| Item                                                                                                                                          | Why                                               |
| --------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| Sibling versions in `go.mod` (the release blocker, see d1)                                                                                    | Found at 14:30, not yet fixed                     |
| Boundary tests for the versions, CI and flake audit for placeholder versions                                                                  | Not reached                                       |
| GitHub repository, remote, push, CI run, tags, proxy checks, GitHub Release                                                                   | Stopped for this report before the code was green |
| `TODO_LIST.md` rewrite, plan log rows, `docs/index.md` row for this report                                                                    | Not reached                                       |
| actionlint, `buildflow -s securitymd`, `stack-drift-check.sh`, `buildflow -s codespell`, `gitleaks` over the git history, coverage re-measure | Not run this session                              |
| README example tests for the mount snippet, `CDNScriptTag`, `ExtensionHandler`, `ScriptHandler4`                                              | Not reached                                       |
| T16 (cqrs-htmx), T14 (dnsblockd), sbts CHANGELOG row, pointer rows                                                                            | O5 is still open; not touched                     |
| Ginkgo in `htmxtest`, B10, O4 (meta tags and importance)                                                                                      | Owner calls                                       |

## d) TOTALLY FUCKED UP!

1. **The tree was never releasable, and nobody looked.** `go.mod` requires
   `github.com/larsartmann/go-htmx/static v0.0.0-00010101000000-000000000000`
   and `htmxtest/go.mod` requires `go-htmx v0.0.0` plus the same sentinel.
   A consumer ignores `replace` and resolves that version from the proxy:
   every `go get` of this library would have failed with "unknown revision".
   The 11:51 report even planned it that way (its item 20: replace the
   `v0.0.0` "at the next release"). The flake comment says module mode catches
   a missing require; a wrong version is invisible to every local gate because
   the `replace` hides it. Found only because the go-release skill made me read
   the three `go.mod` files before tagging. Tags are immutable: this would
   have been a broken `v0.1.0` forever.
2. **The flash text was bad for readers.** The README wiring sends a failed
   render into the flash as the Corruption default: "Data appears to be
   corrupted. This requires manual intervention." Client faults went out as
   "[rejection:decode_failed] failed to decode request body". The 11:51 report
   listed the flash text as a review item, not as a defect.
3. **The todo row named two tags, not three.** "Cut v0.1.0 locally: annotated
   `v0.1.0` and `static/v0.1.0` on one commit" has no `htmxtest/v0.1.0`.
4. **Process mistake of this session: a contract change left half done.** I
   edited the library and one test file, then the report request came. I
   should have changed library, every test file, the examples and `doc.go` in
   one pass and run `go vet` before anything else. Whether the daemon's build
   gate holds this state uncommitted is not verified.
5. **The edit tool refused a block twice.** The `SafeDetail` table replacement
   failed two times with text that matched what `cat -A` showed. I did not
   find the cause; the fix is one entry per edit, with a single line as anchor.
6. **`docs-gates` has been red since the 11:51 report was committed**, and
   nobody ran it before the daemon picked the report up. buildflow exits 69
   on it.
7. **Measured, then edited, again.** The lint and buildflow numbers above are
   for `34027cc`. The current tree has none of them. This is the 11:51 report's
   mistake 9, repeated.
8. **`rg -r` was blocked by a host hook.** A shell command used ripgrep's
   replace flag to extract a JSON field; the hook reports this as the third
   strike on this host. Use `grep -o` and `cut`.
9. Environment, not caused here: the editor's diagnostics are stale for the
   whole session (gopls claims `github.com/larsartmann/go-htmx is not used in
   this module` for `htmxtest`, which is false).

## e) WHAT WE SHOULD IMPROVE

1. **Read every `require` of a sibling before the first tag of a multi-module
   repo.** Then make the mistake impossible: a test that fails on a
   placeholder or pseudo-version, on more than one version across the three
   modules, and on a sibling require without its relative replace.
2. **Finish a contract change in one pass**, then `go vet ./... ./htmxtest/...`
   before the next thought.
3. **Write the release model down before the first push.** It decides the CI
   shape: the go-datastar model (replaces in `go.mod`, real versions, one
   commit, three tags) keeps every gate green before and after a release; the
   fleet's Version Train (replace-free `go.mod`, replaces in `go.work`) makes
   the per-module legs red between releases.
4. **Run `docs-gates` before a status report is committed**, or exempt its
   next-step list from the freshness check.
5. **A report starts with `git status` and a compile check**, and states both
   in its first paragraph.
6. **When a block edit fails once, switch to single-line anchors.** A second
   attempt with the same block wastes a round trip.

## f) NEXT, IN ORDER

~~1. `errors_test.go`: fix lines 310 to 317, add the three entries.~~ done at `efb3cb0`
~~2. `render_test.go`: the five-entry failure table and the `ErrorHandler` spec.~~ done at `efb3cb0`
~~3. `example_test.go` line 141 and `htmxtest/e2e_test.go` line 30; move the~~ done at `efb3cb0`
`itemsLoaded` trigger before `Render` in the e2e handler.
~~4. `doc.go` line 33.~~ done at `efb3cb0`
~~5. `go vet ./... ./static/... ./htmxtest/...`, then `go test ./... ./static/... ./htmxtest/... -race -count=1`.~~ done at `efb3cb0`
~~6. README: handler snippet without the hook (`itemsError(w, r, err)`), line 73, table line 102, the flash sentence.~~ done at `efb3cb0`
~~7. Design record: D6 rewritten, D7 gains `Detail`, rows for the flash text and the release model; ADR 0005, `FEATURES.md` line 16, `CHANGELOG.md` line 30, `docs/DOMAIN_LANGUAGE.md`.~~ done at `efb3cb0`
~~8. `AGENTS.md`: the D6 line, the release model, the gotchas.~~ done at `efb3cb0`
~~9. `go.mod` files: `go mod edit -require` for the three sibling requires to `v0.1.0`; `GOWORK=off go mod tidy -diff` per module.~~ done at `efb3cb0`
~~10. `module_boundary_test.go`: one release version per sibling require, one version across the three modules, a relative replace for every sibling require.~~ done at `efb3cb0`
~~11. `ci.yml` "Replace directive audit" and the flake `test` app: also fail on `00010101000000`, `v0.0.0` and any pseudo-version.~~ done at `efb3cb0`
~~12. `buildflow -s nix-hash-fix --fix` for both vendor hashes after the `go.mod` edits.~~ done at `efb3cb0`
~~13. `nix flake check` on the final tree.~~ done at `efb3cb0`
~~14. Pinned lint v2.14.0 with a fresh cache, erraudit v0.8.0 with the CI flags, per module.~~ done at `efb3cb0`
~~15. `buildflow --fix` again; record the remaining warnings in `AGENTS.md` as deliberate non-fixes or fix them.~~ done at `efb3cb0`
~~16. Rewrite `TODO_LIST.md`: close the 14 rows of the 11:51 report and this session's.~~ done at `efb3cb0`
17. ~~Plan log: correct the T20 row (lines 563 to 564), add the rows for 12-04.~~ done at `cc7f3f4`
~~18. `docs/index.md`: the row for this report.~~ done at `efb3cb0`
19. ~~`docs-gates freshness` and `audit-all` green.~~ done at `b71470c`; the battery is green in the commit that carries this verdict
~~20. actionlint, `buildflow -s securitymd`, `stack-drift-check.sh`, `buildflow -s codespell`.~~ done at `efb3cb0`
~~21. `gitleaks detect --redact` over the git history, not `--no-git`: the whole history goes public.~~ done at `efb3cb0`
~~22. Coverage per module, re-measured on the final tree.~~ done at `efb3cb0`
~~23. README example tests for the mount snippet, `CDNScriptTag`, `ExtensionHandler`, `ScriptHandler4` with the htmx 4 note.~~ done at `efb3cb0`
~~24. Commit with a detailed message.~~ done at `efb3cb0`
25. ~~Check the name is free, then `gh repo create LarsArtmann/go-htmx --public` with a description and topics like go-datastar; add the remote; push `master`.~~ done on 2026-12-06: the repository exists and `cc7f3f4` is pushed
26. ~~Watch CI: test matrix, workspace, lint, erraudit, govulncheck, actionlint, codeql, coverage, nix.~~ → routed to TODO_LIST Release "Publish and release v0.1.0" row
27. ~~Fix what CI shows red; push until the release commit is green.~~ done on 2026-12-06: `cc7f3f4` is green in CI, nix and actionlint; CodeQL and coverage get a manual trigger
28. ~~Cut `v0.1.0`, `static/v0.1.0`, `htmxtest/v0.1.0` on that commit; push the tags.~~ done on 2026-12-06: three annotated tags on `cc7f3f4`, pushed
29. ~~Proxy checks: `go list -m -versions` for the three modules; a scratch consumer for each module alone.~~ done on 2026-12-06: the proxy lists v0.1.0 for the three modules; a scratch consumer per module builds and tests against them
30. ~~GitHub Release with the notes from `CHANGELOG.md`.~~ done on 2026-12-06: three pre-releases, one per tag
31. ~~Fetch the three modules on pkg.go.dev.~~ done on 2026-12-06 for the root module; the two sub-modules were not checked
32. ~~README Install paragraph: drop "until then use a `replace`".~~ done at `efb3cb0`
33. ~~`meta enrich --project go-htmx`.~~ done on 2026-12-06: meta enrich recorded version v0.1.0
34. ~~T16 in cqrs-htmx: freeze note, parity test, v5 roadmap row, ADR-0062 errata.~~ done in cqrs-htmx at `f89de52a`
35. T14: the dnsblockd migration with its worked-example doc.
36. ~~sbts CHANGELOG row; pointer rows in templ-components, go-appkit, go-service-template.~~ done in standard-bug-tracking-schema at `437d4e38`, in templ-components at `edd34854` and in go-service-template at `de599df`; go-appkit stays open in TODO_LIST
37. ~~Verify the three cqrs-htmx suspects with a failing test each, then file them.~~ done on 2026-12-06: filed as cqrs-htmx issues 51, 52 and 53, each with its failing test
38. ~~Fleet lesson for crush-config: go-release and go-modularize forbid replaces in a published `go.mod`, go-datastar ships with them and resolves; one rule is needed.~~ done in crush-config at `30e7635`: the replace rule and the vendor hash lesson
~~39. `docs/static-js.md` step 6 after Renovate's first run.~~ done at `efb3cb0`
~~40. `triggerEnvelopeOverhead`: 5 instead of 7, or a comment that says why 7.~~ done at `efb3cb0`
41. ~~Confirm the `coverage` orphan branch appears after the first push.~~ done on 2026-12-06: the coverage workflow ran green on `b71470c`; the badge reads 98.9 percent
~~42. Decide Ginkgo in `htmxtest`; decide B10 (`loading-states` in `static`).~~ **→ decided on 2026-12-04: htmxtest stays on the standard library (AGENTS.md, Conventions); the loading-states question is routed to ROADMAP.md Waves row B10**
43. ~~O4: meta tags and importance.~~ decided on 2026-12-05: meta tag lib, importance 60
44. ~~Flash-provider lesson in the crush-config lessons file.~~ resolved on 2026-12-06: the lessons file already carried that lesson six times, nothing was added
45. ~~Trash `/tmp/go-htmx-gates`, this session's scratch.~~ resolved on 2026-12-06: the directory was gone after the wipe of /tmp
~~46. Website, demo video and a `go-htmx` skill after v0.2.0.~~ **→ routed to ROADMAP.md Waves row B9**

## g) Questions for the owner

1. **Release model.** ADR 0002 and `AGENTS.md` follow go-datastar: relative
   `replace` directives in `go.mod` on top of real versions, three tags on one
   commit. Its published `v0.7.0` proves that consumers resolve it. The
   go-release and go-modularize skills forbid exactly that and want
   replace-free `go.mod` files with the replaces in `go.work`, released in a
   staircase of three pushes. I was about to keep the go-datastar model and
   add the tests from e1. Keep it, or follow the skills?
2. **O5 is still open.** "Do it all" reads as a yes for editing cqrs-htmx
   (T16), dnsblockd (T14), sbts and the three pointer repos. Nobody touched
   them. Is it a yes?
3. **The Render contract flip and `ErrorConfig.Detail`** are API decisions I
   took alone from "do it all": `Render` returns the error and writes nothing
   on failure, the `WithErrorHandler` option is gone, the caller answers with
   `ErrorHandler`. Finishing it costs about an hour, undoing it about ten
   minutes. Finish, or keep the old hook and the plain 500?
