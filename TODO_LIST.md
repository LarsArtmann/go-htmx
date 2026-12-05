# TODO_LIST

Short- and mid-term work. Status: `[ ]` open. A row whose fix lands in another repository carries `(repo: <name>)`. Rewritten on 2026-12-05 against the tree; the rows it removed are done and live in `CHANGELOG.md` and `AGENTS.md`.

## Release

- [ ] Publish and release `v0.1.0`: create the public repository `LarsArtmann/go-htmx`, push `master`, CI green on the release commit, the three annotated tags (`v0.1.0`, `static/v0.1.0`, `htmxtest/v0.1.0`), proxy checks with a scratch consumer per module, a GitHub Release (`--prerelease`), the pkg.go.dev fetch of the three modules (`docs/version.md`, `CONTRIBUTING.md`).
- [ ] `meta set --project go-htmx`: tags `lib`, importance 60 (the importance 40 was a guess; go-datastar and cqrs-htmx are 63); then `meta enrich` once the tags exist.
- [ ] Cut `v0.2.0` after T16 and T14 land: bump the three sibling requires with `go mod edit -require` (`docs/version.md`).

## Correctness and parity

- [ ] Parity review of the port: a `go doc -all` symbol diff against `cqrs-htmx/v4/htmx`, and a line-by-line read of the ported files against the parity list (`render.go`, `response.go`, `redirect.go`, `errors.go`, `asset.go`).
- [ ] Verify the three cqrs-htmx suspects with a failing test each (`sanitizeRedirectURL` accepts backslashes, serves a fragment to boosted navigations, drops the query string), then file them upstream in Lars's voice. Nothing is filed; none is proven.

## Other repositories

- [ ] (repo: cqrs-htmx) T16: a freeze note on `htmx/`, a test-only parity test against this module, a v5 roadmap row, an ADR-0062 erratum.
- [ ] (repo: dnsblockd) T14: migrate the hand-rolled helper to this library, with its closure delta and the worked-example doc.
- [ ] (repo: sbts) CHANGELOG row for the deleted `htmx_response.go`.
- [ ] (repo: templ-components, go-appkit, go-service-template) Pointer rows that name this library, so the next project's discovery finds it.
- [ ] (repo: crush-config) Two lessons for `references/lessons.md`: the subagent provider limit (one provider move, then the work), and the replace rule (go-release and go-modularize forbid what go-datastar ships).

## Tooling and docs

- [ ] `flake.lock`: advance nixpkgs, flake-parts and treefmt-nix with `buildflow update` once the repository has a remote (`AGENTS.md`, BuildFlow findings that stay).
- [ ] Confirm the `coverage` orphan branch and its badge file after the first push (`.github/workflows/coverage.yml`).
- [ ] `docs/static-js.md`: read the ritual once Renovate opens its first pull request, and correct it if the pull request does more than bump the constant.
