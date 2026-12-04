package htmx_test

import (
	"context"
	"net/http"
	"net/http/httptest"

	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Middleware", func() {
	DescribeTable(
		"stores the parsed request in the context",
		func(headers map[string]string, wantScope htmx.LoadScope) {
			req := newRequestWithHeaders(headers)
			// What a handler gets by parsing the raw headers itself.
			want := htmx.ParseRequest(req)

			var fromContext *htmx.Request

			var scope htmx.LoadScope

			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				fromContext = htmx.FromContext(r.Context())
				scope = htmx.LoadScopeFor(r)
			})
			chain := htmx.Middleware(handler)
			chain.ServeHTTP(httptest.NewRecorder(), req)

			Expect(fromContext).NotTo(BeNil())
			// The context carries the same facts a fresh ParseRequest yields.
			Expect(fromContext).To(Equal(want))
			Expect(scope).To(Equal(wantScope))
		},
		Entry(
			"for an HTMX request",
			map[string]string{
				htmx.HeaderRequest:     htmx.HeaderTrue,
				htmx.HeaderTarget:      "#user-list",
				htmx.HeaderTriggerName: "save",
				htmx.HeaderPrompt:      "sure?",
			},
			htmx.ScopeFragment,
		),
		Entry("for a plain browser request", map[string]string{}, htmx.ScopePage),
	)

	It("passes through to the next handler", func() {
		called := false
		handler := htmx.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			called = true
		}))
		handler.ServeHTTP(httptest.NewRecorder(), newRequestWithHeaders(nil))

		Expect(called).To(BeTrue())
	})
})

// newRequestWithHeaders returns a GET request carrying the given headers.
func newRequestWithHeaders(headers map[string]string) *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	for key, value := range headers {
		r.Header.Set(key, value)
	}

	return r
}
