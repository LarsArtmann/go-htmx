package htmxtest_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

func TestTriggerNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   []string
	}{
		{"empty", "", nil},
		{"blank", "  \t ", nil},
		{"single", "itemCreated", []string{"itemCreated"}},
		{"list", "itemCreated, showMessage", []string{"itemCreated", "showMessage"}},
		{"padded list", " itemCreated ,showMessage, ", []string{"itemCreated", "showMessage"}},
		{"object", `{"toast":{"kind":"info"},"saved":{}}`, []string{"saved", "toast"}},
		{"padded object", `  {"b":1,"a":2}  `, []string{"a", "b"}},
		{"empty object", `{}`, nil},
		{"malformed object names no event", `{not json`, nil},
		{"a JSON array is read as a list", `["a","b"]`, []string{`["a"`, `"b"]`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := htmxtest.TriggerNames(tt.header); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHasTrigger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		event  string
		want   bool
	}{
		{"a name of the list", "itemCreated, showMessage", "showMessage", true},
		{"a key of the object", `{"toast":{"kind":"info"}}`, "toast", true},
		{"another event", "itemCreated", "showMessage", false},
		{"the empty header", "", "itemCreated", false},
		{"a name that is not there", `{"toast":{}}`, "toastx", false},
		{"an empty name is dropped", "a,,b", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := htmxtest.HasTrigger(tt.header, tt.event); got != tt.want {
				t.Fatalf("got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestTriggerDetail(t *testing.T) {
	t.Parallel()

	const objectForm = `{"toast":{"kind":"info","message":"Saved"},"count":42}`

	tests := []struct {
		name   string
		header string
		event  string
		target func() any
		want   any
		ok     bool
	}{
		{
			name:   "an object detail decodes into a struct",
			header: objectForm,
			event:  "toast",
			target: func() any { return &toastDetail{} },
			want:   toastDetail{Kind: "info", Message: "Saved"},
			ok:     true,
		},
		{
			name:   "a scalar detail decodes into its type",
			header: objectForm,
			event:  "count",
			target: func() any { return new(int) },
			want:   42,
			ok:     true,
		},
		{
			name:   "a missing event",
			header: objectForm,
			event:  "missing",
			target: func() any { return &toastDetail{} },
			ok:     false,
		},
		{
			name:   "a name of the list has no detail",
			header: "toast, count",
			event:  "toast",
			target: func() any { return &toastDetail{} },
			ok:     false,
		},
		{
			name:   "a malformed object",
			header: `{not json`,
			event:  "toast",
			target: func() any { return &toastDetail{} },
			ok:     false,
		},
		{
			name:   "the empty header",
			header: "",
			event:  "toast",
			target: func() any { return &toastDetail{} },
			ok:     false,
		},
		{
			name:   "a detail that does not fit the target",
			header: objectForm,
			event:  "toast",
			target: func() any { return new(int) },
			ok:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			target := tt.target()
			if got := htmxtest.TriggerDetail(tt.header, tt.event, target); got != tt.ok {
				t.Fatalf("got %t, want %t", got, tt.ok)
			}

			if !tt.ok {
				return
			}

			decoded := reflect.ValueOf(target).Elem().Interface()
			if !reflect.DeepEqual(decoded, tt.want) {
				t.Fatalf("decoded %#v, want %#v", decoded, tt.want)
			}
		})
	}
}

func TestHtmxHeaders(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	htmx.NewResponse(rec, htmxtest.Request(htmxtest.WithTarget("#items"))).
		Trigger("saved").
		PushURL("/items/42").
		Retarget("#items").
		Apply()

	tests := []struct {
		name   string
		header http.Header
		want   map[string]string
	}{
		{"nil", nil, map[string]string{}},
		{
			name: "only the Hx-* headers are carried",
			header: http.Header{
				"Content-Type":      {"text/html"},
				"Location":          {"/x"},
				htmx.HeaderRetarget: {"#flash"},
			},
			want: map[string]string{"Hx-Retarget": "#flash"},
		},
		{
			name:   "several values are joined as a browser reads them",
			header: http.Header{htmx.HeaderTrigger: {"saved", "toast"}},
			want:   map[string]string{"Hx-Trigger": "saved, toast"},
		},
		{
			name:   "a header without a value is not carried",
			header: http.Header{htmx.HeaderRedirect: {""}, htmx.HeaderRefresh: {}},
			want:   map[string]string{},
		},
		{
			name:   "a non-canonical name is canonicalised",
			header: http.Header{strings.ToLower(htmx.HeaderPushURL): {"/items/42"}},
			want:   map[string]string{"Hx-Push-Url": "/items/42"},
		},
		{
			name:   "the answer of the response builder",
			header: rec.Header(),
			want: map[string]string{
				"Hx-Trigger":  "saved",
				"Hx-Push-Url": "/items/42",
				"Hx-Retarget": "#items",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := htmxtest.HtmxHeaders(tt.header)
			if got == nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHasOOB(t *testing.T) {
	t.Parallel()

	const envelope = `<div id="flash" hx-swap-oob="true">saved</div>`

	tests := []struct {
		name string
		body string
		id   string
		want bool
	}{
		{"the envelope of this library", envelope, "flash", true},
		{"the id of another element", envelope, "toast", false},
		{"the empty body", "", "flash", false},
		{"an element without the swap attribute", `<div id="flash">saved</div>`, "flash", false},
		{
			"the swap attribute after the id",
			`<div hx-swap-oob="true" id="flash">saved</div>`,
			"flash",
			true,
		},
		{
			"another swap value before the id",
			`<li hx-swap-oob="beforeend" id="items">`,
			"items",
			true,
		},
		{
			"attributes between",
			`<div class="alert" id="flash" role="status" hx-swap-oob="true">`,
			"flash",
			true,
		},
		{"single quotes", `<div id='flash' hx-swap-oob='true'>`, "flash", true},
		{"no quotes", `<div id=flash hx-swap-oob=true>`, "flash", true},
		{"spaces around the equals sign", `<div id = "flash" hx-swap-oob = "true">`, "flash", true},
		{"a bare swap attribute", `<div id="flash" hx-swap-oob>`, "flash", true},
		{"the data attribute", `<div id="flash" data-hx-swap-oob="true">`, "flash", true},
		{"upper case names", `<DIV ID="flash" HX-SWAP-OOB="true">`, "flash", true},
		{
			"a greater-than sign in an attribute value",
			`<div title="a>b" id="flash" hx-swap-oob="true">`,
			"flash",
			true,
		},
		{"a self-closing element", `<input id="flash" hx-swap-oob="true"/>`, "flash", true},
		{
			"a less-than sign in the text before",
			`Count: 5 < 10<div id="flash" hx-swap-oob="true">`,
			"flash",
			true,
		},
		{"a closing tag before", `</main><div id="flash" hx-swap-oob="true">`, "flash", true},
		{
			"a declaration before",
			`<!DOCTYPE html><div id="flash" hx-swap-oob="true">`,
			"flash",
			true,
		},
		{"an escaped id", `<div id="&#34;x&#34;" hx-swap-oob="true">`, `"x"`, true},
		{"an entity in the id", `<div id="a&amp;b" hx-swap-oob="true">`, "a&b", true},
		{"the words in text", `<p>The hx-swap-oob attribute and id="flash"</p>`, "flash", false},
		{"an element in a comment", `<!-- <div id="flash" hx-swap-oob="true"> -->`, "flash", false},
		{
			"an element in a script",
			`<script>const html = '<div id="flash" hx-swap-oob="true">'</script>`,
			"flash",
			true,
		},
		{"a tag that never closes", `<div id="flash" hx-swap-oob="true"`, "flash", false},
		{"a quote that never closes", `<div id="flash" hx-swap-oob="true>`, "flash", false},
		{
			"a comment that never closes",
			`<!-- never closes <div id="flash" hx-swap-oob="true">`,
			"flash",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := htmxtest.HasOOB(tt.body, tt.id); got != tt.want {
				t.Fatalf("got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestHasScript(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want bool
	}{
		{"a script element", `<script src="/x.js"></script>`, true},
		{"an upper case tag", `<SCRIPT src="/x.js"></script>`, true},
		{"a module", `<script type="module">init()</script>`, true},
		{"a new line after the name", "<script\n>x</script>", true},
		{"a self-closing tag", `<script/>`, true},
		{"a custom element is no script", `<script-panel></script-panel>`, false},
		{"a space after the bracket", `< script>x</script>`, false},
		{"escaped text", `&lt;script&gt;`, false},
		{"plain markup", `<p>safe</p>`, false},
		{"a script in a comment", `<!-- <script>x</script> -->`, false},
		{
			"a script a script names in its code",
			`<script>document.write("<script>")</script>`,
			true,
		},
		{"the bare tag name at the end", `<script`, false},
		{"the empty body", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := htmxtest.HasScript(tt.body); got != tt.want {
				t.Fatalf("got %t, want %t", got, tt.want)
			}
		})
	}
}

type toastDetail struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}
