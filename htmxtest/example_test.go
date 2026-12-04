package htmxtest_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

func Example() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		htmx.NewResponse(w, r).
			Trigger("itemsLoaded").
			WriteString("<ul id=\"items\"><li>saved</li></ul>")
	})

	rec := htmxtest.Serve(noopTB{}, handler, htmxtest.Request(htmxtest.WithTarget("#items")))
	fmt.Println(rec.Header().Get(htmx.HeaderTrigger), rec.Body.String())
	// Output: itemsLoaded <ul id="items"><li>saved</li></ul>
}

func ExampleRender() {
	out := htmxtest.MustRender(noopTB{}, htmx.OOB("flash", htmxtest.StringRenderer("saved")))
	fmt.Println(out)
	fmt.Println(htmxtest.TriggerNames(`{"toast":{"kind":"info"},"saved":{}}`))
	// Output:
	// <div id="flash" hx-swap-oob="true">saved</div>
	// [saved toast]
}

// noopTB is a stand-in for a real testing type: an Example has none, and the
// helpers it calls only need Helper and a failing path that is never taken.
type noopTB struct {
	testing.TB
}

func (noopTB) Helper() {}
