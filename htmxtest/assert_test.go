package htmxtest_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
	"github.com/larsartmann/go-htmx/htmxtest"
)

type assertionCase struct {
	name   string
	rec    *httptest.ResponseRecorder
	assert func(testing.TB, *httptest.ResponseRecorder)
	fails  string
}

func TestAssertions(t *testing.T) {
	t.Parallel()

	for _, tt := range assertionCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			probe := &reportingTB{}
			tt.assert(probe, tt.rec)

			// Every assertion marks itself as a test helper, so a
			// failure names the line of the test, not a line of the kit.
			if probe.helpers == 0 {
				t.Fatal("the assertion does not mark itself as a test helper")
			}

			if tt.fails == "" {
				if len(probe.messages) != 0 {
					t.Fatalf("the assertion reported %q where it had to pass", probe.messages)
				}

				tt.assert(t, tt.rec)

				return
			}

			assertReported(t, probe, tt.fails)
		})
	}
}

func assertionCases() []assertionCase {
	const pageCouldNotBeDisplayed = "The page could not be displayed. Reload the page."

	none := response(http.StatusOK, "")
	list := response(http.StatusOK, `<ul id="items"><li>saved</li></ul>`)
	envelope := response(http.StatusOK, `<div id="flash" hx-swap-oob="true">saved</div>`)
	toast := response(
		http.StatusOK,
		"",
		htmx.HeaderTrigger,
		`{"toast":{"kind":"success","message":"Saved"}}`,
	)

	flash := response(http.StatusOK, pageCouldNotBeDisplayed,
		htmx.HeaderRetarget, "#flash",
		htmx.HeaderReswap, "innerHTML",
		"Content-Type", htmx.ContentTypePlain,
	)

	redirected := response(http.StatusSeeOther, "", "Location", "/items")

	tests := []assertionCase{
		{"AssertStatus passes", none, status(http.StatusOK), ""},
		{
			name:   "AssertStatus names got, want and the body",
			rec:    response(http.StatusNotFound, "<p>missing</p>"),
			assert: status(http.StatusOK),
			fails:  "htmxtest.AssertStatus: got 404, want 200; body: <p>missing</p>",
		},
		{
			name:   "AssertHeader passes",
			rec:    response(http.StatusOK, "", "X-Greeting", "hi"),
			assert: header("X-Greeting", "hi"),
		},
		{
			name:   "AssertHeader names the header, got and want",
			rec:    none,
			assert: header(htmx.HeaderPushURL, "/items/42"),
			fails:  `htmxtest.AssertHeader: Hx-Push-Url: got "", want "/items/42"`,
		},
		{
			name:   "AssertBody passes",
			rec:    list,
			assert: body(`<ul id="items"><li>saved</li></ul>`),
		},
		{
			name:   "AssertBody names got and want",
			rec:    list,
			assert: body(`<ul id="items"></ul>`),
			fails:  `htmxtest.AssertBody: got "<ul id=\"items\"><li>saved</li></ul>", want "<ul id=\"items\"></ul>"`,
		},
		{
			name:   "AssertBodyContains passes",
			rec:    list,
			assert: contains("<li>saved</li>"),
		},
		{
			name:   "AssertBodyContains shows the body",
			rec:    list,
			assert: contains("<li>deleted</li>"),
			fails: `htmxtest.AssertBodyContains: the body does not contain "<li>deleted</li>"; ` +
				`body: <ul id="items"><li>saved</li></ul>`,
		},
		{
			name:   "AssertBodyJSON passes whatever the order of the keys",
			rec:    response(http.StatusOK, `{"b":[1,2],"a":"x"}`),
			assert: bodyJSON(map[string]any{"a": "x", "b": []int{1, 2}}),
		},
		{
			name: "AssertBodyJSON passes a struct with tags",
			rec:  response(http.StatusOK, `{"message":"Saved","kind":"success"}`),
			assert: bodyJSON(toastDetail{
				Kind:    "success",
				Message: "Saved",
			}),
		},
		{
			name:   "AssertBodyJSON names the body and the value",
			rec:    response(http.StatusOK, `{"count":1}`),
			assert: bodyJSON(map[string]int{"count": 2}),
			fails:  `htmxtest.AssertBodyJSON: the body is not the JSON of the value; body: {"count":1}, want: {"count":2}`,
		},
		{
			name:   "AssertBodyJSON reports a value that cannot be encoded",
			rec:    none,
			assert: bodyJSON(unencodable{}),
			fails:  "htmxtest.AssertBodyJSON: want cannot be encoded as JSON: <json>the fixture cannot be encoded",
		},
		{
			name:   "AssertTrigger passes a name of the list",
			rec:    response(http.StatusOK, "", htmx.HeaderTrigger, "itemsLoaded, saved"),
			assert: trigger("saved"),
		},
		{
			name:   "AssertTrigger passes a key of the object",
			rec:    toast,
			assert: trigger("toast"),
		},
		{
			name:   "AssertTrigger names the header value and the event",
			rec:    response(http.StatusOK, "", htmx.HeaderTrigger, "deleted"),
			assert: trigger("saved"),
			fails:  `htmxtest.AssertTrigger: "deleted" does not name "saved"`,
		},
		{
			name:   "AssertTriggerIn passes",
			rec:    response(http.StatusOK, "", htmx.HeaderTriggerAfterSwap, `{"saved":{"id":1}}`),
			assert: triggerIn(htmx.HeaderTriggerAfterSwap, "saved"),
		},
		{
			name:   "AssertTriggerIn names the header",
			rec:    response(http.StatusOK, "", htmx.HeaderTriggerAfterSettle, "deleted"),
			assert: triggerIn(htmx.HeaderTriggerAfterSettle, "saved"),
			fails:  `htmxtest.AssertTriggerIn: Hx-Trigger-After-Settle: "deleted" does not name "saved"`,
		},
		{
			name:   "AssertNoTrigger passes another event",
			rec:    response(http.StatusOK, "", htmx.HeaderTrigger, "deleted"),
			assert: noTrigger("saved"),
		},
		{
			name:   "AssertNoTrigger names the event",
			rec:    toast,
			assert: noTrigger("toast"),
			fails:  `htmxtest.AssertNoTrigger: Hx-Trigger names "toast"`,
		},
		{
			name: "AssertTriggerDetail passes a struct",
			rec:  toast,
			assert: triggerDetail("toast", toastDetail{
				Kind:    "success",
				Message: "Saved",
			}),
		},
		{
			name: "AssertTriggerDetail passes nested data whatever the order of the keys",
			rec: response(http.StatusOK, "", htmx.HeaderTrigger,
				`{"saved":{"item":{"id":42,"names":["a","b"]},"ok":true}}`),
			assert: triggerDetail("saved", map[string]any{
				"ok":   true,
				"item": map[string]any{"names": []string{"a", "b"}, "id": 42},
			}),
		},
		{
			name:   "AssertTriggerDetail passes a scalar",
			rec:    response(http.StatusOK, "", htmx.HeaderTrigger, `{"count":42}`),
			assert: triggerDetail("count", 42),
		},
		{
			name:   "AssertTriggerDetail reports an event the header does not name",
			rec:    none,
			assert: triggerDetail("toast", toastDetail{}),
			fails:  `htmxtest.AssertTriggerDetail: Hx-Trigger "" does not name "toast" with a detail`,
		},
		{
			name:   "AssertTriggerDetail reports an event without a detail",
			rec:    response(http.StatusOK, "", htmx.HeaderTrigger, "toast"),
			assert: triggerDetail("toast", toastDetail{}),
			fails:  `htmxtest.AssertTriggerDetail: Hx-Trigger "toast" does not name "toast" with a detail`,
		},
		{
			name: "AssertTriggerDetail names got and want",
			rec: response(http.StatusOK, "", htmx.HeaderTrigger,
				`{"toast":{"kind":"success","message":"Saving"}}`),
			assert: triggerDetail("toast", toastDetail{Kind: "success", Message: "Saved"}),
			fails: `htmxtest.AssertTriggerDetail: the detail of "toast" differs; ` +
				`got: {"kind":"success","message":"Saving"}, want: {"kind":"success","message":"Saved"}`,
		},
		{
			name:   "AssertTriggerDetail reports a value that cannot be encoded",
			rec:    toast,
			assert: triggerDetail("toast", unencodable{}),
			fails:  "htmxtest.AssertTriggerDetail: want cannot be encoded as JSON: <json>the fixture cannot be encoded",
		},
		{
			name:   "AssertRedirect passes Hx-Redirect",
			rec:    response(http.StatusOK, "", htmx.HeaderRedirect, "/login"),
			assert: redirect("/login"),
		},
		{
			name:   "AssertRedirect passes Location",
			rec:    redirected,
			assert: redirect("/items"),
		},
		{
			name:   "AssertRedirect names both headers and the path",
			rec:    response(http.StatusOK, "", htmx.HeaderRedirect, "/dashboard"),
			assert: redirect("/login"),
			fails:  `htmxtest.AssertRedirect: neither Hx-Redirect "/dashboard" nor Location "" is "/login"`,
		},
		{
			name:   "AssertNoRedirect passes",
			rec:    none,
			assert: noRedirect,
		},
		{
			name:   "AssertNoRedirect names Location",
			rec:    redirected,
			assert: noRedirect,
			fails:  `htmxtest.AssertNoRedirect: the response redirects: Location is "/items"`,
		},
		{
			name:   "AssertNoRedirect names both headers",
			rec:    response(http.StatusOK, "", htmx.HeaderRedirect, "/a", "Location", "/b"),
			assert: noRedirect,
			fails:  `htmxtest.AssertNoRedirect: the response redirects: Hx-Redirect is "/a", Location is "/b"`,
		},
		{
			name:   "AssertLocation passes the plain URL",
			rec:    response(http.StatusOK, "", htmx.HeaderLocation, "/items/42"),
			assert: location("/items/42"),
		},
		{
			name: "AssertLocation passes the JSON form",
			rec: response(http.StatusOK, "", htmx.HeaderLocation,
				`{"path":"/items/42","target":"#items","swap":"innerHTML"}`),
			assert: location("/items/42"),
		},
		{
			name:   "AssertLocation names the header and the URL",
			rec:    response(http.StatusOK, "", htmx.HeaderLocation, "/login"),
			assert: location("/items/42"),
			fails:  `htmxtest.AssertLocation: Hx-Location "/login" does not lead to "/items/42"`,
		},
		{
			name:   "AssertLocation reports a missing header",
			rec:    none,
			assert: location("/items/42"),
			fails:  `htmxtest.AssertLocation: Hx-Location "" does not lead to "/items/42"`,
		},
		{
			name:   "AssertPushURL passes",
			rec:    response(http.StatusOK, "", htmx.HeaderPushURL, "/items/42"),
			assert: named(htmxtest.AssertPushURL, "/items/42"),
		},
		{
			name:   "AssertPushURL names got and want",
			rec:    response(http.StatusOK, "", htmx.HeaderPushURL, "/items/43"),
			assert: named(htmxtest.AssertPushURL, "/items/42"),
			fails:  `htmxtest.AssertHeader: Hx-Push-Url: got "/items/43", want "/items/42"`,
		},
		{
			name:   "AssertReplaceURL passes",
			rec:    response(http.StatusOK, "", htmx.HeaderReplaceURL, "/items/42"),
			assert: named(htmxtest.AssertReplaceURL, "/items/42"),
		},
		{
			name:   "AssertReplaceURL names got and want",
			rec:    response(http.StatusOK, "", htmx.HeaderReplaceURL, "/items/43"),
			assert: named(htmxtest.AssertReplaceURL, "/items/42"),
			fails:  `htmxtest.AssertHeader: Hx-Replace-Url: got "/items/43", want "/items/42"`,
		},
		{
			name:   "AssertRefresh passes",
			rec:    response(http.StatusOK, "", htmx.HeaderRefresh, htmx.HeaderTrue),
			assert: refresh,
		},
		{
			name:   "AssertRefresh reports a missing header",
			rec:    none,
			assert: refresh,
			fails:  `htmxtest.AssertHeader: Hx-Refresh: got "", want "true"`,
		},
		{
			name:   "AssertNoRefresh passes",
			rec:    none,
			assert: noRefresh,
		},
		{
			name:   "AssertNoRefresh passes a refresh switched off",
			rec:    response(http.StatusOK, "", htmx.HeaderRefresh, "false"),
			assert: noRefresh,
		},
		{
			name:   "AssertNoRefresh reports a refresh",
			rec:    response(http.StatusOK, "", htmx.HeaderRefresh, htmx.HeaderTrue),
			assert: noRefresh,
			fails:  "htmxtest.AssertNoRefresh: Hx-Refresh is true",
		},
		{
			name:   "AssertRetarget passes",
			rec:    response(http.StatusOK, "", htmx.HeaderRetarget, "#modal"),
			assert: named(htmxtest.AssertRetarget, "#modal"),
		},
		{
			name:   "AssertRetarget names got and want",
			rec:    response(http.StatusOK, "", htmx.HeaderRetarget, "#flash"),
			assert: named(htmxtest.AssertRetarget, "#modal"),
			fails:  `htmxtest.AssertHeader: Hx-Retarget: got "#flash", want "#modal"`,
		},
		{
			name:   "AssertReswap passes",
			rec:    response(http.StatusOK, "", htmx.HeaderReswap, "outerHTML"),
			assert: reswap(htmx.SwapOuterHTML),
		},
		{
			name:   "AssertReswap names got and want",
			rec:    response(http.StatusOK, "", htmx.HeaderReswap, "innerHTML"),
			assert: reswap(htmx.SwapOuterHTML),
			fails:  `htmxtest.AssertHeader: Hx-Reswap: got "innerHTML", want "outerHTML"`,
		},
		{
			name:   "AssertReselect passes",
			rec:    response(http.StatusOK, "", htmx.HeaderReselect, "#items li"),
			assert: named(htmxtest.AssertReselect, "#items li"),
		},
		{
			name:   "AssertReselect names got and want",
			rec:    response(http.StatusOK, "", htmx.HeaderReselect, "li"),
			assert: named(htmxtest.AssertReselect, "#items li"),
			fails:  `htmxtest.AssertHeader: Hx-Reselect: got "li", want "#items li"`,
		},
		{
			name:   "AssertOOB passes",
			rec:    envelope,
			assert: oob("flash"),
		},
		{
			name:   "AssertOOB names the id and shows the body",
			rec:    envelope,
			assert: oob("toast"),
			fails: `htmxtest.AssertOOB: no out-of-band envelope for "toast" in body: ` +
				`<div id="flash" hx-swap-oob="true">saved</div>`,
		},
		{
			name:   "AssertNoOOB passes",
			rec:    list,
			assert: noOOB("flash"),
		},
		{
			name:   "AssertNoOOB names the id",
			rec:    envelope,
			assert: noOOB("flash"),
			fails:  `htmxtest.AssertNoOOB: the body has an out-of-band envelope for "flash"`,
		},
		{
			name:   "AssertNoScripts passes",
			rec:    list,
			assert: noScripts,
		},
		{
			name:   "AssertNoScripts shows the body",
			rec:    response(http.StatusOK, `<script>alert("x")</script>`),
			assert: noScripts,
			fails:  `htmxtest.AssertNoScripts: the body contains a script element: <script>alert("x")</script>`,
		},
		{
			name: "AssertHtmxHeaders passes the exact set",
			rec: response(
				http.StatusOK,
				"",
				htmx.HeaderRetarget,
				"#flash",
				htmx.HeaderReswap,
				"innerHTML",
			),
			assert: htmxHeaders(map[string]string{
				htmx.HeaderRetarget:                "#flash",
				strings.ToLower(htmx.HeaderReswap): "innerHTML",
			}),
		},
		{
			name:   "AssertHtmxHeaders passes when none is wanted and none is set",
			rec:    none,
			assert: htmxHeaders(nil),
		},
		{
			name: "AssertHtmxHeaders lists got and want",
			rec: response(
				http.StatusOK,
				"",
				htmx.HeaderRetarget,
				"#flash",
				htmx.HeaderTrigger,
				"saved",
			),
			assert: htmxHeaders(map[string]string{
				htmx.HeaderRetarget: "#flash",
				htmx.HeaderReswap:   "innerHTML",
			}),
			fails: "htmxtest.AssertHtmxHeaders: the Hx-* headers differ:\n" +
				" got:\n  Hx-Retarget: #flash\n  Hx-Trigger: saved\n" +
				"want:\n  Hx-Reswap: innerHTML\n  Hx-Retarget: #flash",
		},
		{
			name:   "AssertHtmxHeaders refuses a header that is not Hx-*",
			rec:    none,
			assert: htmxHeaders(map[string]string{"Location": "/items"}),
			fails:  "htmxtest.AssertHtmxHeaders: Location is no Hx-* header; assert it with AssertHeader",
		},
		{
			name:   "AssertFlash passes",
			rec:    flash,
			assert: flashIn("#flash", htmx.SwapInnerHTML, pageCouldNotBeDisplayed),
		},
		{
			name: "AssertFlash passes the target and swap of a config",
			rec: response(http.StatusOK, "Name is required.",
				htmx.HeaderRetarget, "#form-errors",
				htmx.HeaderReswap, "beforeend",
				"Content-Type", htmx.ContentTypePlain,
			),
			assert: flashIn("#form-errors", htmx.SwapBeforeEnd, "Name is required."),
		},
		{
			name: "AssertFlash lists everything that is not the flash",
			rec: response(http.StatusInternalServerError, "boom",
				htmx.HeaderRetarget, "#modal",
				htmx.HeaderPushURL, "/items/42",
				htmx.HeaderTrigger, "saved",
				"Content-Type", "text/html; charset=utf-8",
			),
			assert: flashIn("#flash", htmx.SwapInnerHTML, pageCouldNotBeDisplayed),
			fails: "htmxtest.AssertFlash: the response is not a flash in #flash:\n" +
				"  status is 500, not 200\n" +
				`  Hx-Retarget is "#modal", not "#flash"` + "\n" +
				`  Hx-Reswap is "", not "innerHTML"` + "\n" +
				`  Hx-Push-Url "/items/42" rides the flash` + "\n" +
				`  Hx-Trigger "saved" rides the flash` + "\n" +
				`  Content-Type is "text/html; charset=utf-8", not "text/plain; charset=utf-8"` + "\n" +
				`  the body is "boom", not "The page could not be displayed. Reload the page."`,
		},
	}

	return tests
}

