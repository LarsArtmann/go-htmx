# TODO_LIST

Short- and mid-term work. Status: `[ ]` open. A row whose fix lands in another repository carries `(repo: <name>)`. Rewritten on 2026-12-06 after the v0.1.0 release; the rows it removed are done and live in `CHANGELOG.md`, `AGENTS.md` and the status reports.

## Release

- [ ] Cut `v0.2.0` after T14 lands: bump the three sibling requires with `go mod edit -require` (`docs/version.md`).
- [ ] Confirm the `coverage` orphan branch and its badge file after the first run of the coverage workflow (`.github/workflows/coverage.yml`).

## Correctness and parity

- [ ] Parity review of the port: a `go doc -all` symbol diff against `cqrs-htmx/v4/htmx`, and a line-by-line read of the ported files against the parity list (`render.go`, `response.go`, `redirect.go`, `errors.go`, `asset.go`).

## Other repositories

- [ ] (repo: dnsblockd) T14: migrate the hand-rolled helper in `internal/server/admin/admin.go` to this library. It is a flake-coordinated dependency (a flake input pinned to `v0.1.0`, the lock, `scripts/check-vendor-hash.sh --fix`, `check-lockstep`); the runbook is `docs/planning/2026-12-06_T14-dnsblockd-runbook.md` and the migration doc ships with it.
- [ ] (repo: go-appkit) Pointer row for this library in `docs/agents/module-details.md`, next to the `templ-components/htmx` row; the file was being rewritten by another session on 2026-12-06.

## Tooling and docs

- [ ] Review the two pull requests Dependabot opened on its own on 2026-12-06: #1 (minor and patch module updates; its nix job is red until the `htmxtestVendorHash` moves) and #2 (a major bump of the CodeQL action).
- [ ] `docs/static-js.md`: read the ritual once Renovate opens its first pull request, and correct it if the pull request does more than bump the constant.
