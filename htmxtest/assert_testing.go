package htmxtest

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-htmx"
)

// AssertStatus fails the test when the status code differs.
func AssertStatus(tb testing.TB, rec *httptest.ResponseRecorder, want int) {
	tb.Helper()

	if rec.Code != want {
		tb.Fatalf(
			"htmxtest.AssertStatus: got %d, want %d; body: %s",
			rec.Code,
			want,
			rec.Body.String(),
		)
	}
}

// AssertHeader fails the test when the header differs from want.
func AssertHeader(tb testing.TB, rec *httptest.ResponseRecorder, key, want string) {
	tb.Helper()

	if got := rec.Header().Get(key); got != want {
		tb.Fatalf("htmxtest.AssertHeader: %s: got %q, want %q", key, got, want)
	}
}

// AssertBody fails the test when the body differs from want.
func AssertBody(tb testing.TB, rec *httptest.ResponseRecorder, want string) {
	tb.Helper()

	if got := rec.Body.String(); got != want {
		tb.Fatalf("htmxtest.AssertBody: got %q, want %q", got, want)
	}
}

// AssertBodyContains fails the test when the body does not contain substr.
// Use it for a page that embeds a value a test cannot spell in full, such as
// a CSRF token; AssertBody states an exact answer.
func AssertBodyContains(tb testing.TB, rec *httptest.ResponseRecorder, substr string) {
	tb.Helper()

	if got := rec.Body.String(); !strings.Contains(got, substr) {
		tb.Fatalf(
			"htmxtest.AssertBodyContains: the body does not contain %q; body: %s",
			substr,
			got,
		)
	}
}

// AssertBodyJSON fails the test unless the body is the JSON of want. The
// comparison is on the JSON data, so the order of the keys and the spelling
// of the numbers do not matter.
func AssertBodyJSON(tb testing.TB, rec *httptest.ResponseRecorder, want any) {
	tb.Helper()

	encoded, ok := encodeJSON(tb, "htmxtest.AssertBodyJSON", want)
	if !ok {
		return
	}

	if got := rec.Body.String(); !sameJSON([]byte(got), encoded) {
		tb.Fatalf(
			"htmxtest.AssertBodyJSON: the body is not the JSON of the value; body: %s, want: %s",
			got,
			encoded,
		)
	}
}

// AssertTrigger fails the test when the Hx-Trigger header does not name
// event.
func AssertTrigger(tb testing.TB, rec *httptest.ResponseRecorder, event string) {
	tb.Helper()

	assertTrigger(tb, "htmxtest.AssertTrigger", rec.Header().Get(htmx.HeaderTrigger), event)
}

// AssertTriggerIn fails the test when the given trigger header (Hx-Trigger,
// Hx-Trigger-After-Swap, Hx-Trigger-After-Settle) does not name event.
func AssertTriggerIn(tb testing.TB, rec *httptest.ResponseRecorder, header, event string) {
	tb.Helper()

	assertTrigger(tb, "htmxtest.AssertTriggerIn: "+header, rec.Header().Get(header), event)
}

// AssertNoTrigger fails the test when the Hx-Trigger header names event.
func AssertNoTrigger(tb testing.TB, rec *httptest.ResponseRecorder, event string) {
	tb.Helper()

	if HasTrigger(rec.Header().Get(htmx.HeaderTrigger), event) {
		tb.Fatalf("htmxtest.AssertNoTrigger: Hx-Trigger names %q", event)
	}
}

// AssertTriggerDetail fails the test unless Hx-Trigger names event with the
// detail want. The detail is compared as JSON data, so want can be a struct
// with json tags, a map or any value encoding/json encodes, and the order of
// the keys does not matter. Assert on what the handler passed to
// TriggerWithDetail: the runtimes hand the browser a detail that is no JSON
// object as {value: ...}.
func AssertTriggerDetail(tb testing.TB, rec *httptest.ResponseRecorder, event string, want any) {
	tb.Helper()

	header := rec.Header().Get(htmx.HeaderTrigger)

	raw, ok := triggerDetail(header, event)
	if !ok {
		tb.Fatalf(
			"htmxtest.AssertTriggerDetail: Hx-Trigger %q does not name %q with a detail",
			header,
			event,
		)

		return
	}

	encoded, ok := encodeJSON(tb, "htmxtest.AssertTriggerDetail", want)
	if !ok {
		return
	}

	if !sameJSON(raw, encoded) {
		tb.Fatalf(
			"htmxtest.AssertTriggerDetail: the detail of %q differs; got: %s, want: %s",
			event,
			raw,
			encoded,
		)
	}
}