func TestAssertScope(t *testing.T) {
	t.Parallel()

	htmxtest.AssertScope(t, htmxtest.Request(), htmx.ScopeFragment)

	assertFails(t, "htmxtest.AssertScope: got fragment, want page", func(tb testing.TB) {
		htmxtest.AssertScope(tb, htmxtest.Request(), htmx.ScopePage)
	})
}

func TestServeMarksItselfAsATestHelper(t *testing.T) {
	t.Parallel()

	probe := &reportingTB{}

	got := htmxtest.Serve(
		probe,
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		htmxtest.PageRequest(),
	)

	if probe.helpers != 1 || len(probe.messages) != 0 || got == nil {
		t.Fatalf("helpers %d, messages %q, recorder %v", probe.helpers, probe.messages, got)
	}
}

func status(want int) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertStatus(tb, rec, want) }
}

func header(key, want string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertHeader(tb, rec, key, want) }
}

func body(want string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertBody(tb, rec, want) }
}

func contains(substr string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertBodyContains(tb, rec, substr) }
}

func bodyJSON(want any) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertBodyJSON(tb, rec, want) }
}

func trigger(event string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertTrigger(tb, rec, event) }
}

func triggerIn(headerName, event string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) {
		htmxtest.AssertTriggerIn(tb, rec, headerName, event)
	}
}

