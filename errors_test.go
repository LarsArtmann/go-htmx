package htmx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	errBoom       = errors.New("boom")
	errDiskOnFire = errors.New("disk on fire")
)

var _ = Describe("Error contract", func() {
	authError := func() error {
		return errorfamily.NewRejection(htmx.CodeUnauthorized, "authentication required")
	}
	forbiddenError := func() error {
		return errorfamily.NewRejection(htmx.CodeForbidden, "insufficient permissions")
	}
	decodeError := func() error {
		return errorfamily.NewRejection("decode_failed", "failed to decode request body")
	}

	htmxRequest := func() *http.Request {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

		return r
	}
	browserRequest := func() *http.Request {
		return httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	}
	serve := func(
		handler func(http.ResponseWriter, *http.Request, error),
		r *http.Request,
		err error,
	) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler(w, r, err)

		return w
	}

	DescribeTable("ErrorHandler branch 1: HTMX auth redirect",
		func(cfg htmx.ErrorConfig, err error, wantStatus int, wantLogin string) {
			w := serve(htmx.ErrorHandler(cfg), htmxRequest(), err)

			Expect(w.Code).To(Equal(wantStatus))
			Expect(w.Header().Get(htmx.HeaderRedirect)).To(Equal(wantLogin))
			Expect(w.Header().Get(htmx.HeaderRetarget)).To(BeEmpty())
			Expect(w.Body.String()).To(BeEmpty())
		},
		Entry(
			"unauthorized uses the default login URL and 401",
			htmx.ErrorConfig{}, authError(), http.StatusUnauthorized, "/login",
		),
		Entry(
			"forbidden uses the default login URL and 403",
			htmx.ErrorConfig{}, forbiddenError(), http.StatusForbidden, "/login",
		),
		Entry(
			"a custom LoginURL overrides the default",
			htmx.ErrorConfig{LoginURL: "/signin"}, authError(), http.StatusUnauthorized, "/signin",
		),
		Entry(
			"a domain unauthorized wrapped by a non-auth coded error is still detected",
			htmx.ErrorConfig{},
			errorfamily.WrapTransient(authError(), "dispatch_failed", "command dispatch failed"),
			http.StatusUnauthorized, "/login",
		),
		Entry(
			"a joined error containing an auth error is detected",
			htmx.ErrorConfig{},
			errors.Join(errDiskOnFire, authError()),
			http.StatusUnauthorized, "/login",
		),
		Entry(
			"a custom IsAuthError can promote any error",
			htmx.ErrorConfig{IsAuthError: func(err error) bool { return true }},
			decodeError(),
			http.StatusBadRequest, "/login",
		),
	)

	It("honours a custom IsAuthError that rejects the auth codes", func() {
		cfg := htmx.ErrorConfig{IsAuthError: func(err error) bool { return false }}
		w := serve(htmx.ErrorHandler(cfg), htmxRequest(), authError())

		Expect(w.Code).To(Equal(http.StatusOK))
		Expect(w.Header().Get(htmx.HeaderRedirect)).To(BeEmpty())
		Expect(w.Header().Get(htmx.HeaderRetarget)).To(Equal("#flash"))
	})

	DescribeTable("IsAuthError walks the whole unwrap chain",
		func(err error, want bool) {
			Expect(htmx.IsAuthError(err)).To(Equal(want))
		},
		Entry("nil is not an auth error", error(nil), false),
		Entry("an unauthorized code is an auth error", authError(), true),
		Entry("a forbidden code is an auth error", forbiddenError(), true),
		Entry(
			"an auth code under a non-auth coded wrapper is an auth error",
			errorfamily.WrapTransient(authError(), "dispatch_failed", "command dispatch failed"),
			true,
		),
		Entry(
			"a joined error containing an auth code is an auth error",
			errors.Join(errBoom, forbiddenError()),
			true,
		),
		Entry(
			"a joined pair of auth errors stops at the first match",
			errors.Join(authError(), forbiddenError()),
			true,
		),
		Entry("a non-auth coded error is not an auth error", decodeError(), false),
		Entry("a plain error is not an auth error", errBoom, false),
	)

	DescribeTable("ErrorHandler branch 2: HTMX flash",
		func(cfg htmx.ErrorConfig, err error, wantTarget string, wantSwap string, wantBody string) {
			responseWriter := serve(htmx.ErrorHandler(cfg), htmxRequest(), err)

			Expect(responseWriter.Code).To(Equal(http.StatusOK))
			Expect(responseWriter.Header().Get(htmx.HeaderRetarget)).To(Equal(wantTarget))
			Expect(responseWriter.Header().Get(htmx.HeaderReswap)).To(Equal(wantSwap))
			Expect(responseWriter.Header().Get("Content-Type")).To(Equal(htmx.ContentTypePlain))
			Expect(responseWriter.Header().Get(htmx.HeaderRedirect)).To(BeEmpty())
			Expect(responseWriter.Body.String()).To(Equal(wantBody))
		},
		Entry(
			"a non-auth coded error keeps its text under the default flash config",
			htmx.ErrorConfig{}, decodeError(), "#flash", "innerHTML",
			"[rejection:decode_failed] failed to decode request body",
		),
		Entry(
			"a custom flash target and swap are used",
			htmx.ErrorConfig{FlashTarget: "#errors", FlashSwap: "outerHTML"},
			decodeError(), "#errors", "outerHTML",
			"[rejection:decode_failed] failed to decode request body",
		),
		Entry(
			"an auth error demoted by a custom IsAuthError flashes its text",
			htmx.ErrorConfig{IsAuthError: func(err error) bool { return false }},
			authError(), "#flash", "innerHTML", "[rejection:unauthorized] authentication required",
		),
		Entry(
			"a server fault is redacted to the family default message",
			htmx.ErrorConfig{},
			errorfamily.NewInfrastructure("db_nil", "db connection is nil"),
			"#flash", "innerHTML", "The service is currently unavailable. Please try again later.",
		),
		Entry(
			"a nil error flashes the family default message",
			htmx.ErrorConfig{}, error(nil), "#flash", "innerHTML", "An internal error occurred.",
		),
	)

	DescribeTable("ErrorHandler branch 3: browser without Page",
		func(cfg htmx.ErrorConfig, err error, wantStatus int, wantBody string) {
			responseWriter := serve(htmx.ErrorHandler(cfg), browserRequest(), err)

			Expect(responseWriter.Code).To(Equal(wantStatus))
			Expect(responseWriter.Header().Get("Content-Type")).To(Equal(htmx.ContentTypePlain))
			Expect(responseWriter.Header().Get(htmx.HeaderRedirect)).To(BeEmpty())
			Expect(responseWriter.Header().Get(htmx.HeaderRetarget)).To(BeEmpty())
			Expect(responseWriter.Body.String()).To(Equal(wantBody))
		},
		Entry(
			"an auth error answers with its raw text and 401",
			htmx.ErrorConfig{}, authError(), http.StatusUnauthorized,
			"[rejection:unauthorized] authentication required\n",
		),
		Entry(
			"a server fault is redacted to the family default message",
			htmx.ErrorConfig{},
			errorfamily.NewCorruption("schema_break", "internal schema details leak"),
			http.StatusInternalServerError,
			"Data appears to be corrupted. This requires manual intervention.\n",
		),
		Entry(
			"a nil error answers 500 with the family default message",
			htmx.ErrorConfig{},
			error(nil),
			http.StatusInternalServerError,
			"An internal error occurred.\n",
		),
	)

	It("delegates the browser branch to Page when one is set", func() {
		err := authError()

		var seen error

		cfg := htmx.ErrorConfig{
			Page: func(w http.ResponseWriter, r *http.Request, err error) {
				seen = err

				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte("styled page"))
			},
		}

		w := serve(htmx.ErrorHandler(cfg), browserRequest(), err)

		Expect(seen).To(BeIdenticalTo(err))
		Expect(w.Code).To(Equal(http.StatusForbidden))
		Expect(w.Body.String()).To(Equal("styled page"))
	})

	DescribeTable(
		"ErrorStatus",
		func(err error, want int) {
			Expect(htmx.ErrorStatus(err)).To(Equal(want))
		},
		Entry("nil is 500", error(nil), http.StatusInternalServerError),
		Entry(
			"an unclassified error fails open as Transient",
			errBoom,
			http.StatusServiceUnavailable,
		),
		Entry(
			"a Rejection is 400",
			errorfamily.NewRejection("decode_failed", "bad body"),
			http.StatusBadRequest,
		),
		Entry(
			"a Conflict is 409",
			errorfamily.NewConflict("duplicate", "already exists"),
			http.StatusConflict,
		),
		Entry(
			"an Infrastructure fault is 503",
			errorfamily.NewInfrastructure("db_nil", "db is nil"),
			http.StatusServiceUnavailable,
		),
		Entry(
			"a Corruption fault is 500",
			errorfamily.NewCorruption("schema_break", "corrupt"),
			http.StatusInternalServerError,
		),
		Entry(
			"unauthorized is 401",
			errorfamily.NewRejection(htmx.CodeUnauthorized, "auth"),
			http.StatusUnauthorized,
		),
		Entry(
			"forbidden is 403",
			errorfamily.NewRejection(htmx.CodeForbidden, "perms"),
			http.StatusForbidden,
		),
		Entry(
			"an auth code under a non-auth wrapper still maps to its own status",
			errorfamily.WrapTransient(
				errorfamily.NewRejection(htmx.CodeUnauthorized, "auth"),
				"dispatch_failed",
				"dispatch failed",
			),
			http.StatusUnauthorized,
		),
		Entry(
			"a joined error containing an auth code maps to its own status",
			errors.Join(errBoom, errorfamily.NewRejection(htmx.CodeForbidden, "perms")),
			http.StatusForbidden,
		),
		Entry(
			"an explicit HTTPStatuser override beats the family default",
			errorfamily.NewRejection("gone", "gone away").WithHTTPStatus(http.StatusNotFound),
			http.StatusNotFound,
		),
	)

	DescribeTable("SafeDetail",
		func(err error, want string) {
			Expect(htmx.SafeDetail(err)).To(Equal(want))
		},
		Entry("nil has a fixed server-fault text", error(nil), "An internal error occurred."),
		Entry(
			"an unclassified error is redacted as a server fault",
			errBoom,
			"A temporary error occurred. Please try again in a few moments.",
		),
		Entry(
			"a client fault keeps its text",
			errorfamily.NewRejection("decode_failed", "failed to decode request body"),
			"[rejection:decode_failed] failed to decode request body",
		),
		Entry(
			"an auth error keeps its text",
			errorfamily.NewRejection(htmx.CodeUnauthorized, "authentication required"),
			"[rejection:unauthorized] authentication required",
		),
		Entry(
			"a server fault never echoes its text",
			errorfamily.NewInfrastructure("db_nil", "db connection is nil"),
			"The service is currently unavailable. Please try again later.",
		),
	)

	It("sets Hx-Refresh true", func() {
		w := httptest.NewRecorder()
		htmx.Refresh(w, true)

		Expect(w.Header().Get(htmx.HeaderRefresh)).To(Equal("true"))
	})

	It("sets Hx-Refresh false", func() {
		w := httptest.NewRecorder()
		htmx.Refresh(w, false)

		Expect(w.Header().Get(htmx.HeaderRefresh)).To(Equal("false"))
	})
})
