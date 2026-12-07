package htmxtest_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

func TestRequestFactories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		build   func() *http.Request
		isHTMX  bool
		want    htmx.LoadScope
		headers string
	}{
		{
			name:    "Request is an HTMX fragment load",
			build:   func() *http.Request { return htmxtest.Request() },
			isHTMX:  true,
			want:    htmx.ScopeFragment,
			headers: "Hx-Request: true",
		},
		{
			name:    "PageRequest is a browser page load",
			build:   func() *http.Request { return htmxtest.PageRequest() },
			isHTMX:  false,
			want:    htmx.ScopePage,
			headers: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := tt.build()
			htmxtest.AssertScope(t, r, tt.want)

			if htmx.IsRequest(r) != tt.isHTMX || r.Method != http.MethodGet || r.URL.Path != "/" {
				t.Fatalf(
					"method %q, path %q, is an HTMX request %t",
					r.Method,
					r.URL.Path,
					htmx.IsRequest(r),
				)
			}

			if got := describeHeaders(r.Header); got != tt.headers {
				t.Fatalf("headers:\ngot  %s\nwant %s", got, tt.headers)
			}
		})
	}
}

func TestRequestsHaveTheShapeOfAServerRequest(t *testing.T) {
	t.Parallel()

	factories := []struct {
		name  string
		build func() *http.Request
	}{
		{"Request", func() *http.Request { return htmxtest.Request() }},
		{"PageRequest", func() *http.Request { return htmxtest.PageRequest() }},
	}

	for _, factory := range factories {
		t.Run(factory.name, func(t *testing.T) {
			t.Parallel()

			r := factory.build()

			// A nil Body, as an outgoing request has it, would panic here.
			body, err := io.ReadAll(r.Body)
			if err != nil || len(body) != 0 {
				t.Fatalf("body %q, err %v", body, err)
			}

			if r.Body != http.NoBody || r.ContentLength != 0 {
				t.Fatalf("body %T, content length %d", r.Body, r.ContentLength)
			}

			if r.Host != "example.com" || r.RequestURI != "/" || r.RemoteAddr == "" ||
				r.Proto != "HTTP/1.1" {
				t.Fatalf("host %q, request URI %q, remote address %q, protocol %q",
					r.Host, r.RequestURI, r.RemoteAddr, r.Proto)
			}

			if r.Context() == nil {
				t.Fatal("the request has no context")
			}
		})
	}
}

func TestRequestOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  []htmxtest.RequestOption
		check func(*testing.T, *http.Request)
	}{
		{
			name: "WithMethod sets the method",
			opts: []htmxtest.RequestOption{htmxtest.WithMethod(http.MethodPatch)},
			check: func(t *testing.T, r *http.Request) {
				if r.Method != http.MethodPatch {
					t.Fatalf("method %q", r.Method)
				}
			},
		},
		{
			name: "WithHeader sets one header",
			opts: []htmxtest.RequestOption{htmxtest.WithHeader("X-Trace-Id", "abc")},
			check: func(t *testing.T, r *http.Request) {
				if got := r.Header.Get("X-Trace-Id"); got != "abc" {
					t.Fatalf("X-Trace-Id %q", got)
				}
			},
		},
		{
			name: "the HTMX header options set what the library parses",
			opts: []htmxtest.RequestOption{
				htmxtest.WithTarget("#user-list"),
				htmxtest.WithTrigger("save-btn"),
				htmxtest.WithTriggerName("save"),
				htmxtest.WithCurrentURL("/users?page=2"),
				htmxtest.WithPrompt("Lars"),
			},
			check: func(t *testing.T, r *http.Request) {
				parsed := htmx.ParseRequest(r)
				if parsed.Target != "#user-list" || parsed.TriggerID != "save-btn" ||
					parsed.TriggerName != "save" || parsed.CurrentURL != "/users?page=2" ||
					parsed.Prompt != "Lars" {
					t.Errorf("parsed request: %#v", parsed)
				}
			},
		},
		{
			name: "WithBoosted marks a page load",
			opts: []htmxtest.RequestOption{htmxtest.WithBoosted()},
			check: func(t *testing.T, r *http.Request) {
				htmxtest.AssertScope(t, r, htmx.ScopePage)

				if !htmx.IsBoosted(r) {
					t.Fatal("the request is not boosted")
				}
			},
		},
		{
			name: "WithHistoryRestore marks a page load",
			opts: []htmxtest.RequestOption{htmxtest.WithHistoryRestore()},
			check: func(t *testing.T, r *http.Request) {
				htmxtest.AssertScope(t, r, htmx.ScopePage)

				if !htmx.IsHistoryRestore(r) {
					t.Fatal("the request is not a history restore")
				}
			},
		},
		{
			name: "WithPath sets the target",
			opts: []htmxtest.RequestOption{htmxtest.WithPath("/items/42?page=2")},
			check: func(t *testing.T, r *http.Request) {
				if r.URL.Path != "/items/42" || r.URL.RawQuery != "page=2" ||
					r.RequestURI != "/items/42?page=2" || r.Host != "example.com" {
					t.Fatalf("path %q, query %q, request URI %q, host %q",
						r.URL.Path, r.URL.RawQuery, r.RequestURI, r.Host)
				}

				if got := r.FormValue("page"); got != "2" {
					t.Fatalf("page %q", got)
				}
			},
		},
		{
			name: "WithPath takes an absolute URL and names the host",
			opts: []htmxtest.RequestOption{htmxtest.WithPath("https://items.example.com/list")},
			check: func(t *testing.T, r *http.Request) {
				if r.URL.Path != "/list" || r.Host != "items.example.com" ||
					r.RequestURI != "/list" {
					t.Fatalf("path %q, host %q, request URI %q", r.URL.Path, r.Host, r.RequestURI)
				}
			},
		},
		{
			name: "WithQuery sets parameters",
			opts: []htmxtest.RequestOption{
				htmxtest.WithPath("/items"),
				htmxtest.WithQuery(url.Values{"page": {"2"}}),
			},
			check: func(t *testing.T, r *http.Request) {
				if got := r.URL.Query().Encode(); got != "page=2" {
					t.Fatalf("query %q", got)
				}

				if r.RequestURI != "/items?page=2" {
					t.Fatalf("request URI %q", r.RequestURI)
				}
			},
		},
		{
			name: "WithQuery replaces one name and keeps the others",
			opts: []htmxtest.RequestOption{
				htmxtest.WithPath("/items?page=1&sort=name"),
				htmxtest.WithQuery(url.Values{"page": {"3"}}),
			},
			check: func(t *testing.T, r *http.Request) {
				if got := r.URL.Query().Encode(); got != "page=3&sort=name" {
					t.Fatalf("query %q", got)
				}
			},
		},
		{
			name: "WithQuery encodes the values",
			opts: []htmxtest.RequestOption{htmxtest.WithQuery(url.Values{"q": {"a b&c"}})},
			check: func(t *testing.T, r *http.Request) {
				if got := r.FormValue("q"); got != "a b&c" {
					t.Fatalf("q %q", got)
				}

				if r.RequestURI != "/?q=a+b%26c" {
					t.Fatalf("request URI %q", r.RequestURI)
				}
			},
		},
		{
			name: "WithForm submits a form body",
			opts: []htmxtest.RequestOption{
				htmxtest.WithMethod(http.MethodPost),
				htmxtest.WithForm(url.Values{"name": {"Lars"}}),
			},
			check: func(t *testing.T, r *http.Request) {
				if err := r.ParseForm(); err != nil || r.FormValue("name") != "Lars" ||
					r.PostForm.Get("name") != "Lars" {
					t.Fatalf("form %v, post form %v, err %v", r.Form, r.PostForm, err)
				}

				if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
					t.Fatalf("Content-Type %q", got)
				}
			},
		},
		{
			name: "WithBody leaves the content type out when it is empty",
			opts: []htmxtest.RequestOption{htmxtest.WithBody(strings.NewReader("x"), "")},
			check: func(t *testing.T, r *http.Request) {
				if got := r.Header.Get("Content-Type"); got != "" {
					t.Fatalf("Content-Type %q", got)
				}
			},
		},
		{
			name: "WithContext replaces the context",
			opts: []htmxtest.RequestOption{
				htmxtest.WithContext(context.WithValue(context.Background(), contextKey{}, "Lars")),
			},
			check: func(t *testing.T, r *http.Request) {
				if got := r.Context().Value(contextKey{}); got != "Lars" {
					t.Fatalf("context value %v", got)
				}
			},
		},
		{
			name: "WithContext takes nil as the background context",
			opts: []htmxtest.RequestOption{htmxtest.WithContext(nil)},
			check: func(t *testing.T, r *http.Request) {
				if r.Context() != context.Background() {
					t.Fatalf("context %v", r.Context())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Both factories take the same options.
			tt.check(t, htmxtest.Request(tt.opts...))
			tt.check(t, htmxtest.PageRequest(tt.opts...))
		})
	}
}