func noTrigger(event string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertNoTrigger(tb, rec, event) }
}

func triggerDetail(event string, want any) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) {
		htmxtest.AssertTriggerDetail(tb, rec, event, want)
	}
}

func redirect(path string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertRedirect(tb, rec, path) }
}

var noRedirect = func(tb testing.TB, rec *httptest.ResponseRecorder) {
	htmxtest.AssertNoRedirect(tb, rec)
}

func location(url string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertLocation(tb, rec, url) }
}

func named(
	assertion func(testing.TB, *httptest.ResponseRecorder, string),
	want string,
) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { assertion(tb, rec, want) }
}

var refresh = func(tb testing.TB, rec *httptest.ResponseRecorder) {
	htmxtest.AssertRefresh(tb, rec)
}

var noRefresh = func(tb testing.TB, rec *httptest.ResponseRecorder) {
	htmxtest.AssertNoRefresh(tb, rec)
}

func reswap(want htmx.SwapStrategy) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertReswap(tb, rec, want) }
}

func oob(id string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertOOB(tb, rec, id) }
}

func noOOB(id string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertNoOOB(tb, rec, id) }
}

var noScripts = func(tb testing.TB, rec *httptest.ResponseRecorder) {
	htmxtest.AssertNoScripts(tb, rec)
}

