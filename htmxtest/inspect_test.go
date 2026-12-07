package htmxtest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

func TestRequestFactories(t *testing.T) {
	t.Parallel()

	t.Run("request is an HTMX fragment load", func(t *testing.T) {
		t.Parallel()

		r := htmxtest.Request()
		htmxtest.AssertScope(t, r, htmx.ScopeFragment)

		if !htmx.IsRequest(r) || r.Method != http.MethodGet || r.URL.Path != "/" {
			t.Fatalf("unexpected request: %#v", r)
		}
	})

	t.Run("page request has no HTMX headers", func(t *testing.T) {
		t.Parallel()

		r := htmxtest.PageRequest()
		htmxtest.AssertScope(t, r, htmx.ScopePage)

		if htmx.IsRequest(r) {
			t.Fatal("page request is an HTMX request")
		}
	})

	t.Run("options set the headers the library parses", func(t *testing.T) {
		t.Parallel()

		r := htmxtest.Request(
			htmxtest.WithMethod(http.MethodPost),
			htmxtest.WithTarget("#user-list"),
			htmxtest.WithTrigger("save-btn"),
			htmxtest.WithTriggerName("save"),
			htmxtest.WithCurrentURL("/users?page=2"),
			htmxtest.WithPrompt("Lars"),
			htmxtest.WithHeader("X-Custom", "yes"),
		)

		parsed := htmx.ParseRequest(r)
		if parsed.Target != "#user-list" || parsed.TriggerID != "save-btn" ||
			parsed.TriggerName != "save" || parsed.CurrentURL != "/users?page=2" ||
			parsed.Prompt != "Lars" {
			t.Errorf("parsed request: %#v", parsed)
		}

		if r.Method != http.MethodPost || r.Header.Get("X-Custom") != "yes" {
			t.Errorf("method %q, custom header %q", r.Method, r.Header.Get("X-Custom"))
		}
	})

	t.Run("later options override earlier ones", func(t *testing.T) {
		t.Parallel()

		r := htmxtest.Request(htmxtest.WithTarget("#a"), htmxtest.WithTarget("#b"))
		htmxtest.AssertScope(t, r, htmx.ScopeFragment)

		if htmx.Target(r) != "#b" {
			t.Fatalf("target %q", htmx.Target(r))
		}
	})

	t.Run("boosted and history restores are page loads", func(t *testing.T) {
		t.Parallel()

		htmxtest.AssertScope(t, htmxtest.Request(htmxtest.WithBoosted()), htmx.ScopePage)
		htmxtest.AssertScope(t, htmxtest.Request(htmxtest.WithHistoryRestore()), htmx.ScopePage)
	})
}

func TestTriggerNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   []string
	}{
		{"empty", "", nil},
		{"single", "itemCreated", []string{"itemCreated"}},
		{"list", "itemCreated, showMessage", []string{"itemCreated", "showMessage"}},
		{"object", `{"toast":{"kind":"info"},"saved":{}}`, []string{"saved", "toast"}},
		{"broken object", `{not json`, []string{"{not json"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := htmxtest.TriggerNames(tt.header)
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTriggerDetail(t *testing.T) {
	t.Parallel()

	header := `{"toast":{"kind":"info","message":"Saved"}}`

	var detail struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
	}
	if !htmxtest.TriggerDetail(header, "toast", &detail) || detail.Kind != "info" ||
		detail.Message != "Saved" {
		t.Fatalf("detail %+v", detail)
	}

	if htmxtest.TriggerDetail(header, "missing", &detail) {
		t.Fatal("missing event decoded")
	}

	if htmxtest.TriggerDetail("plain", "plain", &detail) {
		t.Fatal("plain name decoded as detail")
	}
}

func TestRenderHelpers(t *testing.T) {
	t.Parallel()

	got, err := htmxtest.Render(htmxtest.StringRenderer("<p>hi</p>"))
	if err != nil || got != "<p>hi</p>" {
		t.Fatalf("got %q, %v", got, err)
	}

	wantErr := errExplosion

	got, err = htmxtest.Render(htmxtest.FailingRenderer{Partial: "<p>", Err: wantErr})
	if !errors.Is(err, wantErr) || got != "" {
		t.Fatalf("got %q, %v", got, err)
	}

	if got := htmxtest.MustRender(
		t,
		htmx.OOB("n", htmxtest.StringRenderer("x")),
	); got != `<div id="n" hx-swap-oob="true">x</div>` {
		t.Fatalf("oob: %q", got)
	}
}

func TestOOBAndScriptDetection(t *testing.T) {
	t.Parallel()

	if !htmxtest.HasOOB(`<div id="flash" hx-swap-oob="true">ok</div>`, "flash") {
		t.Fatal("envelope not found")
	}

	if htmxtest.HasOOB(`<div id="flash">ok</div>`, "flash") {
		t.Fatal("plain div counted as envelope")
	}

	if !htmxtest.HasScript("<SCRIPT src=\"/x.js\"></script>") || htmxtest.HasScript("<p>safe</p>") {
		t.Fatal("script detection")
	}
}

func TestAssertionsPassAndFail(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	rec.Header().Set(htmx.HeaderTrigger, `{"saved":{"id":1}}`)
	rec.Header().Set(htmx.HeaderRedirect, "/login")
	rec.Header().Set(htmx.HeaderRefresh, htmx.HeaderTrue)
	rec.Header().Set(htmx.HeaderRetarget, "#flash")
	rec.Header().Set(htmx.HeaderTriggerAfterSwap, `{"saved":{}}`)
	rec.WriteString(`<div id="n" hx-swap-oob="true">x</div>`)

	htmxtest.AssertTrigger(t, rec, "saved")
	htmxtest.AssertTriggerIn(t, rec, htmx.HeaderTriggerAfterSwap, "saved")
	htmxtest.AssertNoTrigger(t, rec, "deleted")
	htmxtest.AssertRedirect(t, rec, "/login")
	htmxtest.AssertRefresh(t, rec)
	htmxtest.AssertRetarget(t, rec, "#flash")
	htmxtest.AssertOOB(t, rec, "n")
	htmxtest.AssertNoScripts(t, rec)
	htmxtest.AssertStatus(t, rec, http.StatusOK)
	htmxtest.AssertBody(t, rec, `<div id="n" hx-swap-oob="true">x</div>`)

	hello := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Greeting", "hi")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("hello"))
	})

	viaServe := htmxtest.Serve(t, hello, htmxtest.PageRequest())
	viaRecord := htmxtest.Record(hello, htmxtest.PageRequest())
	htmxtest.AssertStatus(t, viaRecord, http.StatusTeapot)
	htmxtest.AssertHeader(t, viaRecord, "X-Greeting", "hi")
	htmxtest.AssertBody(t, viaRecord, "hello")

	if viaServe.Code != viaRecord.Code || viaServe.Body.String() != viaRecord.Body.String() {
		t.Errorf("Serve and Record disagree: %d %q vs %d %q",
			viaServe.Code, viaServe.Body.String(), viaRecord.Code, viaRecord.Body.String())
	}

	browser := httptest.NewRecorder()
	browser.Header().Set("Location", "/items")
	htmxtest.AssertRedirect(t, browser, "/items")
	htmxtest.AssertNoRefresh(t, browser)

	none := httptest.NewRecorder()
	htmxtest.AssertNoRedirect(t, none)

	for name, fail := range map[string]func(testing.TB){
		"trigger":     func(tb testing.TB) { tb.Helper(); htmxtest.AssertTrigger(tb, none, "saved") },
		"no trigger":  func(tb testing.TB) { tb.Helper(); htmxtest.AssertNoTrigger(tb, rec, "saved") },
		"redirect":    func(tb testing.TB) { tb.Helper(); htmxtest.AssertRedirect(tb, none, "/x") },
		"no redirect": func(tb testing.TB) { tb.Helper(); htmxtest.AssertNoRedirect(tb, rec) },
		"refresh":     func(tb testing.TB) { tb.Helper(); htmxtest.AssertRefresh(tb, none) },
		"no refresh":  func(tb testing.TB) { tb.Helper(); htmxtest.AssertNoRefresh(tb, rec) },
		"retarget":    func(tb testing.TB) { tb.Helper(); htmxtest.AssertRetarget(tb, none, "#flash") },
		"oob":         func(tb testing.TB) { tb.Helper(); htmxtest.AssertOOB(tb, none, "n") },
		"scripts":     func(tb testing.TB) { tb.Helper(); htmxtest.AssertNoScripts(tb, recHeader(`<script>1</script>`)) },
		"header":      func(tb testing.TB) { tb.Helper(); htmxtest.AssertHeader(tb, none, "X-A", "1") },
		"status":      func(tb testing.TB) { tb.Helper(); htmxtest.AssertStatus(tb, none, http.StatusTeapot) },
		"body":        func(tb testing.TB) { tb.Helper(); htmxtest.AssertBody(tb, none, "x") },
		"scope":       func(tb testing.TB) { tb.Helper(); htmxtest.AssertScope(tb, htmxtest.Request(), htmx.ScopePage) },
		"must render": func(tb testing.TB) { tb.Helper(); htmxtest.MustRender(tb, htmxtest.FailingRenderer{Err: errAssertion}) },
	} {
		if !fails(t, fail) {
			t.Errorf("%s: assertion passed where it had to fail", name)
		}
	}
}

var (
	errAssertion = errors.New("boom")
	errExplosion = errors.New("template explosion")
)

func recHeader(body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rec.WriteString(body)

	return rec
}

// fails runs an assertion against a stand-in testing type and reports
// whether it failed the test.
func fails(t *testing.T, run func(testing.TB)) bool {
	t.Helper()

	probe := &probeTB{}
	run(probe)

	return probe.failed
}

type probeTB struct {
	testing.TB

	failed bool
}

func (p *probeTB) Helper() {}

func (p *probeTB) Fatal(_ ...any) { p.failed = true }

func (p *probeTB) Fatalf(_ string, _ ...any) { p.failed = true }
