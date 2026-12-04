package htmx

import (
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

const triggerEnvelopeOverhead = len(`{"":"",}`) - 1

// Response builds HTMX-aware HTTP responses with fluent method chaining.
//
// Usage:
//
//	resp := htmx.NewResponse(w, r)
//	resp.Trigger("userCreated").PushURL("/users").Apply()
//	w.Write(htmlBytes)
type Response struct {
	w           http.ResponseWriter
	r           *http.Request
	redirectURL string
	statusCode  int
}

// NewResponse creates an HTMX-aware response builder.
func NewResponse(w http.ResponseWriter, r *http.Request) *Response {
	return &Response{w: w, r: r, redirectURL: "", statusCode: 0}
}

// IsHTMX returns true if the current request is from HTMX.
func (resp *Response) IsHTMX() bool {
	return IsRequest(resp.r)
}

// PushURL pushes a new URL into the browser history.
func (resp *Response) PushURL(url string) *Response {
	resp.w.Header().Set(HeaderPushURL, url)

	return resp
}

// ReplaceURL replaces the current URL in the browser address bar.
func (resp *Response) ReplaceURL(url string) *Response {
	resp.w.Header().Set(HeaderReplaceURL, url)

	return resp
}

// Redirect performs a client-side redirect (HTMX-aware).
// For HTMX requests, sets HX-Redirect header, but only when
// [SafeRedirectPath] accepts the target.
// For regular requests, defers the HTTP redirect until Apply() is called,
// allowing chaining with other response methods; Apply() then runs the same
// guard and answers 400 instead of redirecting when the target is unsafe.
func (resp *Response) Redirect(url string) *Response {
	if resp.IsHTMX() {
		if target, safe := SafeRedirectPath(url); safe {
			resp.w.Header().Set(HeaderRedirect, target)
		}

		return resp
	}

	resp.redirectURL = url

	return resp
}

// Refresh triggers a full page refresh on the client.
func (resp *Response) Refresh() *Response {
	resp.w.Header().Set(HeaderRefresh, HeaderTrue)

	return resp
}

// Location performs a client-side redirect without full page reload.
func (resp *Response) Location(url string) *Response {
	resp.w.Header().Set(HeaderLocation, url)

	return resp
}

// Reswap changes how the response content is swapped.
func (resp *Response) Reswap(strategy SwapStrategy) *Response {
	resp.w.Header().Set(HeaderReswap, string(strategy))

	return resp
}

// Retarget changes the target element for the response.
func (resp *Response) Retarget(selector string) *Response {
	resp.w.Header().Set(HeaderRetarget, selector)

	return resp
}

// Reselect changes the selector for the response content.
func (resp *Response) Reselect(selector string) *Response {
	resp.w.Header().Set(HeaderReselect, selector)

	return resp
}

// Trigger fires a client-side event as soon as the response is received.
// Accepts either a simple event name or a JSON object with details.
func (resp *Response) Trigger(event string) *Response {
	setTriggerHeader(resp.w, HeaderTrigger, event)

	return resp
}

// TriggerAfterSwap fires a client-side event after the swap step.
func (resp *Response) TriggerAfterSwap(event string) *Response {
	setTriggerHeader(resp.w, HeaderTriggerAfterSwap, event)

	return resp
}

// TriggerAfterSettle fires a client-side event after the settle step.
func (resp *Response) TriggerAfterSettle(event string) *Response {
	setTriggerHeader(resp.w, HeaderTriggerAfterSettle, event)

	return resp
}

// TriggerWithDetail fires a client-side event with JSON detail data.
//
// Calling both Trigger and TriggerWithDetail on the same header
// is unsupported: TriggerWithDetail uses JSON serialization, which
// overwrites the simple event name set by Trigger. Use one or the other.
func (resp *Response) TriggerWithDetail(name string, detail any) *Response {
	setTriggerWithDetail(resp.w, HeaderTrigger, name, detail)

	return resp
}

// Status sets the HTTP status code. The code is deferred to Apply() so
// subsequent header-setting methods (like Redirect, PushURL) still work.
func (resp *Response) Status(code int) *Response {
	resp.statusCode = code

	return resp
}

// Header sets a custom response header.
func (resp *Response) Header(key, value string) *Response {
	resp.w.Header().Set(key, value)

	return resp
}

// ContentType sets the Content-Type header.
func (resp *Response) ContentType(ct string) *Response {
	resp.w.Header().Set("Content-Type", ct)

	return resp
}

// Body writes the given bytes as the response body.
// Calls Apply first; if Apply wrote a redirect/terminal response, Body is a no-op.
func (resp *Response) Body(data []byte) *Response {
	if resp.Apply() {
		return resp
	}

	writeAll(resp.w, data)

	return resp
}

// WriteString writes the given string as the response body.
// Calls Apply first; if Apply wrote a redirect/terminal response, WriteString is a no-op.
// Uses io.StringWriter when available to avoid []byte(string) allocation.
func (resp *Response) WriteString(s string) *Response {
	if resp.Apply() {
		return resp
	}

	writeAllString(resp.w, s)

	return resp
}

// JSON encodes v as JSON, sets Content-Type, and writes it as the response body.
// Calls Apply first; if Apply wrote a redirect/terminal response, JSON is a no-op.
// Writes HTTP 500 on marshal failure.
func (resp *Response) JSON(v any) *Response {
	resp.ContentType(ContentTypeJSON)

	if resp.Apply() {
		return resp
	}

	encoded, err := json.Marshal(v)
	if err != nil {
		http.Error(resp.w, "json marshal error", http.StatusInternalServerError)

		return resp
	}

	writeAll(resp.w, encoded)

	return resp
}

// Apply finalizes the response. For non-HTMX redirects, writes the redirect
// response immediately. For HTMX requests, sets Content-Type.
// Returns true if the response was written (redirect), false if the caller
// must still write the body.
func (resp *Response) Apply() bool {
	if resp.redirectURL != "" {
		redirectURL, safe := SafeRedirectPath(resp.redirectURL)
		if safe {
			http.Redirect(resp.w, resp.r, redirectURL, http.StatusSeeOther)

			return true
		}
		// Unsafe redirect: refuse with 400; the response counts as written.
		resp.w.WriteHeader(http.StatusBadRequest)

		return true
	}

	if resp.IsHTMX() {
		resp.w.Header().Set("Content-Type", ContentTypeHTML)
	}

	if resp.statusCode != 0 {
		resp.w.WriteHeader(resp.statusCode)
	}

	return false
}

func setTriggerHeader(responseWriter http.ResponseWriter, header, event string) {
	existing := responseWriter.Header().Get(header)
	if existing == "" {
		responseWriter.Header().Set(header, event)

		return
	}

	responseWriter.Header().Set(header, existing+","+event)
}

func setTriggerWithDetail(responseWriter http.ResponseWriter, header, name string, detail any) {
	existing := responseWriter.Header().Get(header)

	// Common case: no existing trigger, so the JSON is built without a map.
	if existing == "" {
		detailJSON, err := json.Marshal(detail)
		if err != nil {
			responseWriter.Header().Set(header, name)

			return
		}

		var builder strings.Builder
		builder.Grow(
			len(name) + len(detailJSON) + triggerEnvelopeOverhead,
		)
		builder.WriteString(`{"`)
		builder.WriteString(name)
		builder.WriteString(`":`)
		builder.Write(detailJSON)
		builder.WriteString(`}`)
		responseWriter.Header().Set(header, builder.String())

		return
	}

	// Merge case: an existing trigger is present; parse, merge, re-encode.
	var existingMap map[string]any
	if json.Unmarshal([]byte(existing), &existingMap) == nil {
		existingMap[name] = detail

		merged, err := json.Marshal(existingMap)
		if err == nil {
			responseWriter.Header().Set(header, string(merged))

			return
		}
	}

	responseWriter.Header().Set(header, existing+","+name)
}

// writeAll writes data to w as the terminal response body (after headers and
// status have been committed via WriteHeader). Write failures at this point
// indicate a broken client connection: there is nothing the handler can do
// except log the failure for observability.
//
// This replaces the anti-pattern of silently discarding write errors with
// `_, _ = w.Write(data)`, which makes connection failures invisible.
func writeAll(w io.Writer, data []byte) {
	if _, err := w.Write(data); err != nil {
		slog.Debug("htmx: response write failed", "error", err)
	}
}

// writeAllString writes str to w, using io.StringWriter when available to
// avoid a []byte(str) allocation. Like writeAll, logs failures at debug level.
func writeAllString(responseWriter io.Writer, str string) {
	if sw, ok := responseWriter.(io.StringWriter); ok {
		if _, err := sw.WriteString(str); err != nil {
			slog.Debug("htmx: response write failed", "error", err)
		}

		return
	}

	writeAll(responseWriter, []byte(str))
}
