# Versions

Three different "versions" live in this repo. They are independent and move
on different schedules:

| What            | Where                                                          | How it changes                                                                                                                 |
| --------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Module versions | git tags, lockstep over three modules                          | The release process, see [CONTRIBUTING.md](../CONTRIBUTING.md); every sibling `require` in a go.mod names the released version |
| htmx runtime    | `static.HTMXVersion` (2.0.11), `static.HTMX4Version` (4.0.1)   | An upstream htmx release, see [static-js.md](static-js.md)                                                                     |
| htmx extensions | `static.SSEVersion` (2.2.4), `static.IdiomorphVersion` (0.8.0) | An upstream extension release, same page                                                                                       |

## Module versions

The three Go modules (`.`, `static/`, `htmxtest/`) are tagged in lockstep on
one commit. A submodule resolves only from its own prefixed tag, so one flat
tag cannot version `go-htmx/static`:

| Tag prefix        | Module                                    |
| ----------------- | ----------------------------------------- |
| `vX.Y.Z`          | `github.com/larsartmann/go-htmx`          |
| `static/vX.Y.Z`   | `github.com/larsartmann/go-htmx/static`   |
| `htmxtest/vX.Y.Z` | `github.com/larsartmann/go-htmx/htmxtest` |

All three prefixes of one release carry the same `X.Y.Z`. Consumers see them
through the Go module system:

```bash
go list -m -versions github.com/larsartmann/go-htmx
go list -m -versions github.com/larsartmann/go-htmx/static
go list -m -versions github.com/larsartmann/go-htmx/htmxtest
```

### How a consumer pins them

`go get github.com/larsartmann/go-htmx` resolves the root and, through its
`require`, `static` at the same version. A direct import of `static` or of
`htmxtest` needs its own `go get`, at the same version as the root:

```bash
go get github.com/larsartmann/go-htmx@v0.1.0
go get github.com/larsartmann/go-htmx/htmxtest@v0.1.0
```

The relative `replace` directives are published in the three `go.mod` files
but never apply to a consumer: the Go command ignores the `replace` directives
of a module it requires and resolves the version the `require` names from the
module proxy.

### How a release bumps them

Every `require` of a sibling module in the three `go.mod` files names the
version being released, the same `X.Y.Z` as the three tags, next to a
relative `replace` to its directory. A release bumps the requires by hand in
each module that requires a sibling, because no tag exists for the new
version until it is pushed:

```bash
GOWORK=off go mod edit -require=github.com/larsartmann/go-htmx/static@vX.Y.Z
```

A placeholder such as `v0.0.0` in a sibling require breaks every consumer
`go get`. `TestSiblingRequiresNameAReleaseVersion` and the require audit of
CI fail on one.

### Before version 1.0

The library is before 1.0, so Go reserves the right to break the API in a
minor release; the migration table in the `README.md` names every change at a
release. The `htmx` protocol names were kept wherever the move out of
`cqrs-htmx/v4/htmx` allowed it, so an import-path change is the common
migration.

## The runtime versions

`htmx.Version` and `htmx.HTMX4Version` re-export the versions of the two
embedded runtimes. They move when a vendored bundle is refreshed,
independently of the module versions, and `static/static_test.go` pins each
bundle's sha256. `ScriptTagVersioned` puts the htmx 2 version and
`ScriptTagVersioned4` the htmx 4 version into the script URL, so a runtime
upgrade inside the same module version still reaches returning browsers as a
new cache key.
