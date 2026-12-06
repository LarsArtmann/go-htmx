# FEATURES

Honest inventory by status.

## Root module, `github.com/larsartmann/go-htmx`

| Feature                                                                                                                                                                                           | Status |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Request facts: `Request`, `ParseRequest`, `Middleware`, `FromContext`, header constants, `IsRequest`, `IsBoosted`, `IsHistoryRestore`, `Target`, `Trigger`, `TriggerName`, `Prompt`, `CurrentURL` | DONE   |
| Load scope: `LoadScope`, `ScopePage`, `ScopeFragment`, `LoadScopeFor`                                                                                                                             | DONE   |
| QUERY fallback: `MethodOverrideHeader`, `MethodQuery`, `MethodOverrideMiddleware`                                                                                                                 | DONE   |
| Swap strategy enum                                                                                                                                                                                | DONE   |
| Response builder: triggers with JSON detail merge, URL, redirect, refresh, retarget, reswap, reselect, status, body, JSON                                                                         | DONE   |
| Notifications: levels, `ToastDetail`, `Notify*`                                                                                                                                                   | DONE   |
| Redirect guard `SafeRedirectPath`, `Redirect`                                                                                                                                                     | DONE   |
| Render seam: `Renderer`, `Render`, `WithStatus`, `OOB`, `OOBHTML`; a failed render writes nothing and returns the error                                                                           | DONE   |
| Error contract: `ErrorConfig` (with `Detail` for the text a reader sees), `ErrorHandler`, `IsAuthError`, `ErrorStatus`, `SafeDetail`, `Refresh`                                                   | DONE   |
| Release gates in `module_boundary_test.go`: a sibling require names the release version, one version for all three modules, a relative replace per sibling require                                | DONE   |
| Asset handlers: runtime, htmx 4, SSE and idiomorph extensions, generic `ServeAsset`, `AssetFromFS`, conditional GET, 405 guard                                                                    | DONE   |
| Package documentation and runnable examples                                                                                                                                                       | DONE   |
| Published on the module proxy                                                                                                                                                                     | DONE   |

## Static module, `github.com/larsartmann/go-htmx/static`

| Feature                                                                               | Status                                           |
| ------------------------------------------------------------------------------------- | ------------------------------------------------ |
| htmx 2.0.11, htmx 4.0.1, sse 2.2.4, idiomorph 0.8.0, embedded, with version constants | DONE                                             |
| sha256 pins and provenance (`docs/static-js.md`)                                      | DONE                                             |
| Renovate updates of the four versions                                                 | DONE (config validated; not yet run by Renovate) |

## Test kit, `github.com/larsartmann/go-htmx/htmxtest`

| Feature                                                     | Status            |
| ----------------------------------------------------------- | ----------------- |
| Request factories and options                               | DONE              |
| `StringRenderer`, `FailingRenderer`, `Render`, `MustRender` | DONE              |
| Header and body assertions                                  | DONE              |
| End-to-end test through the kit only                        | DONE              |
| Matchers for gomega or templ components                     | WORTH CONSIDERING |

## Tooling

| Feature                                                                                        | Status                                                                                      |
| ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| BuildFlow gate, `.golangci.yml`, flake with three packages and a format check                  | DONE                                                                                        |
| Workflows: CI (test, lint, docspec, erraudit, govulncheck), coverage, nix, actionlint, CodeQL  | DONE (CI, nix and actionlint green on `cc7f3f4`; coverage and codeql have a manual trigger) |
| README gate: `TestDocspec` type-checks every Go block of `README.md` against the real packages | DONE                                                                                        |
| Fuzzing workflow                                                                               | WORTH CONSIDERING                                                                           |

## Documentation

| Feature                                                                  | Status              |
| ------------------------------------------------------------------------ | ------------------- |
| ADRs 0001 to 0005, domain language, design record, evidence ledger, plan | DONE                |
| README, package docs, CHANGELOG                                          | DONE                |
| cqrs-htmx migration guide                                                | DONE (README table) |
| dnsblockd worked example                                                 | PLANNED (T14)       |
