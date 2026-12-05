package htmx

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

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

	// renderFailedMessage is the public sentence for a failed render. The
	// family default would say "Data appears to be corrupted. This requires
	// manual intervention.", which describes the fault for an operator and
	// leaves a reader with nothing to do; a failed view is fixed by a reload.
	renderFailedMessage = "The page could not be displayed. Reload the page."

	htmxHeaderPrefix = "Hx-"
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
	// with the detail text and ErrorStatus(err).
	Page func(http.ResponseWriter, *http.Request, error)
	// Detail returns the text the flash shows for an error, and the text of
	// the browser response when Page is nil. The nil function means
	// SafeDetail: the error's own message for a client fault, a public
	// sentence for a server fault. Set it to choose the wording per error
	// code, or per language.
	Detail func(error) string
}

// ErrorHandler returns the error handler described by cfg. Defaults are
// applied when ErrorHandler is called: the empty LoginURL becomes "/login",
// the empty FlashTarget becomes "#flash", the empty FlashSwap becomes
// "innerHTML", a nil IsAuthError becomes the package function IsAuthError
// and a nil Detail becomes the package function SafeDetail.
//
// The returned handler resolves an error in the following order, first match
// wins:
//
//  1. HTMX request (IsRequest) and auth error: the response carries
//     HX-Redirect: cfg.LoginURL and the error's own status (ErrorStatus, so
//     401 or 403 for the auth codes) and no body.
//  2. Any other HTMX request: status 200 with HX-Retarget:
//     cfg.FlashTarget, HX-Reswap: cfg.FlashSwap and the detail text as
//     text/plain; charset=utf-8. An error status would make the runtimes
//     skip the swap, so the flash rides the success path.
//  3. Browser request: cfg.Page when set, so the app keeps its styled page
//     and the real status; otherwise http.Error with the detail text and
//     ErrorStatus(err).
//
// Before it answers, the handler removes every HX-* response header. A
// handler announces its triggers and its URL change before [Render] writes
// the body; when the render fails they would describe an event that did not
// happen, so the error answer carries only what the contract sets.
//
// The detail text is cfg.Detail, or SafeDetail: for a failed render (an
// error coded CodeRenderFailed, what [Render] returns) it is the sentence
// "The page could not be displayed. Reload the page."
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

	detail := cfg.Detail
	if detail == nil {
		detail = SafeDetail
	}

	return func(responseWriter http.ResponseWriter, r *http.Request, err error) {
		if err == nil {
			err = errNilReported
		}

		dropHtmxHeaders(responseWriter.Header())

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
				detail(err),
			) //nolint:erraudit // the status is sent, a failed body write has no reporter

			return
		}

		if cfg.Page != nil {
			cfg.Page(responseWriter, r, err)

			return
		}

		http.Error(responseWriter, detail(err), ErrorStatus(err))
	}
}

// dropHtmxHeaders removes every HX-* header, so an error answer carries only
// what the error contract sets.
func dropHtmxHeaders(header http.Header) {
	for name := range header {
		if strings.HasPrefix(name, htmxHeaderPrefix) {
			header.Del(name)
		}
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

// SafeDetail returns the text that is safe to show a reader for err.
//
// In order:
//
//  1. A nil error yields the family's Orchestration default message.
//  2. A status below 500 (ErrorStatus) yields the error's own message. For a
//     go-error-family error that is the message without its "[family:code]"
//     prefix: the prefix is for logs, the message describes the caller's own
//     input and leaks nothing.
//  3. A failed render, an error coded CodeRenderFailed, yields the sentence
//     "The page could not be displayed. Reload the page."
//  4. Any other status of 500 or above yields the family's public default
//     message via errorfamily.Classify, so a server fault never echoes
//     internals. An error without family classification counts as a server
//     fault: Classify answers Transient for it, with a 503.
func SafeDetail(err error) string {
	if err == nil {
		return errorfamily.Orchestration.DefaultMessage()
	}

	if ErrorStatus(err) < http.StatusInternalServerError {
		return clientMessage(err)
	}

	if hasCode(err, CodeRenderFailed) {
		return renderFailedMessage
	}

	return errorfamily.Classify(err).DefaultMessage()
}

// clientMessage returns the message of a client fault without the
// "[family:code]" prefix go-error-family puts in front of it. An error that is
// not a go-error-family error, in its whole chain, keeps its full text.
func clientMessage(err error) string {
	if familyErr, ok := errors.AsType[*errorfamily.Error](err); ok {
		return familyErr.Message()
	}

	return err.Error()
}

// hasCode reports whether the outermost coded error in the chain of err
// carries code. The causes behind it are not consulted: the code an error was
// raised with is the one its handling was written for.
func hasCode(err error, code string) bool {
	coded, ok := errors.AsType[errorfamily.Coded](err)

	return ok && coded.ErrorCode() == code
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