// AssertRedirect fails the test when the response is not a redirect to path.
// Both forms count: Hx-Redirect for an HTMX request and the Location header
// of a browser redirect.
func AssertRedirect(tb testing.TB, rec *httptest.ResponseRecorder, path string) {
	tb.Helper()

	if got := rec.Header().Get(htmx.HeaderRedirect); got == path {
		return
	}

	if got := rec.Header().Get("Location"); got == path {
		return
	}

	tb.Fatalf("htmxtest.AssertRedirect: neither Hx-Redirect %q nor Location %q is %q",
		rec.Header().Get(htmx.HeaderRedirect), rec.Header().Get("Location"), path)
}

// AssertNoRedirect fails the test when the response redirects anywhere: by
// Hx-Redirect or by Location.
func AssertNoRedirect(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	var set []string

	for _, header := range []string{htmx.HeaderRedirect, "Location"} {
		if got := rec.Header().Get(header); got != "" {
			set = append(set, header+" is "+strconv.Quote(got))
		}
	}

	if len(set) > 0 {
		tb.Fatalf("htmxtest.AssertNoRedirect: the response redirects: %s", strings.Join(set, ", "))
	}
}

// AssertLocation fails the test when Hx-Location does not lead to url. Both
// forms count: the plain URL and the JSON object that also names a target or
// a swap, whose path is the URL.
func AssertLocation(tb testing.TB, rec *httptest.ResponseRecorder, url string) {
	tb.Helper()

	got := rec.Header().Get(htmx.HeaderLocation)
	if got != "" && (got == url || locationPath(got) == url) {
		return
	}

	tb.Fatalf("htmxtest.AssertLocation: Hx-Location %q does not lead to %q", got, url)
}

// AssertPushURL fails the test when Hx-Push-Url differs from url.
func AssertPushURL(tb testing.TB, rec *httptest.ResponseRecorder, url string) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderPushURL, url)
}

// AssertReplaceURL fails the test when Hx-Replace-Url differs from url.
func AssertReplaceURL(tb testing.TB, rec *httptest.ResponseRecorder, url string) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderReplaceURL, url)
}

// AssertRefresh fails the test when Hx-Refresh is not "true".
func AssertRefresh(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderRefresh, htmx.HeaderTrue)
}

// AssertNoRefresh fails the test when Hx-Refresh is set to "true".
func AssertNoRefresh(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	if rec.Header().Get(htmx.HeaderRefresh) == htmx.HeaderTrue {
		tb.Fatal("htmxtest.AssertNoRefresh: Hx-Refresh is true")
	}
}

// AssertRetarget fails the test when Hx-Retarget differs from selector.
func AssertRetarget(tb testing.TB, rec *httptest.ResponseRecorder, selector string) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderRetarget, selector)
}

// AssertReswap fails the test when Hx-Reswap differs from want.
func AssertReswap(tb testing.TB, rec *httptest.ResponseRecorder, want htmx.SwapStrategy) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderReswap, string(want))
}

// AssertReselect fails the test when Hx-Reselect differs from selector.
func AssertReselect(tb testing.TB, rec *httptest.ResponseRecorder, selector string) {
	tb.Helper()

	AssertHeader(tb, rec, htmx.HeaderReselect, selector)
}

// AssertOOB fails the test when the body has no out-of-band envelope for id.
func AssertOOB(tb testing.TB, rec *httptest.ResponseRecorder, id string) {
	tb.Helper()

	if got := rec.Body.String(); !HasOOB(got, id) {
		tb.Fatalf("htmxtest.AssertOOB: no out-of-band envelope for %q in body: %s", id, got)
	}
}

// AssertNoOOB fails the test when the body has an out-of-band envelope for
// id.
func AssertNoOOB(tb testing.TB, rec *httptest.ResponseRecorder, id string) {
	tb.Helper()

	if HasOOB(rec.Body.String(), id) {
		tb.Fatalf("htmxtest.AssertNoOOB: the body has an out-of-band envelope for %q", id)
	}
}

// AssertNoScripts fails the test when the body contains a script element.
func AssertNoScripts(tb testing.TB, rec *httptest.ResponseRecorder) {
	tb.Helper()

	if got := rec.Body.String(); HasScript(got) {
		tb.Fatalf("htmxtest.AssertNoScripts: the body contains a script element: %s", got)
	}
}

// AssertHtmxHeaders fails the test unless the Hx-* response headers are
// exactly want: every name with its value, and no other. nil wants none. It
// states the whole HTMX answer in one line, and that nothing else rides it.
//
//	htmxtest.AssertHtmxHeaders(t, rec, map[string]string{
//		htmx.HeaderRetarget: "#flash",
//		htmx.HeaderReswap:   "innerHTML",
//	})
func AssertHtmxHeaders(tb testing.TB, rec *httptest.ResponseRecorder, want map[string]string) {
	tb.Helper()

	expected := make(map[string]string, len(want))
	for name, value := range want {
		canonical := textproto.CanonicalMIMEHeaderKey(name)
		if !strings.HasPrefix(canonical, htmxHeaderPrefix) {
			tb.Fatalf(
				"htmxtest.AssertHtmxHeaders: %s is no Hx-* header; assert it with AssertHeader",
				name,
			)

			return
		}

		expected[canonical] = value
	}

	got := HtmxHeaders(rec.Header())
	if maps.Equal(got, expected) {
		return
	}

	tb.Fatalf(
		"htmxtest.AssertHtmxHeaders: the Hx-* headers differ:\n got:\n%s\nwant:\n%s",
		describeHeaders(got),
		describeHeaders(expected),
	)
}

