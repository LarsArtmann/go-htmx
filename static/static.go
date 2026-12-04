// Package static holds the fleet's single pin of the HTMX runtime and its
// extensions: one embedded, sha256-tested copy of each JavaScript bundle,
// replacing the twelve per-application vendor copies (spread over five
// different versions) with one canonical, tested set of bytes. It is a leaf
// module with zero dependencies.
//
// The four embedded files are unmodified upstream release bundles, copied
// byte-for-byte from the npm dist artifacts at the versions named by the
// constants below; static_test.go pins each file's sha256 so silent asset
// drift (a wrong-version re-vendor, a partial copy, a formatter re-pretty
// print) fails CI instead of shipping.
//
// The upgrade ritual for bumping a bundle is documented in
// docs/static-js.md.
//
// Every accessor returns the shared embedded slice; callers must not modify
// the returned bytes.
package static

import _ "embed"

// HTMXVersion is the version of the htmx 2 runtime embedded in htmx.min.js,
// the default runtime this fleet serves.
const HTMXVersion = "2.0.11"

// HTMX4Version is the version of the htmx 4 runtime embedded in htmx4.min.js;
// it rides alongside the pinned htmx 2 default, which stays the default.
const HTMX4Version = "4.0.1"

// SSEVersion is the version of the HTMX Server-Sent Events extension
// embedded in ext/sse.min.js.
const SSEVersion = "2.2.4"

// IdiomorphVersion is the version of the idiomorph HTML morphing extension
// embedded in ext/idiomorph.min.js.
const IdiomorphVersion = "0.8.0"

//go:embed htmx.min.js
var htmxJS []byte

//go:embed htmx4.min.js
var htmx4JS []byte

//go:embed ext/sse.min.js
var sseJS []byte

//go:embed ext/idiomorph.min.js
var idiomorphJS []byte

// HTMX returns the embedded htmx 2 runtime bundle (the default runtime).
//
// The returned slice is shared and must not be modified.
func HTMX() []byte { return htmxJS }

// HTMX4 returns the embedded htmx 4 runtime bundle.
//
// The returned slice is shared and must not be modified.
func HTMX4() []byte { return htmx4JS }

// SSEExtension returns the embedded HTMX Server-Sent Events extension.
//
// The returned slice is shared and must not be modified.
func SSEExtension() []byte { return sseJS }

// IdiomorphExtension returns the embedded idiomorph HTML morphing extension.
//
// The returned slice is shared and must not be modified.
func IdiomorphExtension() []byte { return idiomorphJS }
