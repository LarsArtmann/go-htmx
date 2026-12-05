package htmx_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing/fstest"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/static"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func serveAssetRequest(
	handler http.Handler,
	method string,
	headers map[string]string,
) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), method, "/static/htmx.js", nil)
	for key, value := range headers {
		r.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	return w
}

func extensionBundle(names ...string) []byte {
	var buf bytes.Buffer
	for _, name := range names {
		fmt.Fprintf(&buf, "/* htmx-ext-%s %s */\n", name, htmx.ExtensionVersion(name))

		switch name {
		case htmx.ExtSSE:
			buf.Write(static.SSEExtension())
		case htmx.ExtIdiomorph:
			buf.Write(static.IdiomorphExtension())
		}

		buf.WriteByte('\n')
	}

	return buf.Bytes()
}

var _ = Describe("Asset handlers", func() {
	DescribeTable(
		"serves the bytes with the caching headers",
		func(handler http.Handler, body []byte, contentType string) {
			responseWriter := serveAssetRequest(handler, http.MethodGet, nil)

			Expect(responseWriter.Code).To(Equal(http.StatusOK))
			Expect(responseWriter.Header().Get("Content-Type")).To(Equal(contentType))
			Expect(responseWriter.Header().Get("ETag")).To(Equal(htmx.AssetETag(body)))
			Expect(responseWriter.Header().Get("Cache-Control")).To(Equal("public, max-age=86400"))
			Expect(responseWriter.Header().Get("X-Content-Type-Options")).To(Equal("nosniff"))
			Expect(responseWriter.Header().Get("Content-Length")).To(Equal(strconv.Itoa(len(body))))
			Expect(responseWriter.Body.String()).To(Equal(string(body)))
		},
		Entry(
			"ScriptHandler",
			htmx.ScriptHandler(),
			static.HTMX(),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ScriptHandler4",
			htmx.ScriptHandler4(),
			static.HTMX4(),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ScriptHandlerWith",
			htmx.ScriptHandlerWith([]byte("custom js")),
			[]byte("custom js"),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ExtensionHandler sse",
			htmx.ExtensionHandler(htmx.ExtSSE),
			static.SSEExtension(),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ExtensionHandler idiomorph",
			htmx.ExtensionHandler(htmx.ExtIdiomorph),
			static.IdiomorphExtension(),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ExtensionsHandler bundle",
			htmx.ExtensionsHandler(htmx.ExtSSE, htmx.ExtIdiomorph),
			extensionBundle(htmx.ExtSSE, htmx.ExtIdiomorph),
			"text/javascript; charset=utf-8",
		),
		Entry(
			"ServeAsset css",
			htmx.ServeAsset("app.css", "text/css; charset=utf-8", []byte("body{}")),
			[]byte("body{}"),
			"text/css; charset=utf-8",
		),
	)

	DescribeTable(
		"conditional GET on If-None-Match",
		func(ifNoneMatch string, wantCode int) {
			responseWriter := serveAssetRequest(
				htmx.ScriptHandler(),
				http.MethodGet,
				map[string]string{"If-None-Match": ifNoneMatch},
			)

			Expect(responseWriter.Code).To(Equal(wantCode))

			if wantCode == http.StatusNotModified {
				Expect(responseWriter.Body.String()).To(BeEmpty())
			} else {
				Expect(responseWriter.Body.String()).To(Equal(string(static.HTMX())))
			}
		},
		Entry("matching tag", htmx.AssetETag(static.HTMX()), http.StatusNotModified),
		Entry(
			"list containing the tag",
			htmx.AssetETag(static.HTMX())+", "+htmx.AssetETag([]byte("other")),
			http.StatusNotModified,
		),
		Entry("wildcard", "*", http.StatusNotModified),
		Entry("weak tag", "W/"+htmx.AssetETag(static.HTMX()), http.StatusNotModified),
		Entry("mismatched tag", `"00000000000000000000000000000000"`, http.StatusOK),
	)

	DescribeTable(
		"methods",
		func(method string, wantCode int) {
			w := serveAssetRequest(htmx.ScriptHandler(), method, nil)

			Expect(w.Code).To(Equal(wantCode))

			if wantCode == http.StatusMethodNotAllowed {
				Expect(w.Header().Get("Allow")).To(Equal("GET, HEAD"))
			}
		},
		Entry("GET is served", http.MethodGet, http.StatusOK),
		Entry("HEAD is served", http.MethodHead, http.StatusOK),
		Entry("POST is rejected", http.MethodPost, http.StatusMethodNotAllowed),
		Entry("PUT is rejected", http.MethodPut, http.StatusMethodNotAllowed),
	)

	It("answers HEAD with headers and Content-Length but no body", func() {
		w := serveAssetRequest(htmx.ScriptHandler(), http.MethodHead, nil)

		Expect(w.Code).To(Equal(http.StatusOK))
		Expect(w.Body.String()).To(BeEmpty())
		Expect(w.Header().Get("Content-Length")).To(Equal(strconv.Itoa(len(static.HTMX()))))
		Expect(w.Header().Get("ETag")).To(Equal(htmx.AssetETag(static.HTMX())))
	})

	It("ServeAsset answers a matching If-None-Match with an empty 304", func() {
		body := []byte("body{}")
		handler := htmx.ServeAsset("app.css", "text/css; charset=utf-8", body)

		responseWriter := serveAssetRequest(
			handler,
			http.MethodGet,
			map[string]string{"If-None-Match": htmx.AssetETag(body)},
		)

		Expect(responseWriter.Code).To(Equal(http.StatusNotModified))
		Expect(responseWriter.Body.String()).To(BeEmpty())
	})

	It("ServeAsset rejects POST with Allow: GET, HEAD", func() {
		handler := htmx.ServeAsset("app.css", "text/css; charset=utf-8", []byte("body{}"))

		w := serveAssetRequest(handler, http.MethodPost, nil)

		Expect(w.Code).To(Equal(http.StatusMethodNotAllowed))
		Expect(w.Header().Get("Allow")).To(Equal("GET, HEAD"))
	})

	DescribeTable(
		"script tags",
		func(tag, expected string) {
			Expect(tag).To(Equal(expected))
		},
		Entry("ScriptTag is plain", htmx.ScriptTag("/htmx.js"), `<script src="/htmx.js"></script>`),
		Entry(
			"ScriptTagVersioned appends ?v",
			htmx.ScriptTagVersioned("/htmx.js"),
			`<script src="/htmx.js?v=`+htmx.Version+`"></script>`,
		),
		Entry(
			"ScriptTagVersioned joins an existing query with &",
			htmx.ScriptTagVersioned("/htmx.js?x=1"),
			`<script src="/htmx.js?x=1&v=`+htmx.Version+`"></script>`,
		),
		Entry(
			"ScriptTagVersioned replaces an existing v",
			htmx.ScriptTagVersioned("/htmx.js?v=0.0.1"),
			`<script src="/htmx.js?v=`+htmx.Version+`"></script>`,
		),
		Entry(
			"ScriptTagVersioned replaces v between other params",
			htmx.ScriptTagVersioned("/htmx.js?x=1&v=0.0.1&y=2"),
			`<script src="/htmx.js?x=1&v=`+htmx.Version+`&y=2"></script>`,
		),
		Entry(
			"ScriptTagVersioned preserves a fragment",
			htmx.ScriptTagVersioned("/htmx.js#main"),
			`<script src="/htmx.js?v=`+htmx.Version+`#main"></script>`,
		),
		Entry(
			"ScriptTagVersioned joins a query and keeps a fragment",
			htmx.ScriptTagVersioned("/htmx.js?x=1#main"),
			`<script src="/htmx.js?x=1&v=`+htmx.Version+`#main"></script>`,
		),
		Entry(
			"ScriptTagVersioned treats a bare v as another param",
			htmx.ScriptTagVersioned("/htmx.js?v&x=1"),
			`<script src="/htmx.js?v&x=1&v=`+htmx.Version+`"></script>`,
		),
		Entry(
			"ScriptTagVersioned4 pins the htmx 4 version",
			htmx.ScriptTagVersioned4("/htmx4.js"),
			`<script src="/htmx4.js?v=`+htmx.HTMX4Version+`"></script>`,
		),
		Entry(
			"ScriptTagVersioned4 replaces an existing v and keeps a fragment",
			htmx.ScriptTagVersioned4("/htmx4.js?v=0.0.1#main"),
			`<script src="/htmx4.js?v=`+htmx.HTMX4Version+`#main"></script>`,
		),
		Entry(
			"CDNScriptTag uses the embedded version on empty input",
			htmx.CDNScriptTag(""),
			`<script src="`+htmx.CDNBaseURL+`@`+htmx.Version+`"></script>`,
		),
		Entry(
			"CDNScriptTag with an explicit version",
			htmx.CDNScriptTag("4.0.1"),
			`<script src="`+htmx.CDNBaseURL+`@4.0.1"></script>`,
		),
		Entry(
			"ExtensionCDNScriptTag sse",
			htmx.ExtensionCDNScriptTag(htmx.ExtSSE),
			`<script src="https://unpkg.com/htmx-ext-sse@`+htmx.ExtensionVersion(
				htmx.ExtSSE,
			)+`/dist/sse.min.js"></script>`,
		),
		Entry(
			"ExtensionCDNScriptTag idiomorph",
			htmx.ExtensionCDNScriptTag(htmx.ExtIdiomorph),
			`<script src="https://unpkg.com/idiomorph@`+htmx.ExtensionVersion(
				htmx.ExtIdiomorph,
			)+`/dist/idiomorph-ext.min.js"></script>`,
		),
		Entry(
			"ExtensionCDNScriptTag unknown name is empty",
			htmx.ExtensionCDNScriptTag("nope"),
			"",
		),
	)

	It("ScriptTagVersioned is idempotent on already-versioned paths", func() {
		for _, path := range []string{
			"/htmx.js",
			"/htmx.js?x=1",
			"/htmx.js?v=" + htmx.Version,
			"/htmx.js?x=1&v=" + htmx.Version + "&y=2",
			"/htmx.js#main",
			"/htmx.js?x=1#main",
		} {
			src := func(tag string) string {
				return strings.TrimSuffix(strings.TrimPrefix(tag, `<script src="`), `"></script>`)
			}
			once := src(htmx.ScriptTagVersioned(path))
			twice := src(htmx.ScriptTagVersioned(once))

			Expect(once).To(Equal(twice), "ScriptTagVersioned not idempotent for %q", path)
		}
	})

	It("re-exports the embedded runtime versions", func() {
		Expect(htmx.Version).To(Equal(static.HTMXVersion))
		Expect(htmx.HTMX4Version).To(Equal(static.HTMX4Version))
	})

	It("lists extension names sorted", func() {
		Expect(htmx.ExtensionNames()).To(Equal([]string{"idiomorph", "sse"}))
	})

	It("returns an empty version for an unknown extension", func() {
		Expect(htmx.ExtensionVersion("nope")).To(BeEmpty())
	})

	It("serves a two-extension bundle in the given order with version comments", func() {
		expected := extensionBundle(htmx.ExtSSE, htmx.ExtIdiomorph)
		handler := htmx.ExtensionsHandler(htmx.ExtSSE, htmx.ExtIdiomorph)

		w := serveAssetRequest(handler, http.MethodGet, nil)

		Expect(w.Code).To(Equal(http.StatusOK))
		Expect(w.Body.String()).To(Equal(string(expected)))
		Expect(w.Header().Get("Content-Type")).To(Equal("text/javascript; charset=utf-8"))
		Expect(w.Header().Get("ETag")).To(Equal(htmx.AssetETag(expected)))
	})

	DescribeTable(
		"unknown extension names panic at construction",
		func(build func()) {
			Expect(build).To(PanicWith(ContainSubstring(`unknown htmx extension "nope"`)))
		},
		Entry("ExtensionHandler", func() { htmx.ExtensionHandler("nope") }),
		Entry("ExtensionsHandler", func() { htmx.ExtensionsHandler(htmx.ExtSSE, "nope") }),
	)

	It("ExtensionsHandler requires at least one extension name", func() {
		Expect(
			func() { htmx.ExtensionsHandler() },
		).To(PanicWith(ContainSubstring("requires at least one extension name")))
	})

	DescribeTable(
		"AssetETag is the quoted truncated sha256",
		func(body string) {
			sum := sha256.Sum256([]byte(body))

			Expect(htmx.AssetETag([]byte(body))).To(Equal(`"` + hex.EncodeToString(sum[:16]) + `"`))
		},
		Entry("css body", "body{}"),
		Entry("other body", "other"),
	)

	It("AssetETag differs for different content", func() {
		Expect(htmx.AssetETag([]byte("a"))).NotTo(Equal(htmx.AssetETag([]byte("b"))))
	})

	It("AssetFromFS reads an asset from the assets subtree", func() {
		fsys := fstest.MapFS{
			"assets/app.css": &fstest.MapFile{Data: []byte("body{}")},
		}

		data, err := htmx.AssetFromFS(fsys, "app.css")

		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal("body{}"))
	})

	It("AssetFromFS reports a missing asset as an error", func() {
		fsys := fstest.MapFS{
			"assets/app.css": &fstest.MapFile{Data: []byte("body{}")},
		}

		_, err := htmx.AssetFromFS(fsys, "missing.css")

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("missing.css"))
	})
})