// AssertFlash fails the test unless the response is the flash of the error
// contract, what htmx.ErrorHandler answers an HTMX request that failed:
// status 200, Hx-Retarget target, Hx-Reswap swap, the detail text as a
// text/plain body, and no other Hx-* header, so a trigger or a URL change set
// before the failure never rides the error answer.
//
//	htmxtest.AssertFlash(t, rec, "#flash", htmx.SwapInnerHTML, "The page could not be displayed. Reload the page.")
func AssertFlash(
	tb testing.TB,
	rec *httptest.ResponseRecorder,
	target string,
	swap htmx.SwapStrategy,
	detail string,
) {
	tb.Helper()

	var problems []string

	if rec.Code != http.StatusOK {
		problems = append(problems, "status is "+strconv.Itoa(rec.Code)+", not 200")
	}

	carried := HtmxHeaders(rec.Header())
	if got := carried[htmx.HeaderRetarget]; got != target {
		problems = append(
			problems,
			fmt.Sprintf("%s is %q, not %q", htmx.HeaderRetarget, got, target),
		)
	}

	if got := carried[htmx.HeaderReswap]; got != string(swap) {
		problems = append(problems, fmt.Sprintf("%s is %q, not %q", htmx.HeaderReswap, got, swap))
	}

	delete(carried, htmx.HeaderRetarget)
	delete(carried, htmx.HeaderReswap)

	for _, header := range slices.Sorted(maps.Keys(carried)) {
		problems = append(problems, fmt.Sprintf("%s %q rides the flash", header, carried[header]))
	}

	if got := rec.Header().Get("Content-Type"); got != htmx.ContentTypePlain {
		problems = append(
			problems,
			fmt.Sprintf("Content-Type is %q, not %q", got, htmx.ContentTypePlain),
		)
	}

	if got := rec.Body.String(); got != detail {
		problems = append(problems, fmt.Sprintf("the body is %q, not %q", got, detail))
	}

	if len(problems) == 0 {
		return
	}

	tb.Fatalf(
		"htmxtest.AssertFlash: the response is not a flash in %s:\n  %s",
		target,
		strings.Join(problems, "\n  "),
	)
}

// AssertScope fails the test when the load scope of the request differs.
func AssertScope(tb testing.TB, r *http.Request, want htmx.LoadScope) {
	tb.Helper()

	if got := htmx.LoadScopeFor(r); got != want {
		tb.Fatalf("htmxtest.AssertScope: got %s, want %s", got, want)
	}
}

// assertTrigger fails the test when value, a trigger header's value, does not
// name event. origin names the assertion and the header in the message.
func assertTrigger(tb testing.TB, origin, value, event string) {
	tb.Helper()

	if !HasTrigger(value, event) {
		tb.Fatalf("%s: %q does not name %q", origin, value, event)
	}
}

// encodeJSON encodes want for a JSON comparison. When want cannot be encoded,
// it fails the test from origin and reports false.
func encodeJSON(tb testing.TB, origin string, want any) ([]byte, bool) {
	tb.Helper()

	encoded, err := json.Marshal(want)
	if err != nil {
		tb.Fatalf("%s: want cannot be encoded as JSON: %v", origin, err)

		return nil, false
	}

	return encoded, true
}

// sameJSON reports whether left and right hold the same JSON data, whatever
// the order of the keys and the spelling of the numbers. A value that does
// not read as JSON is the same as nothing.
func sameJSON(left, right []byte) bool {
	var leftValue, rightValue any

	return json.Unmarshal(left, &leftValue) == nil &&
		json.Unmarshal(right, &rightValue) == nil &&
		reflect.DeepEqual(leftValue, rightValue)
}

// locationPath returns the path of the JSON form of an Hx-Location value, or
// the empty string for any other value.
func locationPath(headerValue string) string {
	if headerValue == "" || headerValue[0] != '{' {
		return ""
	}

	var object struct {
		Path string `json:"path"`
	}

	if json.Unmarshal([]byte(headerValue), &object) != nil {
		return ""
	}

	return object.Path
}

// describeHeaders lists headers sorted by name, one indented "name: value" a
// line, or "(none)".
func describeHeaders(headers map[string]string) string {
	if len(headers) == 0 {
		return "  (none)"
	}

	lines := make([]string, 0, len(headers))
	for name, value := range headers {
		lines = append(lines, "  "+name+": "+value)
	}

	slices.Sort(lines)

	return strings.Join(lines, "\n")
}
