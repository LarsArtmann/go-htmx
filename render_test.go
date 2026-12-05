package htmx_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	renderTestPageBody     = "<html><body>page</body></html>"
	renderTestFragmentBody = "<div>fragment</div>"
)

var (
	errRenderBoom     = errors.New("templ explosion")
	errClientWentAway = errors.New("client went away")
	errWriteRefused   = errors.New("write refused")
)

type stubPage string

func (s stubPage) Render(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, string(s))

	return err
}

type halfRenderer string

func (h halfRenderer) Render(_ context.Context, w io.Writer) error {
	_, _ = io.WriteString(w, string(h))

	return errRenderBoom
}

type brokenWriter struct{ headers http.Header }

func (b *brokenWriter) Header() http.Header { return b.headers }

func (b *brokenWriter) Write([]byte) (int, error) { return 0, errClientWentAway }

func (b *brokenWriter) WriteHeader(int) {}

type failAfterWriter struct{ remaining int }

func (f *failAfterWriter) Write(p []byte) (int, error) {
	if f.remaining <= 0 {
		return 0, errWriteRefused
	}

	f.remaining--

	return len(p), nil
}

type spyWriter struct {
	headers  http.Header
	statuses []int
	writes   int
}

func newSpyWriter() *spyWriter {
	return &spyWriter{headers: http.Header{}}
}

func (s *spyWriter) Header() http.Header { return s.headers }

func (s *spyWriter) WriteHeader(status int) {
	s.statuses = append(s.statuses, status)
}

func (s *spyWriter) Write(p []byte) (int, error) {
	s.writes++

	return len(p), nil
}

func renderTestRequest(headers map[string]string) *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	for key, value := range headers {
		r.Header.Set(key, value)
	}

	return r
}

func renderTestFragmentRequest() map[string]string {
	return map[string]string{
		htmx.HeaderRequest: htmx.HeaderTrue,
		htmx.HeaderTarget:  "#row-1",
	}
}

func renderTestString(r htmx.Renderer) string {
	var buf bytes.Buffer
	Expect(r.Render(context.Background(), &buf)).To(Succeed())

	return buf.String()
}

