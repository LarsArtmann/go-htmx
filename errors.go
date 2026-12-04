package htmx

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	// CodeUnauthorized is the cross-module auth error code for a missing or
	// expired authentication. It is the convention cqrs-htmx and usermgmt
	// share, so auth errors are recognised by code across module boundaries
	// instead of by sentinel identity.
	CodeUnauthorized = "unauthorized"
	// CodeForbidden is the cross-module auth error code for missing
	// permission on an authenticated request. Like CodeUnauthorized it is
	// matched by code, not by sentinel identity, so every module can define
	// its own sentinels and still share the error contract.
	CodeForbidden = "forbidden"
)

const (
	defaultLoginURL    = "/login"
	defaultFlashTarget = "#flash"
	defaultFlashSwap   = string(SwapInnerHTML)
)

var errNilReported error = errorfamily.NewOrchestration(
	"htmx_nil_error",
	"the error handler was invoked without an error",
)

// ErrorConfig configures ErrorHandler. The zero value is valid and applies
// every default, so the minimal wiring is ErrorHandler(ErrorConfig{}).
type ErrorConfig struct {
	// LoginURL is the HX-Redirect target for HTMX auth failures; the empty
	// string means "/login".
	LoginURL string
	// FlashTarget is the HX-Retarget value for HTMX error flashes; the
	// empty string means "#flash".
	FlashTarget string
	// FlashSwap is the HX-Reswap value for HTMX error flashes; the empty
	// string means "innerHTML".
	FlashSwap string
	// IsAuthError decides whether an error counts as an auth failure for
	// the redirect branch. The nil function means the package function
	// IsAuthError, which matches the codes CodeUnauthorized and
	// CodeForbidden anywhere in the unwrap chain.
	IsAuthError func(error) bool
	// Page renders the browser response for an error, keeping the app's
	// styled page and the real status. The nil function means http.Error
	// with SafeDetail(err) and ErrorStatus(err).
	Page func(http.ResponseWriter, *http.Request, error)
}

// ErrorHandler returns the error handler described by cfg. Defaults are
// applied when ErrorHandler is called: the empty LoginURL becomes "/login",
// the empty FlashTarget becomes "#flash", the empty FlashSwap becomes
// "innerHTML" and a nil IsAuthError becomes the package function IsAuthError.
//
// The returned handler resolves an error in the following order, first match
// wins:
//
//  1. HTMX request (IsRequest) and auth error: the response carries
//     HX-Redirect: cfg.LoginURL and the error's own status (ErrorStatus, so
//     401 or 403 for the auth codes) and no body.
//  2. Any other HTMX request: status 200 with HX-Retarget:
//     cfg.FlashTarget, HX-Reswap: cfg.FlashSwap and SafeDetail(err) as
//     text/plain; charset=utf-8. An error status would make the runtimes
//     skip the swap, so the flash rides the success path.
//  3. Browser request: cfg.Page when set, so the app keeps its styled page
//     and the real status; otherwise http.Error with SafeDetail(err) and
//     ErrorStatus(err).
//
// Status range the vendored runtimes honour for HX-Redirect, measured on the
// embedded runtime files: both static/htmx.min.js (htmx 2.0.11) and
// static/htmx4.min.js (htmx 4.0.1) honour the header on ANY response status,
// so the redirect branch uses the error's own status instead of a fixed 3xx.
//
// In htmx 2.0.11 the AJAX onload calls the response handler for every status
// (M is the handler, default handleAjaxResponse), and inside it the
// HX-Redirect check runs before the status-based swap decision (Xn matches
// cfg.responseHandling, whose codes "204", "[23].." and "[45].." only decide
// swapping, which is unreachable after the redirect early return):
//
//	g.onload=function(){try{const t=Ln(r);H.pathInfo.responsePath=Nn(g);M(r,H);...
//	...const l=H(n,"HX-Refresh")&&n.getResponseHeader("HX-Refresh")==="true";
//	if(H(n,"HX-Redirect")){e.keepIndicators=true;Y.location.href=n.getResponseHeader("HX-Redirect");l&&Y.location.reload();return}
//	const c=Fn(t,e);const u=Xn(n);...
//
// In htmx 4.0.1 the comma expression makes the redirect handler #de(e) the if
// condition regardless of status; the status>=400 check only triggers the
// htmx:response:error event:
//
//	if(e.response.status>=400&&this.#L(t,"htmx:response:error",{ctx:e}),this.#de(e))return void(e.keepIndicators=!0);
//	#de(t){if("true"===t.hx.refresh)return this._loc.reload(),!0;if(t.hx.redirect)return this._loc.href=t.hx.redirect,!0;...
//
// A nil err is treated as a server fault: the handler replaces it with a
// coded Orchestration error, so the redirect and browser branches answer 500
// and the HTMX flash answers 200 (the flash always answers 200) with the
// family's public default message "An internal error occurred.".
func ErrorHandler(cfg ErrorConfig) func(http.ResponseWriter, *http.Request, error) {
	if cfg.LoginURL == "" {
		cfg.LoginURL = defaultLoginURL
	}

	if cfg.FlashTarget == "" {
		cfg.FlashTarget = defaultFlashTarget
	}

	if cfg.FlashSwap == "" {
		cfg.FlashSwap = defaultFlashSwap
	}

	isAuth := cfg.IsAuthError
	if isAuth == nil {
		isAuth = IsAuthError
	}

	return func(responseWriter http.ResponseWriter, r *http.Request, err error) {
		if err == nil {
			err = errNilReported
		}

		if IsRequest(r) && isAuth(err) {
			responseWriter.Header().Set(HeaderRedirect, cfg.LoginURL)
			responseWriter.WriteHeader(ErrorStatus(err))

			return
		}

		if IsRequest(r) {
			responseWriter.Header().Set(HeaderRetarget, cfg.FlashTarget)
			responseWriter.Header().Set(HeaderReswap, cfg.FlashSwap)
			responseWriter.Header().Set("Content-Type", ContentTypePlain)
			responseWriter.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(
				responseWriter,
				SafeDetail(err),
			) //nolint:erraudit // the status is sent, a failed body write has no reporter

			return
		}

		if cfg.Page != nil {
			cfg.Page(responseWriter, r, err)

			return
		}

		http.Error(responseWriter, SafeDetail(err), ErrorStatus(err))
	}
}

