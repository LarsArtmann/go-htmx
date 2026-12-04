# Support

Thanks for using go-htmx!

## Questions and help

- **GitHub Discussions**: open a Q&A discussion at
  <https://github.com/LarsArtmann/go-htmx/discussions>. Questions, migration
  help from `cqrs-htmx/v4/htmx` and show-and-tell all live there.
- **Bug reports**: open a GitHub Issue with a minimal reproduction: a handler
  snippet plus the observed and the expected response. The `htmxtest` kit
  captures both in a few lines, see [htmxtest/README.md](htmxtest/README.md).

## Before opening an issue

1. Check the [README](README.md) quick start and the
   [design record](docs/design/render-and-error-contract.md), which explains
   what an HTMX request gets on each kind of error.
2. Search existing issues. A fragment that does not swap is usually an error
   status: htmx skips the swap on a 4xx or 5xx, which is why the error
   contract sends the flash on a 200.
3. Confirm your environment: the module versions
   (`go list -m github.com/larsartmann/go-htmx`) and `go version`.

## What to include in a bug report

- The go-htmx version (`go list -m github.com/larsartmann/go-htmx`)
- Go version (`go version`) and the exact command you ran
- A minimal handler plus test reproducing the behaviour
- For a swap surprise: the response status and the `HX-*` response headers

## Response expectations

This is a single-maintainer OSS project. There is no SLA; triage happens in
batch. Urgent security matters: see [SECURITY.md](SECURITY.md).
