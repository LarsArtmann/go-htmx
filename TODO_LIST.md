# TODO_LIST

Short- and mid-term work. Status: `[ ]` open. A row whose fix lands in another repository carries `(repo: <name>)`. Rewritten on 2026-12-06 at 18:35 from the status report of that time; the rows it removed are done and live in `CHANGELOG.md`, `AGENTS.md` and the status reports. Long-term ideas stay in `ROADMAP.md`.

## Release

- [ ] Cut `v0.2.0` after T14 lands; it carries the redirect rewrite of `24ddc7f`. Bump the three sibling requires with `go mod edit -require` (`docs/version.md`).
- [ ] Decide when a release stops being a pre-release: only pre-releases exist, so GitHub shows no latest release.

## Correctness and parity

- [ ] Parity review of the port: a `go doc -all` symbol diff against `cqrs-htmx/v4/htmx`, and a line-by-line read of the ported files against the parity list (`render.go`, `response.go`, `redirect.go`, `errors.go`, `asset.go`).
- [ ] Run the full gate set on the final tree: a full `buildflow`, then codespell, gitleaks and markdown-lint. The last full run was on 2026-12-05; CI has none of the three.
- [ ] The lint sandbox of the flake: `nix run .#lint-ci` fails with typecheck errors because it cannot read `go-logr` sources under `/mnt/buildcache/go-mod`. Fix the mount or record it in `AGENTS.md`.
- [ ] Re-measure the "BuildFlow findings that stay" table in `AGENTS.md`; its counts are dated 2026-12-05.
- [ ] Check `STACK.md` against the applied meta state (tag lib, importance 60, version v0.1.0).

## Other repositories

- [ ] (repo: dnsblockd) T14: migrate the helper in `internal/server/admin/admin.go` to this library, from `docs/planning/2026-12-06_T14-dnsblockd-runbook.md`, in a clone on a quiet box. It is a flake-coordinated dependency (two flake inputs, the lock, the vendor hash, `check-lockstep`, VM tests in `nix flake check`). It brings a behaviour change: a boosted navigation gets the full page from `htmx.Render` where the local helper sent the fragment. Record the closure delta (2248 lines of `go mod graph` before), write `docs/migration-from-hand-rolled.md` here, and correct the runbook where the first build disagrees with it.
- [ ] (repo: go-appkit) Pointer row in `docs/agents/module-details.md`, anchored on the committed version of the file, once another session stops rewriting it.
- [ ] (repo: templ-components) The commit `edd34854` says the `htmx` module "embeds the script bundle; it is not the vocabulary". Read the module's exports and correct the sentence if it is wrong.
- [ ] (repo: cqrs-htmx) Run `nix run .#test` and `nix run .#check-modules` on `f89de52a` or its successor; only the root module race tests and the two layer gates ran.
- [ ] (repo: cqrs-htmx) A conflict marker at `docs/proposals/2026-12-04_owner-decision-packet.md:322` blocks every commit through the hook; the session that owns that file resolves it.
- [ ] (repo: cqrs-htmx) Issues 51 to 53: decide between a v4 patch release with the three fixes and the v5 cutover alone.
- [ ] (repo: crush-config) Four cross-project lessons: a pre-commit hook re-stages a working copy under a private index; CodeQL wants the leading-slash and second-character checks in one expression; Dependabot switches itself on for a new public repository; two path-filtered workflows did not run on a repository's first push. Reword the lessons commit `30e7635` to the "Lesson: ..." convention while it is unpushed.
- [ ] Push the sibling commits once the owner says so (cqrs-htmx, sbts, templ-components, go-service-template, crush-config).
- [ ] Re-run the hooks of the commits that bypassed them (cqrs-htmx `f89de52a`, sbts `437d4e38`, templ-components `edd34854`) on a quiet box, or accept them.

## Tooling and docs

- [ ] Dependabot pull request #1 (two module updates, red nix job): read the log, refresh `htmxtestVendorHash` on the branch, merge or close.
- [ ] Dependabot pull request #2 (CodeQL action 3 to 4, red codeql job): read the action's breaking changes, merge with the workflow changes or close.
- [ ] Dependabot switched itself on for this repository; write a `dependabot.yml` so the config is in the repository, and confirm the Renovate app runs here too (`renovate.json` has regex managers only).
- [ ] Fetch pkg.go.dev for `static/v0.1.0` and `htmxtest/v0.1.0` through the badge endpoint; only the root module was checked.
- [ ] Archive the status reports once their items have verdicts: `check-rows --strict`, `bare-rows`, then `git mv` to `docs/status/archived/` with a manifest. Close the task table of the plan (T14 open, the rest executed).
- [ ] `.github` parity with go-datastar: issue templates, pull request template, discussion templates; the CHANGELOG link definitions for `[Unreleased]` and `[0.1.0]`.
- [ ] Branch protection on `master` with `CI` and `nix` required; gitleaks and codespell jobs in CI, or a note in `AGENTS.md` that buildflow owns them locally.
- [ ] `docs/static-js.md`: read the ritual once Renovate opens its first pull request, and correct it if the pull request does more than bump the constant.
- [ ] Read the plan's mermaid graph and the HTML brief in a browser once one is available.
- [ ] After the next release, `meta enrich` again; give the project a domain in meta.
