package htmxtest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-htmx"
)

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

// MustRender runs the renderer and fails the test when it fails.
func MustRender(tb testing.TB, r htmx.Renderer) string {
	tb.Helper()

	out, err := Render(r)
	if err != nil {
		tb.Fatalf("htmxtest.MustRender: render failed: %v", err)
	}

	return out
}
