package htmx_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Request parsing coverage", func() {
	DescribeTable(
		"ParseRequest",
		func(headers map[string]string, want htmx.Request) {
			r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
			for key, value := range headers {
				r.Header.Set(key, value)
			}

			Expect(*htmx.ParseRequest(r)).To(Equal(want))
		},
		Entry("no HTMX headers", map[string]string{}, htmx.Request{}),
		Entry(
			"Hx-Request true",
			map[string]string{htmx.HeaderRequest: htmx.HeaderTrue},
			htmx.Request{IsHTMX: true},
		),
		Entry(
			"boosted",
			map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderBoosted: htmx.HeaderTrue,
			},
			htmx.Request{IsHTMX: true, IsBoosted: true},
		),
		Entry(
			"history restore",
			map[string]string{
				htmx.HeaderRequest:        htmx.HeaderTrue,
				htmx.HeaderHistoryRestore: htmx.HeaderTrue,
			},
			htmx.Request{IsHTMX: true, IsHistoryRestore: true},
		),
		Entry(
			"prompt",
			map[string]string{htmx.HeaderPrompt: "sure?"},
			htmx.Request{Prompt: "sure?"},
		),
		Entry(
			"trigger name",
			map[string]string{htmx.HeaderTriggerName: "save"},
			htmx.Request{TriggerName: "save"},
		),
	)

	It("canonicalizes header names on the wire, so only Header.Get finds them", func() {
		// The wire spelling is "HX-Request"; net/http stores the key in its
		// canonical form, "Hx-Request", so the HX- lookup finds nothing.
		r := readWireRequest("GET / HTTP/1.1\r\nHX-Request: true\r\nHX-Trigger-Name: save\r\n\r\n")

		// A staticcheck SA1008 exemption is not needed: the lookup key is a
		// variable on purpose, because the non-canonical spelling IS the point.
		wireSpelling := "HX-Request"
		Expect(r.Header[wireSpelling]).To(BeEmpty())
		Expect(r.Header[htmx.HeaderRequest]).To(Equal([]string{htmx.HeaderTrue}))

		parsed := htmx.ParseRequest(r)
		Expect(parsed.IsHTMX).To(BeTrue())
		Expect(parsed.TriggerName).To(Equal("save"))
	})

	It("parses every HTMX header into the Request", func() {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
		r.Header.Set(htmx.HeaderBoosted, htmx.HeaderTrue)
		r.Header.Set(htmx.HeaderHistoryRestore, htmx.HeaderTrue)
		r.Header.Set(htmx.HeaderTarget, "#main")
		r.Header.Set(htmx.HeaderTrigger, "btn-id")
		r.Header.Set(htmx.HeaderTriggerName, "save")
		r.Header.Set(htmx.HeaderPrompt, "sure?")
		r.Header.Set(htmx.HeaderCurrentURL, "/elsewhere")

		handler := htmx.ParseRequest(r)
		Expect(handler.IsHTMX).To(BeTrue())
		Expect(handler.IsBoosted).To(BeTrue())
		Expect(handler.IsHistoryRestore).To(BeTrue())
		Expect(handler.Target).To(Equal("#main"))
		Expect(handler.TriggerID).To(Equal("btn-id"))
		Expect(handler.TriggerName).To(Equal("save"))
		Expect(handler.Prompt).To(Equal("sure?"))
		Expect(handler.CurrentURL).To(Equal("/elsewhere"))

		// A history restoration renders the full page even over HTMX.
		Expect(handler.RenderPartial()).To(BeFalse())
	})

	It("renders a partial for plain HTMX requests", func() {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

		h := htmx.ParseRequest(r)
		Expect(h.RenderPartial()).To(BeTrue())
	})

	It("round-trips the parsed Request through the context", func() {
		h := htmx.ParseRequest(httest())
		ctx := htmx.WithRequest(context.Background(), h)
		Expect(htmx.FromContext(ctx)).To(Equal(h))
	})

	It("prefers the context Request for the package-level accessors", func() {
		h := htmx.ParseRequest(httest())
		r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/x", nil).
			WithContext(
				htmx.WithRequest(context.Background(), h),
			)
		// The raw headers are absent; only the context Request can answer.
		Expect(htmx.RenderPartial(r)).To(BeTrue())
		Expect(htmx.TriggerName(r)).To(Equal("save"))
	})

	It("answers every package-level accessor from the context Request when one exists", func() {
		parsed := htmx.ParseRequest(fullHTMXRequest())
		// The raw headers are absent; only the context Request can answer.
		r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/x", nil).
			WithContext(
				htmx.WithRequest(context.Background(), parsed),
			)

		Expect(htmx.IsRequest(r)).To(BeTrue())
		Expect(htmx.IsBoosted(r)).To(BeTrue())
		Expect(htmx.IsHistoryRestore(r)).To(BeTrue())
		Expect(htmx.Target(r)).To(Equal("#main"))
		Expect(htmx.Trigger(r)).To(Equal("btn-id"))
		Expect(htmx.TriggerName(r)).To(Equal("save"))
		Expect(htmx.Prompt(r)).To(Equal("sure?"))
		Expect(htmx.CurrentURL(r)).To(Equal("/elsewhere"))
	})

	It("falls back to raw headers when no context Request exists", func() {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
		Expect(htmx.RenderPartial(r)).To(BeTrue())

		r.Header.Set(htmx.HeaderHistoryRestore, htmx.HeaderTrue)
		Expect(htmx.RenderPartial(r)).To(BeFalse())

		r.Header.Set(htmx.HeaderTriggerName, "fallback")
		Expect(htmx.TriggerName(r)).To(Equal("fallback"))
	})
})

func httest() *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderTriggerName, "save")

	return r
}

// fullHTMXRequest carries every HTMX request header.
func fullHTMXRequest() *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderBoosted, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderHistoryRestore, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderTarget, "#main")
	r.Header.Set(htmx.HeaderTrigger, "btn-id")
	r.Header.Set(htmx.HeaderTriggerName, "save")
	r.Header.Set(htmx.HeaderPrompt, "sure?")
	r.Header.Set(htmx.HeaderCurrentURL, "/elsewhere")

	return r
}

// readWireRequest parses a request from raw wire bytes, the way the server
// does, so header names go through net/http's canonicalization.
func readWireRequest(raw string) *http.Request {
	r, err := http.ReadRequest(bufio.NewReader(strings.NewReader(raw)))
	Expect(err).NotTo(HaveOccurred())

	_ = r.Body.Close()

	return r
}
