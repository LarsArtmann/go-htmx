package htmx_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-htmx"
)

func ExampleRequest() {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderTarget, "#user-list")
	r.Header.Set(htmx.HeaderTriggerName, "save")

	req := htmx.ParseRequest(r)
	fmt.Println(req.IsHTMX, req.Target, req.TriggerName)
	// Output: true #user-list save
}

func ExampleIsRequest() {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	fmt.Println(htmx.IsRequest(r))

	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	fmt.Println(htmx.IsRequest(r))
	// Output:
	// false
	// true
}

func ExampleRenderPartial() {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	r.Header.Set(htmx.HeaderTarget, "#user-list")
	fmt.Println(htmx.RenderPartial(r))

	// A history restore is an HTMX request that still needs the full page.
	r.Header.Set(htmx.HeaderHistoryRestore, htmx.HeaderTrue)
	fmt.Println(htmx.RenderPartial(r))
	// Output:
	// true
	// false
}

func ExampleMiddleware() {
	mux := http.NewServeMux()

	mux.Handle("/", htmx.Middleware(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			if htmx.IsRequest(r) {
				fmt.Println("HTMX request")
			}

			if htmx.RenderPartial(r) {
				fmt.Println("render partial")
			}
		}),
	))

	w := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	r.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	mux.ServeHTTP(w, r)
	// Output:
	// HTMX request
	// render partial
}

func ExampleNewResponse() {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/items", nil)
	req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	htmx.NewResponse(rec, req).
		Trigger("itemCreated").
		PushURL("/items/42").
		Retarget("#item-list").
		Reswap(htmx.SwapOuterHTML).
		NotifySuccess("Item created").
		Apply()

	fmt.Println(rec.Header().Get("Hx-Trigger"))
	fmt.Println(rec.Header().Get("Hx-Push-Url"))
	fmt.Println(rec.Header().Get("Hx-Retarget"))
	fmt.Println(rec.Header().Get("Hx-Reswap"))
	// Output:
	// itemCreated,showMessage
	// /items/42
	// #item-list
	// outerHTML
}

func ExampleSwapStrategy() {
	strategies := []htmx.SwapStrategy{
		htmx.SwapInnerHTML,
		htmx.SwapOuterHTML,
		htmx.SwapBeforeBegin,
		htmx.SwapAfterEnd,
		htmx.SwapNone,
	}
	for _, s := range strategies {
		fmt.Println(string(s))
	}
	// Output:
	// innerHTML
	// outerHTML
	// beforebegin
	// afterend
	// none
}

type appConfig struct{}

func (appConfig) ErrorPage(http.ResponseWriter, *http.Request, error) {}

var app = appConfig{}

type readmePage struct {
	html string
}

func (p readmePage) Render(_ context.Context, writer io.Writer) error {
	_, err := io.WriteString(writer, p.html)

	return err
}

var itemsError = htmx.ErrorHandler(htmx.ErrorConfig{Page: app.ErrorPage})

func items(writer http.ResponseWriter, r *http.Request) {
	htmx.NewResponse(writer, r).
		TriggerWithDetail("itemsLoaded", map[string]int{"count": 42}).
		Apply()

	if err := htmx.Render(writer, r,
		readmePage{"<html><body><ul id=\"items\"></ul></body></html>"},
		readmePage{`<ul id="items"><li>saved</li></ul>`},
	); err != nil {
		itemsError(writer, r, err)

		return
	}
}

func Example_items() {
	fragmentRequest := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"/items",
		nil,
	)
	fragmentRequest.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	fragmentRequest.Header.Set(htmx.HeaderTarget, "#items")

	fragment := httptest.NewRecorder()
	items(fragment, fragmentRequest)
	fmt.Println(fragment.Header().Get("Hx-Trigger"), fragment.Body.String())

	page := httptest.NewRecorder()
	items(page, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items", nil))
	fmt.Println(page.Body.String())
	// Output:
	// {"itemsLoaded":{"count":42}} <ul id="items"><li>saved</li></ul>
	// <html><body><ul id="items"></ul></body></html>
}

func ExampleErrorHandler() {
	handler := htmx.ErrorHandler(htmx.ErrorConfig{LoginURL: "/signin"})
	expired := errorfamily.NewRejection(htmx.CodeUnauthorized, "session expired")
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items", nil)
	request.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)

	rec := httptest.NewRecorder()
	handler(rec, request, expired)
	fmt.Println(rec.Code, rec.Header().Get("Hx-Redirect"), rec.Body.Len())
	// Output:
	// 401 /signin 0
}

func ExampleScriptTagVersioned() {
	fmt.Println(htmx.ScriptTagVersioned("/htmx.js"))
	fmt.Println(htmx.ScriptTagVersioned("/assets/js?v=old#frag"))
	// Output:
	// <script src="/htmx.js?v=2.0.11"></script>
	// <script src="/assets/js?v=2.0.11#frag"></script>
}

func ExampleScriptHandler_conditionalGet() {
	handler := htmx.ScriptHandler()

	first := httptest.NewRecorder()
	handler.ServeHTTP(
		first,
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/htmx.js", nil),
	)

	conditional := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"/htmx.js",
		nil,
	)
	second := httptest.NewRecorder()

	conditional.Header.Set("If-None-Match", first.Header().Get("ETag"))
	handler.ServeHTTP(second, conditional)

	fmt.Println(first.Code, first.Body.Len() > 0, second.Code, second.Body.Len())
	// Output:
	// 200 true 304 0
}

func ExampleScriptHandler4() {
	mux := http.NewServeMux()
	mux.Handle("GET /htmx4.js", htmx.ScriptHandler4())
	fmt.Println(htmx.ScriptTagVersioned4("/htmx4.js"))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(
		rec,
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/htmx4.js", nil),
	)
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"))
	// Output:
	// <script src="/htmx4.js?v=4.0.1"></script>
	// 200 text/javascript; charset=utf-8
}

func ExampleCDNScriptTag() {
	fmt.Println(htmx.CDNScriptTag(""))
	fmt.Println(htmx.CDNScriptTag(htmx.HTMX4Version))
	// Output:
	// <script src="https://unpkg.com/htmx.org@2.0.11"></script>
	// <script src="https://unpkg.com/htmx.org@4.0.1"></script>
}

func ExampleExtensionHandler() {
	mux := http.NewServeMux()
	mux.Handle("GET /ext/sse.js", htmx.ExtensionHandler(htmx.ExtSSE))
	fmt.Println(htmx.ExtensionCDNScriptTag(htmx.ExtSSE))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(
		rec,
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ext/sse.js", nil),
	)
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len() > 0)
	// Output:
	// <script src="https://unpkg.com/htmx-ext-sse@2.2.4/dist/sse.min.js"></script>
	// 200 text/javascript; charset=utf-8 true
}