var _ = Describe("Render", func() {
	DescribeTable("page or fragment selection",
		func(headers map[string]string, want string) {
			rec := httptest.NewRecorder()

			err := htmx.Render(
				rec,
				renderTestRequest(headers),
				stubPage(renderTestPageBody),
				stubPage(renderTestFragmentBody),
			)

			Expect(err).NotTo(HaveOccurred())
			Expect(rec.Code).To(Equal(http.StatusOK))
			Expect(rec.Body.String()).To(Equal(want))
		},
		Entry("a plain browser request gets the page", map[string]string{}, renderTestPageBody),
		Entry(
			"a targeted HTMX request gets the fragment",
			renderTestFragmentRequest(),
			renderTestFragmentBody,
		),
		Entry(
			"a boosted navigation without a target gets the page",
			map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderBoosted: htmx.HeaderTrue,
			},
			renderTestPageBody,
		),
		Entry(
			"a history restore gets the page",
			map[string]string{
				htmx.HeaderRequest:        htmx.HeaderTrue,
				htmx.HeaderTarget:         "#row-1",
				htmx.HeaderHistoryRestore: htmx.HeaderTrue,
			},
			renderTestPageBody,
		),
	)

	It("sends the html content type and nosniff on success", func() {
		rec := httptest.NewRecorder()

		err := htmx.Render(
			rec,
			renderTestRequest(renderTestFragmentRequest()),
			stubPage(renderTestPageBody),
			stubPage(renderTestFragmentBody),
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(rec.Header().Get("Content-Type")).To(Equal(htmx.ContentTypeHTML))
		Expect(rec.Header().Get("X-Content-Type-Options")).To(Equal("nosniff"))
	})

	It("renders the page when the fragment renderer is nil on a page request", func() {
		rec := httptest.NewRecorder()

		err := htmx.Render(rec, renderTestRequest(nil), stubPage(renderTestPageBody), nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(rec.Body.String()).To(Equal(renderTestPageBody))
	})

	It("sends the WithStatus code with the page body", func() {
		rec := httptest.NewRecorder()

		err := htmx.Render(
			rec,
			renderTestRequest(nil),
			stubPage(renderTestPageBody),
			stubPage(renderTestFragmentBody),
			htmx.WithStatus(http.StatusNotFound),
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(rec.Code).To(Equal(http.StatusNotFound))
		Expect(rec.Body.String()).To(Equal(renderTestPageBody))
	})

	DescribeTable("a failed render writes nothing and returns the classified error",
		func(headers map[string]string, page, fragment htmx.Renderer, wantCause string) {
			spy := newSpyWriter()

			err := htmx.Render(spy, renderTestRequest(headers), page, fragment)

			Expect(err).To(HaveOccurred())
			Expect(errorfamily.Code(err)).To(Equal(htmx.CodeRenderFailed))
			Expect(errorfamily.Classify(err)).To(Equal(errorfamily.Corruption))
			Expect(errorfamily.HTTPStatus(err)).To(Equal(http.StatusInternalServerError))
			Expect(err).To(MatchError(ContainSubstring(wantCause)))
			Expect(spy.statuses).To(BeEmpty())
			Expect(spy.writes).To(Equal(0))
			Expect(spy.headers).To(BeEmpty())
		},
		Entry(
			"the page fails half way",
			map[string]string{},
			halfRenderer("<html><body>half"),
			stubPage(renderTestFragmentBody),
			"templ explosion",
		),
		Entry(
			"the fragment fails half way",
			renderTestFragmentRequest(),
			stubPage(renderTestPageBody),
			halfRenderer("<div>half"),
			"templ explosion",
		),
		Entry(
			"the fragment the request needs is nil",
			renderTestFragmentRequest(),
			stubPage(renderTestPageBody),
			htmx.Renderer(nil),
			"nil renderer",
		),
		Entry(
			"the page the request needs is nil",
			map[string]string{},
			htmx.Renderer(nil),
			stubPage(renderTestFragmentBody),
			"nil renderer",
		),
		Entry(
			"an out-of-band inner render fails",
			renderTestFragmentRequest(),
			stubPage(renderTestPageBody),
			htmx.OOB("notification-count", halfRenderer("<span>half")),
			"templ explosion",
		),
	)

	It("leaves the answer to the caller, who passes the error to ErrorHandler once", func() {
		rec := httptest.NewRecorder()

		err := htmx.Render(
			rec,
			renderTestRequest(renderTestFragmentRequest()),
			stubPage(renderTestPageBody),
			halfRenderer("<div>half"),
		)

		Expect(err).To(HaveOccurred())
		Expect(rec.Header()).To(BeEmpty())
		Expect(rec.Body.Len()).To(Equal(0))

		flash := httptest.NewRecorder()
		htmx.ErrorHandler(
			htmx.ErrorConfig{},
		)(
			flash,
			renderTestRequest(renderTestFragmentRequest()),
			err,
		)

		Expect(flash.Code).To(Equal(http.StatusOK))
		Expect(flash.Header().Get(htmx.HeaderRetarget)).To(Equal("#flash"))
		Expect(flash.Header().Get(htmx.HeaderReswap)).To(Equal("innerHTML"))
		Expect(flash.Body.String()).To(Equal("The page could not be displayed. Reload the page."))

		page := httptest.NewRecorder()
		htmx.ErrorHandler(htmx.ErrorConfig{})(page, renderTestRequest(nil), err)

		Expect(page.Code).To(Equal(http.StatusInternalServerError))
		Expect(page.Body.String()).To(Equal("The page could not be displayed. Reload the page.\n"))
	})

	It("wraps the error when the body write fails after the success path started", func() {
		bw := &brokenWriter{headers: http.Header{}}

		err := htmx.Render(
			bw,
			renderTestRequest(nil),
			stubPage(renderTestPageBody),
			stubPage(renderTestFragmentBody),
		)

		Expect(err).To(HaveOccurred())
		Expect(errorfamily.Code(err)).To(Equal(htmx.CodeRenderFailed))
	})

	It("sends an OOB fragment through the render seam with its envelope intact", func() {
		rec := httptest.NewRecorder()

		err := htmx.Render(
			rec,
			renderTestRequest(renderTestFragmentRequest()),
			stubPage(renderTestPageBody),
			htmx.OOB("notification-count", stubPage("<span>3</span>")),
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(rec.Code).To(Equal(http.StatusOK))
		Expect(
			rec.Body.String(),
		).To(Equal(`<div id="notification-count" hx-swap-oob="true"><span>3</span></div>`))
	})
})

var _ = Describe("OOB", func() {
	It("wraps the fragment in the envelope with the default swap", func() {
		out := renderTestString(htmx.OOB("notification-count", stubPage("<span>3</span>")))

		Expect(
			out,
		).To(Equal(`<div id="notification-count" hx-swap-oob="true"><span>3</span></div>`))
	})

	It("uses the given swap strategy", func() {
		out := renderTestString(htmx.OOB("flash", stubPage("<p>saved</p>"), htmx.SwapBeforeEnd))

		Expect(out).To(Equal(`<div id="flash" hx-swap-oob="beforeend"><p>saved</p></div>`))
	})

	It("escapes the id for the double-quoted attribute context", func() {
		out := renderTestString(htmx.OOB(`we"ird<&`, stubPage("<p>x</p>")))

		Expect(out).To(Equal(`<div id="we&#34;ird&lt;&amp;" hx-swap-oob="true"><p>x</p></div>`))
	})

	It("passes a fragment through when it already carries hx-swap-oob", func() {
		inner := stubPage(`<div id="mine" hx-swap-oob="true"><p>mine</p></div>`)

		Expect(
			renderTestString(htmx.OOB("other", inner)),
		).To(Equal(`<div id="mine" hx-swap-oob="true"><p>mine</p></div>`))
	})

	It("propagates an envelope write failure", func() {
		err := htmx.OOB("flash", stubPage("<p>saved</p>")).
			Render(context.Background(), &failAfterWriter{})

		Expect(err).To(MatchError(ContainSubstring("write refused")))
	})

	It("propagates a body write failure inside the envelope", func() {
		err := htmx.OOB("flash", stubPage("<p>saved</p>")).
			Render(context.Background(), &failAfterWriter{remaining: 1})

		Expect(err).To(MatchError(ContainSubstring("write refused")))
	})
})

var _ = Describe("OOBHTML", func() {
	DescribeTable("envelope shape",
		func(id, html string, swap []htmx.SwapStrategy, want string) {
			Expect(htmx.OOBHTML(id, html, swap...)).To(Equal(want))
		},
		Entry(
			"default swap",
			"notifications",
			"<div>new item</div>",
			nil,
			`<div id="notifications" hx-swap-oob="true"><div>new item</div></div>`,
		),
		Entry(
			"custom swap",
			"ticker",
			"<p>up</p>",
			[]htmx.SwapStrategy{htmx.SwapAfterBegin},
			`<div id="ticker" hx-swap-oob="afterbegin"><p>up</p></div>`,
		),
		Entry(
			"an empty strategy falls back to the default",
			"ticker",
			"<p>up</p>",
			[]htmx.SwapStrategy{htmx.SwapStrategy("")},
			`<div id="ticker" hx-swap-oob="true"><p>up</p></div>`,
		),
		Entry(
			"escaped id",
			`a"b`,
			"<p>y</p>",
			nil,
			`<div id="a&#34;b" hx-swap-oob="true"><p>y</p></div>`,
		),
		Entry(
			"pass-through of an html that already carries hx-swap-oob",
			"other",
			`<div hx-swap-oob="afterend" id="mine">mine</div>`,
			nil,
			`<div hx-swap-oob="afterend" id="mine">mine</div>`,
		),
	)
})
