package htmx_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/gomega"
)

// The RFC 10008 fallback seam: MethodOverrideMiddleware rewrites a POST with
// an X-HTTP-Method-Override: QUERY header into a QUERY request BEFORE
// routing, so one "QUERY /path" pattern serves both transports.

// testQueryResult is what the QUERY /contacts route answers with.
const testQueryResult = "result"

// newOverrideMux is self-contained (no global-Expect helpers) so these plain
// tests run green under any -run filter, independent of the Ginkgo suite.
func newOverrideMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle(
		htmx.MethodQuery+" /contacts",
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, testQueryResult)
		}),
	)

	return mux
}

func TestMethodOverride_POSTWithOverrideHeaderServesQueryRoute(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	var seenMethod string

	capture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method

		w.WriteHeader(http.StatusOK)
	})
	handler := htmx.MethodOverrideMiddleware(capture)

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set(htmx.MethodOverrideHeader, htmx.MethodQuery)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	g.Expect(w.Code).To(Equal(http.StatusOK))
	g.Expect(seenMethod).
		To(Equal(htmx.MethodQuery), "the rewrite must reach the inner handler as QUERY")
}

func TestMethodOverride_RewritesBeforeRouting(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	// ONE "QUERY /contacts" pattern; the fallback POST reaches it through
	// the middleware, with no POST twin registration needed.
	handler := htmx.MethodOverrideMiddleware(newOverrideMux())

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set(htmx.MethodOverrideHeader, htmx.MethodQuery)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	g.Expect(w.Code).To(Equal(http.StatusOK), "override POST must be served by the QUERY pattern")
	g.Expect(w.Body.String()).To(ContainSubstring(testQueryResult))
}

func TestMethodOverride_LegacyHeaderSpellingHonored(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	handler := htmx.MethodOverrideMiddleware(newOverrideMux())

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set("X-Http-Method", htmx.MethodQuery)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	g.Expect(w.Code).To(Equal(http.StatusOK))
}

func TestMethodOverride_OriginalRequestNotMutated(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	capture := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := htmx.MethodOverrideMiddleware(capture)

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set(htmx.MethodOverrideHeader, htmx.MethodQuery)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	g.Expect(req.Method).To(Equal(http.MethodPost), "the caller's request stays the wire POST")
	g.Expect(w.Code).To(Equal(http.StatusOK))
}

func TestMethodOverride_UnsafeOverrideTargetIgnored(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	var seenMethod string

	capture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method

		w.WriteHeader(http.StatusOK)
	})
	handler := htmx.MethodOverrideMiddleware(capture)

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set(htmx.MethodOverrideHeader, http.MethodDelete)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	g.Expect(seenMethod).To(Equal(http.MethodPost), "unsafe override targets must never be honored")
	g.Expect(w.Code).To(Equal(http.StatusOK))
}

func TestMethodOverride_PlainPostAndNativeQueryPassThrough(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	mux := newOverrideMux()
	// A POST without the header is NOT rewritten: against a QUERY-only
	// pattern it 405s (routing stays honest).
	plainPOST := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	rec := httptest.NewRecorder()
	htmx.MethodOverrideMiddleware(mux).ServeHTTP(rec, plainPOST)
	g.Expect(rec.Code).To(Equal(http.StatusMethodNotAllowed))

	native := httptest.NewRequestWithContext(
		t.Context(),
		htmx.MethodQuery,
		"/contacts",
		strings.NewReader(`{}`),
	)

	rec = httptest.NewRecorder()
	htmx.MethodOverrideMiddleware(mux).ServeHTTP(rec, native)
	g.Expect(rec.Code).To(Equal(http.StatusOK))
}

func TestMethodOverride_WireMethodSeenByOuterLayers(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	// The placement proof: mounted INSIDE the security layers, an outer
	// (CSRF-shaped) middleware still sees the wire method POST, so the
	// fallback stays token-checked no matter how QUERY exemptions evolve.
	var outerSeen string

	outer := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outerSeen = r.Method
		htmx.MethodOverrideMiddleware(newOverrideMux()).ServeHTTP(w, r)
	})

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/contacts",
		strings.NewReader(`{}`),
	)
	req.Header.Set(htmx.MethodOverrideHeader, htmx.MethodQuery)

	w := httptest.NewRecorder()
	outer.ServeHTTP(w, req)

	g.Expect(outerSeen).To(Equal(http.MethodPost), "outer security layers validate the WIRE method")
	g.Expect(w.Code).To(Equal(http.StatusOK))
}
