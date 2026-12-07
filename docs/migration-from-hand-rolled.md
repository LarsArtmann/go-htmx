# Migrating a hand-rolled HTMX helper to go-htmx

dnsblockd is the worked example: a 13-line `RenderTemplComponent`, two header
constants, an `IsHTMXRequest` predicate and a local copy of `cqrs-htmx/v4/htmx`,
moved onto v0.1.0 without changing a route, a template or a test assertion.

## 1. Add the module

`go get github.com/larsartmann/go-htmx@vX.Y.Z`, then `go mod tidy` once the
code imports it. A repository that pins first-party dependencies as flake
inputs adds one input: the `static` sub-module is tagged on the same commit
and is discovered from the same tree. dnsblockd's `go mod graph` grew by 20
lines; its Ginkgo and `x/mod` pins moved up one minor version.

## 2. Replace the symbols

- `r.Header.Get("Hx-Request") == "true"` becomes `htmx.IsRequest(r)`.
- The `"Hx-Refresh"` constant becomes `htmx.HeaderRefresh`.
- `RenderTemplComponent(w, r, partial, full)` becomes `htmx.Render(w, r, full,
  partial)`. `Render` buffers first and sets `Content-Type` itself.

## 3. Keep what is the app's own

dnsblockd strips `<script>` elements from every fragment (strict CSP).
`Render` has no such option on purpose, so the app wraps the fragment in
a `htmx.Renderer` that renders, strips and writes:

```go
err := htmx.Render(w, r, page, scriptFree(fragment))
```

## 4. Expect two behaviour changes

- A boosted navigation and a history restore get the page: `Render` picks
  the fragment only for a targeted request (decision D10).
- A failed render writes nothing and returns a Corruption error coded
  `htmx.CodeRenderFailed`, where the helper returned the bare error.

CSRF tokens, the CQRS query extension and the JSON error envelope stay in
`cqrs-htmx`; this module does not carry them.
