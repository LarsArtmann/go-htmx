# TODO_LIST

Short- and mid-term work. Status: `[ ]` open, `[x]` done. Items marked O1, O2, O5 wait on an owner answer.

## Owner questions

- [ ] O1: create `LarsArtmann/go-htmx` on GitHub, private or public? Every push, proxy check and release below waits on it.
- [ ] O2: confirm or flip the four design defaults in `docs/design/render-and-error-contract.md` (D4 24-hour cache and `?v=` tag, D5 one redirect guard, D6 plain 500 on a failed render, D7 `ErrorHandler(cfg)` closure). Each flip is one constant, one test and one doc paragraph.
- [ ] O5: may sessions edit the sibling repositories (sbts was edited under this open question: its stranded `htmx_response.go` is deleted and staged, with a CHANGELOG row still to add)?
- [ ] O4: importance of `go-htmx` in `meta` (40 was a guess); also decide whether its tags become `lib,go,http,htmx,templ,sdk` instead of `lib`.

## Release

- [ ] Decide whether the `htmxtest` vendor hash tax is accepted, or the flake vendors differently: because `htmxtest` requires the root through a directory replace, every root source edit can move `htmxtestVendorHash`.
- [ ] Correct the T20 row in the plan log to match what was actually re-run after the last lint edits.
- [ ] Commit the tree with a detailed message (the owner's word needed), then after O1 create the remote, push, confirm CI is green, and run the proxy checks for both tags.
- [ ] Cut v0.1.0 locally with the go-release skill: annotated `v0.1.0` and `static/v0.1.0` on one commit; the proxy check stays open until O1.
- [ ] `go list -m github.com/larsartmann/go-htmx@v0.1.0` resolves on the proxy; build a scratch consumer module against it.
- [ ] `meta enrich --project go-htmx` once the tags exist.
- [ ] Replace `htmxtest/go.mod`'s `v0.0.0` require of the root with the real version at each release, then cut `v0.2.0`, `static/v0.2.0`, `htmxtest/v0.2.0` after the parity test and the dnsblockd migration land.
- [ ] Add a `docs/version.md` stating the lockstep per-module tags.
- [ ] Check the coverage badge wiring: `.gitignore` ignores `/coverage` inside the BuildFlow-managed block; the badge lands as `coverage-badge.json` on the orphan branch.

## Verification tail

- [ ] Triage the 72 buildflow warnings: fix or record each as a deliberate non-fix in `AGENTS.md`.
- [ ] Check that `.config/metadata.yaml` belongs in git (go-datastar keeps it).
- [ ] erraudit per module with the CI flags, `govulncheck`, `gitleaks detect`: clean. Not run yet.
- [ ] golangci-lint v2.14.0 with a fresh `GOLANGCI_LINT_CACHE`: 0 issues over all three modules (BuildFlow ran the installed 2.15.0).
- [ ] Confirm the flake devShell pins Go 1.27.3 and golangci-lint v2.14.0.
- [ ] Example test for every README snippet.
- [ ] Re-run the drift check when `go-error-family` becomes a direct require (`stack-drift-check.sh`).

## Correctness and parity

- [ ] Decide the `Render` contract: it writes the response and returns the error today; pick one channel.
- [ ] Recorder-only `Serve` variant so examples need no `noopTB` stand-in.
- [ ] Turn `embeddedExtensions()` back into a package-level value behind a documented `nolint`, or a `sync.OnceValue`, instead of a map allocation per call.
- [ ] Review the ported code myself against the parity list, not only the agent's report: a `go doc -all` symbol diff against `cqrs-htmx/v4/htmx`, and a line by line read of the ported files.
- [ ] Read STACK.md, the five ADRs and the glossary line by line and fix drift against the final API (today only the backticked identifiers were checked against `go doc`).
- [ ] T16 in cqrs-htmx after publishing: freeze note, parity test, v5 roadmap row, ADR-0062 errata (needs O1 and O5).
- [ ] T14 after publishing: the dnsblockd migration with its closure delta and the worked-example doc (needs O1 and O5).
- [ ] Verify the three cqrs-htmx suspects with a failing test each (`sanitizeRedirectURL` accepts backslashes, serves a fragment to boosted navigations, drops the query string), then file them upstream in Lars's voice. Nothing is filed; none is proven.
- [ ] Review the flash text for a failed render: `SafeDetail` sends the go-error-family default message of a Corruption error into the flash region. Decide whether a render failure deserves its own public sentence.
- [ ] Decide whether `htmxtest` also takes Ginkgo, or stays on stdlib plus `testing` (it takes no gomega today).
- [ ] Decide B10: does `static` ship the `loading-states` extension (`accountability-system` uses it)?

## Fleet pointers (need O5)

- [ ] Pointer rows in templ-components, go-appkit and go-service-template that name this library, so the next project's discovery finds it.

## Community files and docs

- [ ] A `CONTRIBUTING.md` written for this repo: the buildflow-generated one tells readers to run `golangci-lint run` directly, against the house rule.
- [ ] Record the flash-provider lesson (one provider move, then do the work) in the crush-config lessons file.
- [ ] CODE_OF_CONDUCT and SUPPORT: adapt go-datastar's files to go-htmx (CONTRIBUTING and SECURITY exist).
- [ ] Update `docs/static-js.md` step 6 once `renovate.json` has run its first time: the ritual starts from the Renovate PR.
- [ ] Add a CHANGELOG row in sbts for the deleted `htmx_response.go` (needs O5).
- [ ] Keep `go.work.sum` tracked so CI's workspace mode works (mirrors go-datastar); it is staged with `git add -f`.
- [ ] Look at the plan's mermaid PNG once, or drop it; render the HTML brief in a browser when one is available.
- [ ] Trash the `/tmp` scratch of both sessions (`/tmp/go-htmx-*`, `/tmp/scope_apps.txt`).
- [ ] Website, demo video and a `go-htmx` skill after v0.2.0 (plan B9, see ROADMAP).
