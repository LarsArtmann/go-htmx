package htmxtest_test

import (
	"fmt"
	"net/http"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

func Example() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		htmx.NewResponse(w, r).
			Trigger("itemsLoaded").
			WriteString("<ul id=\"items\"><li>saved</li></ul>")
	})

	rec := htmxtest.Record(handler, htmxtest.Request(htmxtest.WithTarget("#items")))
	fmt.Println(rec.Header().Get(htmx.HeaderTrigger), rec.Body.String())
	// Output: itemsLoaded <ul id="items"><li>saved</li></ul>
}

func ExampleRender() {
	out, err := htmxtest.Render(htmx.OOB("flash", htmxtest.StringRenderer("saved")))
	fmt.Println(out, err)
	fmt.Println(htmxtest.TriggerNames(`{"toast":{"kind":"info"},"saved":{}}`))
	// Output:
	// <div id="flash" hx-swap-oob="true">saved</div> <nil>
	// [saved toast]
}
