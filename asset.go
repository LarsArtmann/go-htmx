package htmx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-htmx/static"
)

// Version is the version of the embedded htmx 2 runtime that ScriptHandler
// serves, re-exported from the static module. It is the value
// ScriptTagVersioned puts into the cache-busting query parameter.
const Version = static.HTMXVersion

// HTMX4Version is the version of the embedded htmx 4 runtime that
// ScriptHandler4 serves, re-exported from the static module.
const HTMX4Version = static.HTMX4Version

// CDNBaseURL is the default CDN base URL for loading htmx.
const CDNBaseURL = "https://unpkg.com/htmx.org"

const cacheControlAsset = "public, max-age=86400"

// ScriptHandler returns an http.Handler that serves the embedded htmx 2
// runtime bundle (minified) as JavaScript. Mount it at any path, e.g.:
//
//	mux.Handle("GET /static/htmx.js", htmx.ScriptHandler())
//
// The handler answers GET and HEAD (405 with Allow: GET, HEAD otherwise),
// sends the content-hash ETag (AssetETag), Cache-Control: public,
// max-age=86400 and X-Content-Type-Options: nosniff, and answers a matching
// If-None-Match with an empty 304.
func ScriptHandler() http.Handler {
	return ScriptHandlerWith(static.HTMX())
}

// ScriptHandler4 returns an http.Handler that serves the embedded htmx 4
// runtime bundle with the same caching contract as ScriptHandler. It rides
// alongside the pinned htmx 2 default, so serve it under its own path.
func ScriptHandler4() http.Handler {
	return ScriptHandlerWith(static.HTMX4())
}

// ScriptHandlerWith returns an http.Handler that serves the given JavaScript
// bytes with the same caching contract as ScriptHandler. The content hash of
// js is the whole cache identity (there is no version argument), so serve
// custom bytes under a URL you version yourself: ScriptTagVersioned pins the
// embedded runtime's version, not a custom bundle's.
func ScriptHandlerWith(javascript []byte) http.Handler {
	etag := AssetETag(javascript)

	return http.HandlerFunc(func(responseWriter http.ResponseWriter, r *http.Request) {
		if rejectDisallowedMethods(responseWriter, r) {
			return
		}

		responseWriter.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		responseWriter.Header().Set("X-Content-Type-Options", "nosniff")
		responseWriter.Header().Set("Cache-Control", cacheControlAsset)
		responseWriter.Header().Set("ETag", etag)
		http.ServeContent(responseWriter, r, "", time.Time{}, bytes.NewReader(javascript))
	})
}

// ScriptTag returns an HTML <script> tag pointing at the given path, suitable
// for embedding in a template or templ component. The path is used verbatim:
// no normalization, no escaping; callers own URL correctness. Prefer
// ScriptTagVersioned so a browser cache cannot serve a stale runtime after an
// upgrade.
func ScriptTag(path string) string {
	return `<script src="` + path + `"></script>`
}

// ScriptTagVersioned returns an HTML <script> tag like ScriptTag, with the
// pinned htmx 2 runtime version as a cache-busting query parameter in the src
// URL. The handler serves the bundle with Cache-Control max-age=86400, so a
// browser that fetched it skips ETag revalidation for up to 24 hours; a
// versioned URL turns each release into a distinct cache key and collapses
// that stale window to zero for pages rendered per request. An existing query
// joins with &, an existing v parameter is replaced so the result always
// carries exactly the pinned version (the transform is idempotent), and a
// fragment is preserved by inserting the parameter before it. The path is
// otherwise used verbatim, so a malformed path yields a malformed src and
// callers own URL correctness.
func ScriptTagVersioned(path string) string {
	return ScriptTag(appendVersionQuery(path, Version))
}

// ScriptTagVersioned4 returns an HTML <script> tag like ScriptTagVersioned,
// with the pinned htmx 4 runtime version as the cache-busting query parameter
// in the src URL. It is the tag to mount ScriptHandler4 with.
func ScriptTagVersioned4(path string) string {
	return ScriptTag(appendVersionQuery(path, HTMX4Version))
}