func TestWithBody(t *testing.T) {
	t.Parallel()

	factories := []struct {
		name  string
		build func(...htmxtest.RequestOption) *http.Request
	}{
		{"Request", htmxtest.Request},
		{"PageRequest", htmxtest.PageRequest},
	}

	bodies := []struct {
		name   string
		body   func() io.Reader
		want   string
		length int64
	}{
		{
			"a bytes.Buffer has its length",
			func() io.Reader { return bytes.NewBufferString("abc") },
			"abc",
			3,
		},
		{
			"a bytes.Reader has its length",
			func() io.Reader { return bytes.NewReader([]byte("ab")) },
			"ab",
			2,
		},
		{
			"a strings.Reader has its length",
			func() io.Reader { return strings.NewReader("a") },
			"a",
			1,
		},
		{
			"any other reader has an unknown length",
			func() io.Reader { return io.MultiReader(strings.NewReader("a")) },
			"a",
			-1,
		},
		{"http.NoBody is the empty body", func() io.Reader { return http.NoBody }, "", 0},
		{"nil is the empty body", func() io.Reader { return nil }, "", 0},
	}

	for _, factory := range factories {
		for _, tt := range bodies {
			t.Run(factory.name+" with "+tt.name, func(t *testing.T) {
				t.Parallel()

				r := factory.build(htmxtest.WithBody(tt.body(), "text/plain"))

				body, err := io.ReadAll(r.Body)
				if string(body) != tt.want || r.ContentLength != tt.length || err != nil {
					t.Fatalf("body %q, content length %d, err %v; want %q and %d",
						body, r.ContentLength, err, tt.want, tt.length)
				}

				if got := r.Header.Get("Content-Type"); got != "text/plain" {
					t.Fatalf("Content-Type %q", got)
				}

				if tt.length == 0 && r.Body != http.NoBody {
					t.Fatalf("an empty body is %T, not http.NoBody", r.Body)
				}
			})
		}
	}
}

func TestOptionsApplyInOrder(t *testing.T) {
	t.Parallel()

	r := htmxtest.Request(
		htmxtest.WithTarget("#a"),
		htmxtest.WithTarget("#b"),
		htmxtest.WithPath("/a"),
		htmxtest.WithPath("/b"),
		htmxtest.WithQuery(url.Values{"page": {"2"}}),
	)
	htmxtest.AssertScope(t, r, htmx.ScopeFragment)

	if htmx.Target(r) != "#b" || r.URL.Path != "/b" || r.URL.RawQuery != "page=2" {
		t.Fatalf("target %q, path %q, query %q", htmx.Target(r), r.URL.Path, r.URL.RawQuery)
	}

	// A later path replaces the whole target, the query string included.
	r = htmxtest.Request(htmxtest.WithQuery(url.Values{"page": {"2"}}), htmxtest.WithPath("/b"))
	if r.URL.Path != "/b" || r.URL.RawQuery != "" {
		t.Fatalf("path %q, query %q", r.URL.Path, r.URL.RawQuery)
	}
}

func TestWithPathPanicsOnWhatIsNoRequestTarget(t *testing.T) {
	t.Parallel()

	const advice = ` is not a request target; give an absolute path such as "/items?page=2": `

	tests := []struct {
		name   string
		target string
		prefix string
	}{
		{"a relative path", "items", `htmxtest.WithPath: "items"` + advice},
		{"the empty target", "", `htmxtest.WithPath: ""` + advice},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			defer func() {
				recovered := recover()
				if recovered == nil {
					t.Fatalf("WithPath(%q) did not panic", tt.target)
				}

				if got := fmt.Sprint(
					recovered,
				); !strings.HasPrefix(got, tt.prefix) ||
					got == tt.prefix {
					t.Fatalf(
						"panic message %q does not start with the advice and name the cause",
						got,
					)
				}
			}()

			htmxtest.Request(htmxtest.WithPath(tt.target))
		})
	}
}

func TestRequestsRouteThroughServeMux(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "get %s into %s", r.PathValue("id"), htmx.Target(r))
	})
	mux.HandleFunc("POST /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "post %s named %s", r.PathValue("id"), r.FormValue("name"))
	})

	list := htmxtest.Serve(t, mux, htmxtest.Request(
		htmxtest.WithPath("/items/42"),
		htmxtest.WithTarget("#items"),
	))
	htmxtest.AssertStatus(t, list, http.StatusOK)
	htmxtest.AssertBody(t, list, "get 42 into #items")

	save := htmxtest.Serve(t, mux, htmxtest.Request(
		htmxtest.WithMethod(http.MethodPost),
		htmxtest.WithPath("/items/42"),
		htmxtest.WithForm(url.Values{"name": {"save"}}),
	))
	htmxtest.AssertStatus(t, save, http.StatusOK)
	htmxtest.AssertBody(t, save, "post 42 named save")

	missing := htmxtest.Serve(t, mux, htmxtest.PageRequest(htmxtest.WithPath("/nowhere")))
	htmxtest.AssertStatus(t, missing, http.StatusNotFound)
}

type contextKey struct{}

// describeHeaders lists the headers that carry a value, sorted by name.
func describeHeaders(header http.Header) string {
	names := make([]string, 0, len(header))
	for name, values := range header {
		if len(values) > 0 && values[0] != "" {
			names = append(names, name+": "+strings.Join(values, ", "))
		}
	}

	slices.Sort(names)

	return strings.Join(names, "; ")
}
