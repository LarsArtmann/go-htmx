# The pinned HTMX JS bundles (`static/`)

The `static` module is the fleet's single pin of the HTMX runtime and its
extensions: it embeds four upstream JavaScript bundles (the htmx 2 runtime,
the htmx 4 runtime, the Server-Sent Events extension, and the idiomorph
morphing extension) behind sha256-tested accessors. Twelve applications used
to vendor their own `htmx.min.js` copies in five different versions; this
module replaces that drift with one canonical, tested set of bytes, served
with zero client-side build tooling.

```go
import "github.com/larsartmann/go-htmx/static"

static.HTMXVersion          // "2.0.11", the default runtime
static.HTMX()               // the raw htmx.min.js contents (//go:embed)
static.IdiomorphExtension() // the idiomorph extension, same contract
```

Every accessor returns the shared embedded slice; callers must not modify
the returned bytes.

## Provenance

All four files are unmodified upstream release bundles, copied byte-for-byte
from the npm dist artifacts at the versions below; `static_test.go` pins each
sha256 so silent asset drift fails CI instead of shipping. The source URLs
follow the unpkg patterns used across the fleet (`CDNBaseURL = "https://unpkg.com/htmx.org"`
in cqrs-htmx's `htmx/serve.go` and the `htmxExtensionCDNURLs` map in its
`htmx/extensions.go`).

Verified on 2026-12-03: each pinned file was fetched from the URL in its row
and is byte-identical to the copy in this repository (same sha256). The
license texts were read from each package's `LICENSE` file at the same
version and are kept in `static/LICENSE`.

| File                   | Upstream project | Version | Source URL                                                    | Size (bytes) | sha256                                                             | License                                           |
| ---------------------- | ---------------- | ------- | ------------------------------------------------------------- | ------------ | ------------------------------------------------------------------ | ------------------------------------------------- |
| `htmx.min.js`          | htmx.org         | 2.0.11  | `https://unpkg.com/htmx.org@2.0.11/dist/htmx.min.js`          | 52182        | `d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717` | 0BSD, text in [static/LICENSE](../static/LICENSE) |
| `htmx4.min.js`         | htmx.org         | 4.0.1   | `https://unpkg.com/htmx.org@4.0.1/dist/htmx.min.js`           | 37448        | `a0abb04f2f45a1f89d1d4844023245537e5e6014c87b144553e0607b4cc32130` | 0BSD, text in [static/LICENSE](../static/LICENSE) |
| `ext/sse.min.js`       | htmx-ext-sse     | 2.2.4   | `https://unpkg.com/htmx-ext-sse@2.2.4/dist/sse.min.js`        | 2853         | `98a46496de0c3605fbffdce9167ba427bdd9553184f83f149c261891a92c0136` | 0BSD, text in [static/LICENSE](../static/LICENSE) |
| `ext/idiomorph.min.js` | idiomorph        | 0.8.0   | `https://unpkg.com/idiomorph@0.8.0/dist/idiomorph-ext.min.js` | 11037        | `5811b9a7eda14878b7dab4378bf60432e1bb6f11fcfb970cc26540642650181e` | 0BSD, text in [static/LICENSE](../static/LICENSE) |

The htmx 2 bundle declares its version in-file (`version:"2.0.11"`), the
htmx 4 bundle as `this.version="4.0.1"`; both are asserted by
`static_test.go`. The two extension bundles carry no in-file version string,
so their identity marker (`htmx.defineExtension("sse"`, `var Idiomorph=function()`)
plus the pinned sha256, recorded from the versioned dist URL, is their
version binding.

## Upgrade ritual

1. Bump the version constant in `static/static.go` (`HTMXVersion`,
   `HTMX4Version`, `SSEVersion`, or `IdiomorphVersion`).
2. Fetch the new bundle from the same URL pattern with the new version
   (e.g. `https://unpkg.com/htmx.org@<new>/dist/htmx.min.js`).
3. Replace the file byte-for-byte; never edit or pretty-print the vendored
   bundle (a formatter pass changes the hash and defeats the pin).
4. Update the sha256 pin in `static/static_test.go` and the size and hash in
   the provenance table above, in the same change.
5. Verify, from `static/`: `GOWORK=off go test ./...` (the pin test fails on
   any byte of drift), plus `gofmt -l .`, `go vet ./...`,
   `GOWORK=off go mod tidy -diff`, and `go mod graph` staying clean.
6. `renovate.json` watches the four version constants and opens a pull request
   when upstream publishes a new version. The ritual starts from that pull
   request: it changes the constant (step 1); the bundle, the pin and the
   table (steps 2 to 5) are done by hand in the same change, because the pin
   test fails until the bytes match.