func appendVersionQuery(path string, version string) string {
	head := path
	fragment := ""

	if index := strings.Index(path, "#"); index >= 0 {
		head = path[:index]
		fragment = path[index:]
	}

	queryStart := strings.Index(head, "?")
	if queryStart < 0 {
		return head + "?v=" + version + fragment
	}

	query := head[queryStart+1:]
	for start := 0; ; {
		rest := query[start:]
		end := strings.IndexByte(rest, '&')

		param := rest
		if end >= 0 {
			param = rest[:end]
		}

		if key, _, hasValue := strings.Cut(param, "="); hasValue && key == "v" {
			valueStart := queryStart + 1 + start + len("v=")

			return head[:valueStart] + version + head[valueStart+len(param)-len("v="):] + fragment
		}

		if end < 0 {
			break
		}

		start += end + 1
	}

	return head + "&v=" + version + fragment
}

// CDNScriptTag returns an HTML <script> tag that loads htmx from the unpkg
// CDN. Pass an empty version string to use the embedded runtime version.
//
//	htmx.CDNScriptTag("")      // uses embedded version (2.0.11)
//	htmx.CDNScriptTag("4.0.1") // loads htmx 4.0.1
func CDNScriptTag(version string) string {
	if version == "" {
		version = Version
	}

	return fmt.Sprintf(`<script src="%s@%s"></script>`, CDNBaseURL, version)
}

const (
	// ExtSSE is the htmx Server-Sent Events extension (htmx-ext-sse), the
	// building block for server-sent event streams.
	ExtSSE = "sse"

	// ExtIdiomorph provides the morph swap strategy via idiomorph, commonly
	// used alongside SSE for efficient partial DOM updates.
	ExtIdiomorph = "idiomorph"
)

type embeddedExtension struct {
	js      []byte
	version string
	cdnURL  string
}

// embeddedExtensions is built once on first use and shared from then on: the
// bundles come from embed.FS, so the table can never change at runtime.
//
//nolint:gochecknoglobals // a lazily built immutable table; a plain function allocates it per call.
var embeddedExtensions = sync.OnceValue(func() map[string]embeddedExtension {
	return map[string]embeddedExtension{
		ExtSSE: {
			js:      static.SSEExtension(),
			version: static.SSEVersion,
			cdnURL:  "https://unpkg.com/htmx-ext-sse@%s/dist/sse.min.js",
		},
		ExtIdiomorph: {
			js:      static.IdiomorphExtension(),
			version: static.IdiomorphVersion,
			cdnURL:  "https://unpkg.com/idiomorph@%s/dist/idiomorph-ext.min.js",
		},
	}
})

// ExtensionHandler returns an http.Handler that serves the embedded htmx
// extension JavaScript for the given extension name, with the same caching
// contract as ScriptHandler. Known names: ExtSSE, ExtIdiomorph; call
// ExtensionNames to list all. It panics on an unknown name, a programming
// error caught at startup rather than a runtime condition.
//
//	mux.Handle("GET /ext/sse.js", htmx.ExtensionHandler(htmx.ExtSSE))
//	mux.Handle("GET /ext/idiomorph.js", htmx.ExtensionHandler(htmx.ExtIdiomorph))
func ExtensionHandler(name string) http.Handler {
	ext, ok := embeddedExtensions()[name]
	if !ok {
		panic(unknownExtensionMessage(name))
	}

	return ScriptHandlerWith(ext.js)
}

// ExtensionsHandler returns an http.Handler that serves a concatenated bundle
// of the named htmx extensions in a single HTTP response, one request instead
// of N. Extensions are concatenated in the given order, each prefixed with a
// version comment for debuggability, and the ETag is the content hash of the
// whole bundle, so conditional GET works across the bundle. It panics if any
// name is not a known embedded extension, or if no names are given.
//
//	mux.Handle("GET /ext/bundle.js",
//	    htmx.ExtensionsHandler(htmx.ExtSSE, htmx.ExtIdiomorph))
func ExtensionsHandler(names ...string) http.Handler {
	if len(names) == 0 {
		panic("htmx: ExtensionsHandler requires at least one extension name")
	}

	var buf bytes.Buffer

	for _, name := range names {
		ext, ok := embeddedExtensions()[name]
		if !ok {
			panic(unknownExtensionMessage(name))
		}

		fmt.Fprintf(&buf, "/* htmx-ext-%s %s */\n", name, ext.version)
		buf.Write(ext.js)
		buf.WriteByte('\n')
	}

	return ScriptHandlerWith(buf.Bytes())
}

