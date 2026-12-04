package htmx_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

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
