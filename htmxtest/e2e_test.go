package htmxtest_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

const (
	e2ePageBody     = "<html><body><main><ul id=\"items\"><li>full page</li></ul></main></body></html>"
	e2eFragmentBody = "<ul id=\"items\"><li>fragment</li></ul>"
)

var errE2E = errors.New("database exploded")

// itemsHandler is a handler an application would write: one page, one
// fragment, the library's Render and ErrorHandler, nothing from the kit.
func itemsHandler(responseWriter http.ResponseWriter, r *http.Request) {
	resp := htmx.NewResponse(responseWriter, r)

	switch htmx.Target(r) {
	case "#fail":
		_ = htmx.Render(responseWriter, r, e2ePage{}, e2eBroken{},
			htmx.WithErrorHandler(htmx.ErrorHandler(htmx.ErrorConfig{LoginURL: "/sign-in"})))

		return
	case "#login":
		htmx.ErrorHandler(htmx.ErrorConfig{
			LoginURL:    "/sign-in",
			IsAuthError: func(error) bool { return true },
		})(responseWriter, r, errE2E)

		return
	case "#redirect":
		resp.Redirect("/items?sort=name").Apply()

		return
	case "#oob":
		resp.WriteString(htmx.OOBHTML("flash", "saved")).Apply()

		return
	}

	_ = htmx.Render(responseWriter, r, e2ePage{}, e2eFragment{})

	resp.Trigger("itemsLoaded").Apply()
}

type e2ePage struct{}

func (e2ePage) Render(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, e2ePageBody)

	return err
}

type e2eFragment struct{}

func (e2eFragment) Render(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, e2eFragmentBody)

	return err
}

type e2eBroken struct{}

func (e2eBroken) Render(_ context.Context, w io.Writer) error {
	_, _ = io.WriteString(w, "<ul id=\"items\"><li>half")

	return errE2E
}

func TestEndToEnd(t *testing.T) {
	t.Parallel()

	handler := htmx.Middleware(http.HandlerFunc(itemsHandler))

	t.Run("browser gets the page", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.PageRequest())
		htmxtest.AssertStatus(t, rec, http.StatusOK)
		htmxtest.AssertBody(t, rec, e2ePageBody)
		htmxtest.AssertTrigger(t, rec, "itemsLoaded")
		htmxtest.AssertNoScripts(t, rec)
	})

	t.Run("targeted request gets the fragment", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithTarget("#items")))
		htmxtest.AssertStatus(t, rec, http.StatusOK)
		htmxtest.AssertBody(t, rec, e2eFragmentBody)
	})

	t.Run("boosted navigation gets the page", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithBoosted()))
		htmxtest.AssertBody(t, rec, e2ePageBody)
	})

	t.Run("redirect keeps its query string", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithTarget("#redirect")))
		htmxtest.AssertRedirect(t, rec, "/items?sort=name")
	})

	t.Run("out of band envelope", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithTarget("#oob")))
		htmxtest.AssertOOB(t, rec, "flash")
	})
}

func TestEndToEndErrors(t *testing.T) {
	t.Parallel()

	handler := htmx.Middleware(http.HandlerFunc(itemsHandler))

	t.Run("fragment failure sends no half page", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithTarget("#fail")))
		htmxtest.AssertStatus(t, rec, http.StatusOK)
		htmxtest.AssertRetarget(t, rec, "#flash")
		htmxtest.AssertNoScripts(t, rec)

		if body := rec.Body.String(); strings.Contains(body, "half") ||
			strings.Contains(body, "database") {
			t.Fatalf("flash body %q leaks the broken fragment or the internal error", body)
		}

		if body := rec.Body.String(); body == "" {
			t.Fatal("flash body is empty")
		}

		htmxtest.AssertHeader(t, rec, htmx.HeaderReswap, "innerHTML")
	})

	t.Run("auth error on an HTMX request redirects to the login page", func(t *testing.T) {
		t.Parallel()

		rec := htmxtest.Serve(t, handler, htmxtest.Request(htmxtest.WithTarget("#login")))
		htmxtest.AssertRedirect(t, rec, "/sign-in")
		htmxtest.AssertBody(t, rec, "")
	})
}
