package htmx

import (
	"bytes"
	"context"
	"fmt"
	stdhtml "html"
	"io"
	"net/http"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// CodeRenderFailed is the go-error-family code carried by every error Render
// returns. A failed render is a server fault (family Corruption, HTTP status
// 500), so an error handler can map it by code or classification and must
// never echo its text into a response.
const CodeRenderFailed = "htmx_render_failed"

// Renderer is the structural render contract of the render seam: any type
// whose Render writes HTML to w satisfies it. Every templ component satisfies
// it as-is, which is what keeps this package importable without templ. A nil
// Renderer where the current request needs one is a render failure, see
// [Render].
type Renderer interface {
	Render(ctx context.Context, w io.Writer) error
}

// Render picks the page or the fragment for the request and writes exactly one
// complete response.
//
// Selection: the fragment renders exactly when LoadScopeFor(r) is
// ScopeFragment, that is for a targeted HTMX request. A boosted navigation, a
// history restore and a plain browser request all get the page. RenderPartial
// is deliberately NOT the rule, because it answers true for a boosted
// navigation, which would answer a full-page navigation with a fragment.
//
// Nil arguments: a nil renderer that the request does not need is fine (a nil
// fragment with a page request, a nil page with a fragment request). A nil
// renderer that the request does need is a render failure and takes the
// failure path below.
//
// Buffer first: the chosen renderer writes into a bytes.Buffer. Only on
// success does Render set Content-Type text/html; charset=utf-8 and
// X-Content-Type-Options: nosniff, send the status (200, or the code given to
// [WithStatus]) and write the body. A failed render therefore never leaks a
// half page.
//
// Failure: no page byte and no status from the success path are written. With
// [WithErrorHandler] the hook is called with the request and the wrapped error
// and owns the whole response; without it Render answers honestly with
// http.Error, body exactly "failed to render page", as text/plain with 500.
// Render then returns the cause wrapped as a go-error-family Corruption error
// with the code [CodeRenderFailed], so the caller logs a classified error and
// an error handler maps it to 500 without echoing its text.
//
// Status: a fragment response must keep a 2xx status, because htmx skips the
// swap on an error status; a non-2xx [WithStatus] is therefore only useful on
// the page path, for a styled 404 or 403 page. Render does not police this,
// it sends whatever code the caller chose.
func Render(
	responseWriter http.ResponseWriter,
	r *http.Request,
	page, fragment Renderer,
	opts ...RenderOption,
) error {
	cfg := renderConfig{status: http.StatusOK}
	for _, opt := range opts {
		opt(&cfg)
	}

	scope := LoadScopeFor(r)

	chosen := page
	if scope == ScopeFragment {
		chosen = fragment
	}

	if chosen == nil {
		return renderFailed(responseWriter, r, errNilRenderer, cfg.errorHandler)
	}

	var buf bytes.Buffer
	if err := chosen.Render(r.Context(), &buf); err != nil {
		return renderFailed(responseWriter, r, err, cfg.errorHandler)
	}

	headers := responseWriter.Header()
	headers.Set("Content-Type", ContentTypeHTML)
	headers.Set("X-Content-Type-Options", "nosniff")
	responseWriter.WriteHeader(cfg.status)

	if _, err := responseWriter.Write(buf.Bytes()); err != nil {
		return errorfamily.WrapCorruption(err, CodeRenderFailed, "htmx: body write failed")
	}

	return nil
}

// RenderOption customises a single Render call. Options are applied in order
// and a later option wins.
type RenderOption func(*renderConfig)

// WithStatus overrides the 200 status Render sends on the success path, for a
// styled 404 or 403 page. See [Render] for why a non-2xx status belongs on
// the page path, not on a fragment.
func WithStatus(code int) RenderOption {
	return func(cfg *renderConfig) {
		cfg.status = code
	}
}

// WithErrorHandler installs the hook Render calls when the chosen renderer
// fails, instead of the built-in http.Error fallback. The hook receives the
// Corruption-wrapped render error with code [CodeRenderFailed] and owns the
// whole response: Render writes nothing itself in that case, not even a
// header.
func WithErrorHandler(h func(http.ResponseWriter, *http.Request, error)) RenderOption {
	return func(cfg *renderConfig) {
		cfg.errorHandler = h
	}
}

// OOB wraps a fragment as an HTMX out-of-band swap: the fragment renders
// inside <div id="ID" hx-swap-oob="SWAP">...</div>, and htmx processes that
// element alongside the main swap target. The default swap is "true"
// (the cqrs-htmx semantics, an outerHTML-style replacement keyed by the id);
// pass a [SwapStrategy] to change it. The id is HTML-escaped for the
// double-quoted attribute context, so an id with quotes or angle brackets
// cannot break out of the envelope. A fragment whose rendered output already
// carries an hx-swap-oob attribute is passed through untouched, so an OOB
// fragment is never nested inside a second swap target.
//
//nolint:ireturn // Renderer is the seam's contract type.
func OOB(
	id string,
	fragment Renderer,
	swap ...SwapStrategy,
) Renderer {
	return oobRenderer{id: id, swap: oobSwapAttribute(swap), inner: fragment}
}

// OOBHTML is the string form of [OOB]: it wraps html in the out-of-band
// envelope with the same default swap, the same escaping and the same
// pass-through rule. The html is interpolated verbatim, it is HTML by
// contract. Useful for hand-built fragments and SSE event data; prefer [OOB]
// for a [Renderer] so the bytes are never rendered to a string first.
func OOBHTML(id, html string, swap ...SwapStrategy) string {
	if strings.Contains(html, "hx-swap-oob") {
		return html
	}

	var out strings.Builder

	_ = writeOOBEnvelope(&out, id, oobSwapAttribute(swap), func(responseWriter io.Writer) error {
		_, err := io.WriteString(responseWriter, html)

		return wrapRenderWrite(err)
	}) //nolint:erraudit // a strings.Builder never fails

	return out.String()
}

var errNilRenderer error = errorfamily.NewCorruption("htmx_nil_renderer", "htmx: nil renderer")

type renderConfig struct {
	status       int
	errorHandler func(http.ResponseWriter, *http.Request, error)
}

type oobRenderer struct {
	id    string
	swap  string
	inner Renderer
}

func (o oobRenderer) Render(ctx context.Context, responseWriter io.Writer) error {
	var body bytes.Buffer
	if err := o.inner.Render(ctx, &body); err != nil {
		return wrapRenderWrite(err)
	}

	if strings.Contains(body.String(), "hx-swap-oob") {
		_, err := responseWriter.Write(body.Bytes())

		return wrapRenderWrite(err)
	}

	return writeOOBEnvelope(responseWriter, o.id, o.swap, func(responseWriter io.Writer) error {
		_, err := responseWriter.Write(body.Bytes())

		return wrapRenderWrite(err)
	})
}

func wrapRenderWrite(err error) error {
	if err == nil {
		return nil
	}

	return errorfamily.WrapCorruption(err, CodeRenderFailed, "htmx: write failed")
}

func writeOOBEnvelope(responseWriter io.Writer, id, swap string, body func(io.Writer) error) error {
	if _, err := fmt.Fprintf(
		responseWriter,
		`<div id="%s" hx-swap-oob="%s">`,
		stdhtml.EscapeString(id),
		swap,
	); err != nil {
		return wrapRenderWrite(err)
	}

	if err := body(responseWriter); err != nil {
		return wrapRenderWrite(err)
	}

	_, err := io.WriteString(responseWriter, "</div>")

	return wrapRenderWrite(err)
}

func oobSwapAttribute(swap []SwapStrategy) string {
	if len(swap) > 0 && swap[0] != "" {
		return string(swap[0])
	}

	return "true"
}

func renderFailed(
	responseWriter http.ResponseWriter,
	r *http.Request,
	cause error,
	hook func(http.ResponseWriter, *http.Request, error),
) error {
	err := errorfamily.WrapCorruption(cause, CodeRenderFailed, "htmx: render failed")
	if hook != nil {
		hook(responseWriter, r, err)

		return err
	}

	http.Error(responseWriter, "failed to render page", http.StatusInternalServerError)

	return err
}
