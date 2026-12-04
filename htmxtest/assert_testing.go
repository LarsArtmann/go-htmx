package htmxtest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-htmx"
)

// MustRender runs the renderer and fails the test when it fails.
func MustRender(tb testing.TB, r htmx.Renderer) string {
	tb.Helper()

	out, err := Render(r)
	if err != nil {
		tb.Fatalf("htmxtest.MustRender: render failed: %v", err)
	}

	return out
}

// Serve runs the handler for the request and returns the recorder.
func Serve(tb testing.TB, h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	tb.Helper()

	return Record(h, r)
}

// Record runs the handler for the request and returns the recorder. It is the
// form without a testing.TB, for examples and helpers that have none; in a
// test, Serve marks the helper in the failure message.
func Record(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)

	return rec
}

// AssertStatus fails the test when the status code differs.
func AssertStatus(tb testing.TB, rec *httptest.ResponseRecorder, want int) {
	tb.Helper()

	if rec.Code != want {
		tb.Fatalf(
			"htmxtest.AssertStatus: got %d, want %d; body: %s",
			rec.Code,
			want,
			rec.Body.String(),
		)
	}
}

// AssertHeader fails the test when the header differs from want.
func AssertHeader(tb testing.TB, rec *httptest.ResponseRecorder, key, want string) {
	tb.Helper()

	if got := rec.Header().Get(key); got != want {
		tb.Fatalf("htmxtest.AssertHeader: %s: got %q, want %q", key, got, want)
	}
}

// AssertTrigger fails the test when the HX-Trigger header does not name
// event.
func AssertTrigger(tb testing.TB, rec *httptest.ResponseRecorder, event string) {
	tb.Helper()

	AssertTriggerIn(tb, rec, htmx.HeaderTrigger, event)
}

// AssertTriggerIn fails the test when the given trigger header (HX-Trigger,
// HX-Trigger-After-Swap, HX-Trigger-After-Settle) does not name event.
func AssertTriggerIn(tb testing.TB, rec *httptest.ResponseRecorder, header, event string) {
	tb.Helper()

	value := rec.Header().Get(header)
	if !HasTrigger(value, event) {
		tb.Fatalf("htmxtest.AssertTriggerIn: %s: %q does not name %q", header, value, event)
	}
}

// AssertNoTrigger fails the test when the HX-Trigger header names event.
func AssertNoTrigger(tb testing.TB, rec *httptest.ResponseRecorder, event string) {
	tb.Helper()

	if HasTrigger(rec.Header().Get(htmx.HeaderTrigger), event) {
		tb.Fatalf("htmxtest.AssertNoTrigger: HX-Trigger names %q", event)
	}
}

// AssertRedirect fails the test when the response is not a redirect to path.
// Both forms count: HX-Redirect for an HTMX request and the Location header
// of a browser redirect.
func AssertRedirect(tb testing.TB, rec *httptest.ResponseRecorder, path string) {
	tb.Helper()

	if got := rec.Header().Get(htmx.HeaderRedirect); got == path {
		return
	}

	if got := rec.Header().Get("Location"); got == path {
		return
	}

	tb.Fatalf("htmxtest.AssertRedirect: neither HX-Redirect %q nor Location %q is %q",
		rec.Header().Get(htmx.HeaderRedirect), rec.Header().Get("Location"), path)
}

// AssertNoRedirect fails the test when the response redirects anywhere.
func AssertNoRedirect(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	if rec.Header().Get(htmx.HeaderRedirect) != "" || rec.Header().Get("Location") != "" {
		tb.Fatalf("htmxtest.AssertNoRedirect: response redirects to %q or %q",
			rec.Header().Get(htmx.HeaderRedirect), rec.Header().Get("Location"))
	}
}

// AssertRefresh fails the test when HX-Refresh is not "true".
func AssertRefresh(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderRefresh, htmx.HeaderTrue)
}

// AssertNoRefresh fails the test when HX-Refresh is set to "true".
func AssertNoRefresh(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	if rec.Header().Get(htmx.HeaderRefresh) == htmx.HeaderTrue {
		tb.Fatal("htmxtest.AssertNoRefresh: HX-Refresh is true")
	}
}

// AssertRetarget fails the test when HX-Retarget differs from selector.
func AssertRetarget(tb testing.TB, rec *httptest.ResponseRecorder, selector string) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderRetarget, selector)
}

// AssertOOB fails the test when the body has no out-of-band envelope for id.
func AssertOOB(tb testing.TB, rec *httptest.ResponseRecorder, id string) {
	tb.Helper()

	if !HasOOB(rec.Body.String(), id) {
		tb.Fatalf(
			"htmxtest.AssertOOB: no out-of-band envelope for %q in body: %s",
			id,
			rec.Body.String(),
		)
	}
}

// AssertNoScripts fails the test when the body contains a script tag.
func AssertNoScripts(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	if HasScript(rec.Body.String()) {
		tb.Fatalf("htmxtest.AssertNoScripts: body contains a script tag: %s", rec.Body.String())
	}
}

// AssertBody fails the test when the body differs from want.
func AssertBody(tb testing.TB, rec *httptest.ResponseRecorder, want string) {
	tb.Helper()

	if rec.Body.String() != want {
		tb.Fatalf("htmxtest.AssertBody: got %q, want %q", rec.Body.String(), want)
	}
}

// AssertScope fails the test when the load scope of the request differs.
func AssertScope(tb testing.TB, r *http.Request, want htmx.LoadScope) {
	tb.Helper()

	if got := htmx.LoadScopeFor(r); got != want {
		tb.Fatalf("htmxtest.AssertScope: got %s, want %s", got, want)
	}
}
