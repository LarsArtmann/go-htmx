package htmxtest

import (
	"context"
	"net/http"

	"github.com/larsartmann/go-htmx"
)

// RequestOption customises a request built by Request or PageRequest.
type RequestOption func(*http.Request)

// Request returns an HTMX request: a GET to "/" that carries Hx-Request and
// no other HTMX header. Options are applied in order; a later option
// overrides an earlier one on the same header.
//
// With Hx-Request set, htmx.LoadScopeFor reports htmx.ScopeFragment unless
// an option marks the request as boosted or a history restore, so Request is
// the factory for a fragment response and PageRequest the one for a full
// page.
func Request(opts ...RequestOption) *http.Request {
	r := baseRequest()
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// PageRequest returns a request a plain browser would send: a GET to "/"
// without any HTMX header.
func PageRequest(opts ...RequestOption) *http.Request {
	r := baseRequest()

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// WithMethod sets the HTTP method.
func WithMethod(method string) RequestOption {
	return func(r *http.Request) {
		r.Method = method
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

func baseRequest() *http.Request {
	// A request with a fixed URL cannot fail to parse.
	r, _ := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"/",
		nil,
	) //nolint:erraudit // a fixed valid URL cannot fail to parse

	return r
}