// ExtensionVersion returns the version string of the embedded extension with
// the given name, or empty string if the name is unknown.
//
//	htmx.ExtensionVersion(htmx.ExtSSE) // "2.2.4"
func ExtensionVersion(name string) string {
	ext, ok := embeddedExtensions()[name]
	if !ok {
		return ""
	}

	return ext.version
}

// ExtensionNames returns the names of all embedded htmx extensions, sorted
// alphabetically.
func ExtensionNames() []string {
	return extensionNames()
}

// ExtensionCDNScriptTag returns an HTML <script> tag that loads the given htmx
// extension from the unpkg CDN, using the embedded version, for consumers who
// prefer CDN over self-hosting. It returns empty string for an unknown name.
//
//	htmx.ExtensionCDNScriptTag(htmx.ExtSSE)
//	// => <script src="https://unpkg.com/htmx-ext-sse@2.2.4/dist/sse.min.js"></script>
func ExtensionCDNScriptTag(name string) string {
	ext, ok := embeddedExtensions()[name]
	if !ok {
		return ""
	}

	return `<script src="` + fmt.Sprintf(ext.cdnURL, ext.version) + `"></script>`
}

// AssetETag returns the ETag header value every asset handler serves for the
// given bytes: the quoted lowercase hex of the first 16 bytes of the bytes'
// SHA-256 (RFC 7232 strong validator, net/http's If-None-Match matching
// requires the leading quote). It is exported so handlers and tests can
// reference the served tag out-of-band without duplicating the digest
// algorithm.
func AssetETag(data []byte) string {
	sum := sha256.Sum256(data)

	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

// ServeAsset returns an http.Handler serving pre-loaded asset bytes with the
// library's asset posture: the content-hash ETag (AssetETag), Cache-Control:
// public, max-age=86400, X-Content-Type-Options: nosniff, and conditional GET
// answered by http.ServeContent over a bytes.Reader (the zero modtime keeps
// Last-Modified off, so the ETag alone drives 304 responses). Read the bytes
// eagerly, e.g. via AssetFromFS, so a missing asset surfaces as an error at
// construction time instead of a panic at first request.
//
//	mux.Handle("GET /-/app.css",
//	    htmx.ServeAsset("app.css", "text/css; charset=utf-8", data))
func ServeAsset(name, contentType string, data []byte) http.Handler {
	etag := AssetETag(data)

	return http.HandlerFunc(func(responseWriter http.ResponseWriter, r *http.Request) {
		if rejectDisallowedMethods(responseWriter, r) {
			return
		}

		responseWriter.Header().Set("Content-Type", contentType)
		responseWriter.Header().Set("Cache-Control", cacheControlAsset)
		responseWriter.Header().Set("X-Content-Type-Options", "nosniff")
		responseWriter.Header().Set("ETag", etag)
		http.ServeContent(responseWriter, r, name, time.Time{}, bytes.NewReader(data))
	})
}

// AssetFromFS reads name from the "assets" subtree of fsys, the read half of
// the embed-asset recipe (each module declares its own embed.FS; the subtree
// and ReadFile plumbing lives here so the modules cannot drift). Failures
// surface as Infrastructure errors, because a missing embed is a packaging
// defect rather than user error, so callers can pass them through verbatim.
func AssetFromFS(fsys fs.FS, name string) ([]byte, error) {
	sub, err := fs.Sub(fsys, "assets")
	if err != nil {
		return nil, errorfamily.NewInfrastructure(
			"asset_fs",
			fmt.Sprintf("asset subtree %q: %v", "assets", err),
		)
	}

	data, err := fs.ReadFile(sub, name)
	if err != nil {
		return nil, errorfamily.NewInfrastructure(
			"asset_fs",
			fmt.Sprintf("embedded asset %q: %v", name, err),
		)
	}

	return data, nil
}

func extensionNames() []string {
	names := make([]string, 0, len(embeddedExtensions()))
	for name := range embeddedExtensions() {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func unknownExtensionMessage(name string) string {
	return fmt.Sprintf(
		"htmx: unknown htmx extension %q (available: %s)",
		name,
		strings.Join(extensionNames(), ", "),
	)
}

func rejectDisallowedMethods(responseWriter http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return false
	}

	responseWriter.Header().Set("Allow", "GET, HEAD")
	http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)

	return true
}