func htmxHeaders(want map[string]string) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) { htmxtest.AssertHtmxHeaders(tb, rec, want) }
}

func flashIn(
	target string,
	swap htmx.SwapStrategy,
	detail string,
) func(testing.TB, *httptest.ResponseRecorder) {
	return func(tb testing.TB, rec *httptest.ResponseRecorder) {
		htmxtest.AssertFlash(tb, rec, target, swap, detail)
	}
}

func assertFails(t *testing.T, want string, run func(testing.TB)) {
	t.Helper()

	probe := &reportingTB{}
	run(probe)

	assertReported(t, probe, want)
}

// assertReported checks that an assertion run against the stand-in test
// reported one message, want. A want with <json> in it has the text of
// encoding/json there.
func assertReported(t *testing.T, probe *reportingTB, want string) {
	t.Helper()

	if len(probe.messages) != 1 {
		t.Fatalf(
			"the assertion reported %d messages %q, want exactly one",
			len(probe.messages),
			probe.messages,
		)

		return
	}

	got := probe.messages[0]

	prefix, suffix, elided := strings.Cut(want, "<json>")
	if elided {
		if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, suffix) {
			t.Fatalf("failure message:\ngot  %q\nwant %s<json>%s", got, prefix, suffix)
		}

		return
	}

	if got != want {
		t.Fatalf("failure message:\ngot  %q\nwant %q", got, want)
	}
}

type reportingTB struct {
	testing.TB

	messages []string
	helpers  int
}

func (r *reportingTB) Helper() { r.helpers++ }

func (r *reportingTB) Fatal(args ...any) { r.messages = append(r.messages, fmt.Sprint(args...)) }

func (r *reportingTB) Fatalf(format string, args ...any) {
	r.messages = append(r.messages, fmt.Sprintf(format, args...))
}

func (r *reportingTB) Error(args ...any) { r.Fatal(args...) }

func (r *reportingTB) Errorf(format string, args ...any) { r.Fatalf(format, args...) }

type unencodable struct{}

var errUnencodable = errors.New("the fixture cannot be encoded")

func (unencodable) MarshalJSON() ([]byte, error) { return nil, errUnencodable }

// response builds a recorder as a handler's answer: the status, a header
// per pair of strings, and the body.
func response(status int, body string, headers ...string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	for index := 0; index+1 < len(headers); index += 2 {
		rec.Header().Set(headers[index], headers[index+1])
	}

	rec.WriteHeader(status)
	_, _ = rec.WriteString(body)

	return rec
}
