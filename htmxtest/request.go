package htmxtest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"

	"github.com/larsartmann/go-htmx"
)

const formContentType = "application/x-www-form-urlencoded"

// RequestOption customises a request built by Request or PageRequest.
type RequestOption func(*http.Request)

// Request returns an HTMX request: a GET to "/" that carries Hx-Request and
// no other HTMX header. Options are applied in order; a later option
// overrides an earlier one on the same header.
//
// The request has the shape a handler sees behind a server: a non-nil body,
// a host, a request URI and a remote address.
//
// With Hx-Request set, htmx.LoadScopeFor reports htmx.ScopeFragment unless
// an option marks the request as boosted or a history restore, so Request is
// the factory for a fragment response and PageRequest the one for a full
// page.
func Request(opts ...RequestOption) *http.Request {
	r := baseRequest()
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	return applyOptions(r, opts)
}

// PageRequest returns a request a plain browser would send: a GET to "/"
// without any HTMX header. It takes the same options as Request.
func PageRequest(opts ...RequestOption) *http.Request {
	return applyOptions(baseRequest(), opts)
}

// WithMethod sets the HTTP method.
func WithMethod(method string) RequestOption {
	return func(r *http.Request) {
		r.Method = method
	}
}

// WithPath targets the request at target instead of "/": an absolute path
// with its query string, such as "/items/42?page=2". An absolute URL also
// works and names the host. The handler reads it from r.URL, r.Host and
// r.RequestURI as it would behind a server.
//
// WithPath panics when target is not a request target, a relative path for
// example. That is a mistake in the test, not a condition to test.
func WithPath(target string) RequestOption {
	return func(r *http.Request) {
		parsed, err := url.ParseRequestURI(target)
		if err != nil {
			panic("htmxtest.WithPath: " + strconv.Quote(target) +
				` is not a request target; give an absolute path such as "/items?page=2": ` +
				err.Error())
		}

		setURL(r, parsed)
	}
}

// WithQuery sets query parameters, encoded: a value needs no escaping. Each
// name replaces the values the target already carries for it, the other
// parameters stay.
//
//	htmxtest.Request(htmxtest.WithPath("/items"), htmxtest.WithQuery(url.Values{"page": {"2"}}))
func WithQuery(values url.Values) RequestOption {
	return func(r *http.Request) {
		if len(values) == 0 {
			return
		}

		query := r.URL.Query()
		for name, want := range values {
			query[name] = want
		}

		target := *r.URL
		target.RawQuery = query.Encode()
		setURL(r, &target)
	}
}

// WithForm submits values the way htmx posts a form or hx-vals: the body is
// application/x-www-form-urlencoded and the handler reads it with r.ParseForm
// or r.FormValue. For a GET request the values belong in the query string:
// use WithQuery.
func WithForm(values url.Values) RequestOption {
	return func(r *http.Request) {
		WithBody(strings.NewReader(values.Encode()), formContentType)(r)
	}
}

// WithBody gives the request a body and its Content-Type; an empty
// contentType leaves the header out. The length is taken from a
// bytes.Buffer, bytes.Reader or strings.Reader, as a server takes it from
// the Content-Length header. Any other reader is a body of unknown length.
// A nil body is the empty body.
func WithBody(body io.Reader, contentType string) RequestOption {
	return func(r *http.Request) {
		switch {
		case body == nil, body == http.NoBody:
			r.Body, r.ContentLength = http.NoBody, 0
		default:
			r.Body, r.ContentLength = bodyReadCloser(body), bodyLength(body)
		}

		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
	}
}

// WithContext replaces the request context, the way to hand a handler a
// value it reads from the context, such as the signed-in user. A nil ctx
// means context.Background.
func WithContext(ctx context.Context) RequestOption {
	return func(r *http.Request) {
		if ctx == nil {
			ctx = context.Background()
		}

		*r = *r.WithContext(ctx)
	}
}

// WithHeader sets one request header.
func WithHeader(key, value string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(key, value)
	}
}

// WithTarget sets the id of the element the response swaps into.
func WithTarget(target string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderTarget, target)
	}
}

// WithTrigger sets the id of the element that triggered the request.
func WithTrigger(trigger string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderTrigger, trigger)
	}
}

// WithTriggerName sets the name the trigger element announced.
func WithTriggerName(name string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderTriggerName, name)
	}
}

// WithBoosted marks the request as an hx-boost navigation, which needs a
// full page like a browser request does.
func WithBoosted() RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderBoosted, htmx.HeaderTrue)
	}
}

// WithHistoryRestore marks the request as a history restoration, which needs
// a full page.
func WithHistoryRestore() RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderHistoryRestore, htmx.HeaderTrue)
	}
}

// WithCurrentURL sets the URL of the page the request was sent from.
func WithCurrentURL(url string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderCurrentURL, url)
	}
}

// WithPrompt sets the answer the user gave to an hx-prompt.
func WithPrompt(answer string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(htmx.HeaderPrompt, answer)
	}
}

// applyOptions folds opts into r, in order.
func applyOptions(r *http.Request, opts []RequestOption) *http.Request {
	for _, opt := range opts {
		opt(r)
	}

	return r
}

// baseRequest builds an incoming server request, the shape a handler sees
// behind a real server. An outgoing request from http.NewRequestWithContext
// differs where a handler notices: its body is nil, so the first io.ReadAll
// panics, and it has no host and no request URI.
func baseRequest() *http.Request {
	return httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
}

// setURL points the request at target the way a server hands a request to a
// handler: an absolute URL names the host, and the request URI follows the
// URL.
func setURL(r *http.Request, target *url.URL) {
	r.URL = target
	if target.Host != "" {
		r.Host = target.Host
	}

	r.RequestURI = target.RequestURI()
}

// bodyReadCloser returns body as a request body: a reader that closes keeps
// its Close, any other reader gets a no-op one.
func bodyReadCloser(body io.Reader) io.ReadCloser {
	if readCloser, ok := body.(io.ReadCloser); ok {
		return readCloser
	}

	return io.NopCloser(body)
}

// bodyLength reports the length a server records for body: the known length
// of the standard readers, and -1, unknown, for any other reader.
func bodyLength(body io.Reader) int64 {
	switch typed := body.(type) {
	case *bytes.Buffer:
		return int64(typed.Len())
	case *bytes.Reader:
		return int64(typed.Len())
	case *strings.Reader:
		return int64(typed.Len())
	default:
		return -1
	}
}
