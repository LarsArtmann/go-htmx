// Package htmxtest is the test kit for HTTP handlers built on
// github.com/larsartmann/go-htmx: request factories, render helpers and
// header assertions, so a test states the behaviour and not the header
// spelling.
//
// A handler test reads as the conversation with the browser:
//
//	r := htmxtest.Request(htmxtest.WithTarget("#items"))
//	rec := htmxtest.Serve(t, http.HandlerFunc(items), r)
//
//	htmxtest.AssertBody(t, rec, "<ul id=\"items\"></ul>")
//	htmxtest.AssertTrigger(t, rec, "itemsLoaded")
//
// Request returns an HTMX request, which htmx sees as a fragment load;
// PageRequest returns a browser request, which gets the full page. The
// options add the other HX-* request headers. StringRenderer and
// FailingRenderer stand in for a template engine; Render and MustRender turn
// any htmx.Renderer into a string. Record is the Serve form without a
// test, for examples and helpers that have none.
package htmxtest