// IsAuthError reports whether any error in the whole unwrap chain, joined
// errors included, carries the code CodeUnauthorized or CodeForbidden. The
// walk visits every link, so a domain unauthorized wrapped by an outer coded
// error with a non-auth code is still detected; cqrs-htmx missed that case
// because it inspected only the outermost coded error. A nil error is never
// an auth error.
func IsAuthError(err error) bool {
	_, ok := authStatusOf(err)

	return ok
}

// ErrorStatus maps an error to the HTTP status a response to it should carry.
// The auth codes anywhere in the unwrap chain map to 401 for CodeUnauthorized
// and 403 for CodeForbidden; every other error maps through
// errorfamily.HTTPStatus, which honours an explicit HTTPStatuser override and
// otherwise uses the family default (Rejection 400, Conflict 409, Transient
// 503, Corruption 500, Infrastructure 503, Orchestration 500, unclassified
// Transient 503). A nil error maps to 500.
func ErrorStatus(err error) int {
	if err == nil {
		return http.StatusInternalServerError
	}

	if status, ok := authStatusOf(err); ok {
		return status
	}

	return errorfamily.HTTPStatus(err)
}

// SafeDetail returns the error text that is safe to put on the wire. For a
// status below 500 (ErrorStatus) it returns err.Error(), because client-fault
// text describes the caller's own input and leaks nothing. For a status of
// 500 or above it returns the family's public default message via
// errorfamily.Classify, so a server fault never echoes internals. A nil error
// yields the Orchestration default message. An error without family
// classification counts as a server fault: Classify answers Transient for it
// with a 503, so its text is redacted too.
func SafeDetail(err error) string {
	if err == nil {
		return errorfamily.Orchestration.DefaultMessage()
	}

	if ErrorStatus(err) >= http.StatusInternalServerError {
		return errorfamily.Classify(err).DefaultMessage()
	}

	return err.Error()
}

// Refresh sets the HX-Refresh response header to "true" or "false". The true
// value makes the runtimes reload the current page after the response, so an
// expired session can keep its URL while the reload lands on the login page;
// refresh beats the HX-Redirect branch in that design. The false value
// disables a previously set header.
func Refresh(w http.ResponseWriter, on bool) {
	w.Header().Set(HeaderRefresh, strconv.FormatBool(on))
}

func walkErrorChain(err error, visit func(error)) {
	for link := err; link != nil; {
		visit(link)

		if joined, ok := link.(interface{ Unwrap() []error }); ok {
			for _, child := range joined.Unwrap() {
				walkErrorChain(child, visit)
			}
		}

		link = errors.Unwrap(link)
	}
}

func authStatusOf(err error) (int, bool) {
	status := 0
	found := false

	walkErrorChain(err, func(link error) {
		if found {
			return
		}

		coded, ok := errors.AsType[errorfamily.Coded](link)
		if !ok {
			return
		}

		switch coded.ErrorCode() {
		case CodeUnauthorized:
			status, found = http.StatusUnauthorized, true
		case CodeForbidden:
			status, found = http.StatusForbidden, true
		}
	})

	return status, found
}
