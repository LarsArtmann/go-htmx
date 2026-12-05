# ADR 0002: Three modules, one DAG, lockstep per-module tags

Date: 2026-12-03

Amended 2026-12-04: the sibling requires name the release version from the
first release on, three tests enforce it, and the release model is recorded as
design decision D15 in `docs/design/render-and-error-contract.md`.

This ADR mirrors go-datastar's `docs/adr/002-multi-module-split.md` (repo
go-datastar): same DAG shape, same replace discipline, same lockstep tagging.

## Context

The repo holds three Go modules in one workspace (plan D1;
`module_boundary_test.go`):

| Module   | Path                                      | Purpose                         | Dependencies            |
| -------- | ----------------------------------------- | ------------------------------- | ----------------------- |
| static   | `github.com/larsartmann/go-htmx/static`   | Embedded runtime and extensions | none (stdlib only)      |
| root     | `github.com/larsartmann/go-htmx`          | Protocol, render seam, errors   | static, go-error-family |
| htmxtest | `github.com/larsartmann/go-htmx/htmxtest` | Consumer test helpers           | root, go-error-family   |

go-error-family is the one first-party module the root may require besides its
own static module; it classifies errors for the error contract
(`module_boundary_test.go`, `errorFamilyPath` comment). Test helpers must
never leak into the production dependency graph, and the embedded JS must add
zero Go dependencies for consumers who only want the asset (go-datastar ADR
002, same rationale).

## Decision

`static -> root -> htmxtest` is a strict DAG, no upward edges, no cycles
(`module_boundary_test.go` header comment).

- **Relative `replace` directives for local development.** The root replaces
  `go-htmx/static => ./static`; htmxtest replaces `go-htmx => ..`
  (`go.mod`, `htmxtest/go.mod`). Absolute paths are forbidden: they break every
  other checkout (go-datastar ADR 002, rule 1).
- **Real versions for consumers.** `require` lines carry published versions,
  from the first release on: a consumer ignores the replaces and resolves
  these versions from the module proxy, so a placeholder would break every
  `go get` (amended 2026-12-04; the original text allowed placeholders until
  the first release). The replaces stay in the published `go.mod` files and
  do no harm there, because only a main module's own replaces apply
  (go-datastar ADR 002, "The require versions are the compatibility
  contract; the replaces are the developer convenience"; design record D15).
- **Lockstep per-module tags.** One release cuts `vX.Y.Z`, `static/vX.Y.Z` and
  `htmxtest/vX.Y.Z` on the same commit (plan section 1, errata row on flat
  tags, and the D1 correction). A submodule resolves only from its own
  prefixed tag, so one flat tag cannot version `go-htmx/static`; this matches
  go-datastar, which tags `v0.7.0`, `static/v0.7.0`, `datastartest/v0.7.0`,
  `broadcast/v0.7.0` per release (go-datastar `docs/release-checklist.md`,
  which states all four modules tag in lockstep).

The boundary is enforced by tests in `module_boundary_test.go`, which parse
the go.mod files semantically with `modfile.Parse` so a mention inside a
comment or a replace target cannot false-positive:

- `TestRootModuleDoesNotRequireHtmxtest`
- `TestRootModuleStaysFreeOfTemplHttputilAndGoEtag`
- `TestRootModuleRequiresOnlyApprovedFirstPartyModules`
- `TestStaticModuleRequiresNothing`
- `TestHtmxtestRequiresRoot`
- `TestReplaceDirectivesUseRelativePaths`
- `TestSiblingRequiresNameAReleaseVersion`
- `TestSiblingRequiresShareOneVersion`
- `TestEverySiblingRequireHasItsRelativeReplace`

## Consequences

- A release is one step: `go mod edit -require=...@vX.Y.Z` on the three
  sibling requires, then the three tags on one commit. The `GOWORK=off`
  per-module build does not guard the require versions, because the replaces
  hide them; the three sibling tests do.
- A fourth module follows the pattern mechanically: new `go.mod`, `use` entry,
  sibling replaces, a lockstep tag prefix, a row in the boundary tests.
