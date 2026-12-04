package htmx_test

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-htmx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("HTMX Response Builder", func() {
	var (
		rec *httptest.ResponseRecorder
		req *http.Request
	)

	BeforeEach(func() {
		rec = httptest.NewRecorder()
		req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	})

	assertHeader := func(resp *htmx.Response, header, expected string) {
		resp.Apply()
		Expect(rec.Header().Get(header)).To(Equal(expected))
	}

	Describe("NewResponse", func() {
		It("creates a response builder", func() {
			Expect(htmx.NewResponse(rec, req)).NotTo(BeNil())
		})
	})

	DescribeTable(
		"header setters",
		func(build func(*htmx.Response) *htmx.Response, header, expected string) {
			assertHeader(build(htmx.NewResponse(rec, req)), header, expected)
		},
		Entry(
			"PushURL",
			func(resp *htmx.Response) *htmx.Response { return resp.PushURL("/users/1") },
			"HX-Push-Url",
			"/users/1",
		),
		Entry(
			"ReplaceURL",
			func(resp *htmx.Response) *htmx.Response { return resp.ReplaceURL("/users/1") },
			"HX-Replace-Url",
			"/users/1",
		),
		Entry(
			"Refresh",
			func(resp *htmx.Response) *htmx.Response { return resp.Refresh() },
			"HX-Refresh",
			htmx.HeaderTrue,
		),
		Entry(
			"Reswap",
			func(resp *htmx.Response) *htmx.Response { return resp.Reswap(htmx.SwapAfterEnd) },
			"HX-Reswap",
			"afterend",
		),
		Entry(
			"Retarget",
			func(resp *htmx.Response) *htmx.Response { return resp.Retarget("#modal") },
			"HX-Retarget",
			"#modal",
		),
		Entry(
			"Reselect",
			func(resp *htmx.Response) *htmx.Response { return resp.Reselect("#content") },
			"HX-Reselect",
			"#content",
		),
		Entry(
			"Trigger",
			func(resp *htmx.Response) *htmx.Response { return resp.Trigger("userCreated") },
			"HX-Trigger",
			"userCreated",
		),
		Entry(
			"TriggerAfterSwap",
			func(resp *htmx.Response) *htmx.Response { return resp.TriggerAfterSwap("dataLoaded") },
			"HX-Trigger-After-Swap",
			"dataLoaded",
		),
		Entry(
			"TriggerAfterSettle",
			func(resp *htmx.Response) *htmx.Response { return resp.TriggerAfterSettle("animationDone") },
			"HX-Trigger-After-Settle",
			"animationDone",
		),
	)

	Describe("Location", func() {
		It("sets HX-Location header", func() {
			htmx.NewResponse(rec, req).Location("/other-page").Apply()
			Expect(rec.Header().Get("Hx-Location")).To(Equal("/other-page"))
		})
	})

	Describe("IsHTMX", func() {
		It("returns true for HTMX requests", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			Expect(htmx.NewResponse(rec, req).IsHTMX()).To(BeTrue())
		})

		It("returns false for regular requests", func() {
			Expect(htmx.NewResponse(rec, req).IsHTMX()).To(BeFalse())
		})
	})

	Describe("Redirect for HTMX requests", func() {
		It("sets HX-Redirect header for HTMX requests", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			htmx.NewResponse(rec, req).Redirect("/login").Apply()
			Expect(rec.Header().Get("Hx-Redirect")).To(Equal("/login"))
		})
	})

	Describe("Redirect for regular requests", func() {
		It("uses HTTP redirect for non-HTMX requests", func() {
			htmx.NewResponse(rec, req).Redirect("/login").Apply()
			Expect(rec.Code).To(Equal(http.StatusSeeOther))
			Expect(rec.Header().Get("Location")).To(Equal("/login"))
		})

		It("answers 400 instead of redirecting to an unsafe target", func() {
			htmx.NewResponse(rec, req).Redirect("https://evil.com").Apply()
			Expect(rec.Code).To(Equal(http.StatusBadRequest))
			Expect(rec.Header().Get("Location")).To(BeEmpty())
		})

		It("writes no body for a Body call that follows a redirect", func() {
			htmx.NewResponse(rec, req).Redirect("/users").Body([]byte("payload"))
			Expect(rec.Code).To(Equal(http.StatusSeeOther))
			Expect(rec.Body.String()).NotTo(ContainSubstring("payload"))
		})

		It("writes no body for a WriteString call that follows a redirect", func() {
			htmx.NewResponse(rec, req).Redirect("/users").WriteString("payload")
			Expect(rec.Code).To(Equal(http.StatusSeeOther))
			Expect(rec.Body.String()).NotTo(ContainSubstring("payload"))
		})

		It("writes no body for a JSON call that follows a redirect", func() {
			htmx.NewResponse(rec, req).Redirect("/users").JSON(map[string]string{"payload": "x"})
			Expect(rec.Code).To(Equal(http.StatusSeeOther))
			Expect(rec.Body.String()).NotTo(ContainSubstring("payload"))
		})
	})

	DescribeTable(
		"Response.Redirect traversal blocks",
		func(input string, expected bool) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)
			htmx.NewResponse(recorder, request).Redirect(input).Apply()

			if expected {
				Expect(recorder.Code).To(Equal(http.StatusSeeOther))
			} else {
				Expect(recorder.Code).ToNot(Equal(http.StatusSeeOther))
			}
		},
		Entry("blocks escape above root", "/../../../etc/passwd", false),
		Entry("allows legitimate normalization", "/a/../b/c", true),
		Entry("blocks deep traversal", "/../../../../../etc/passwd", false),
	)

	Describe("HX-Redirect sanitization", func() {
		It("sanitizes redirect for HTMX requests", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			htmx.NewResponse(rec, req).Redirect("/../../etc/passwd")
			Expect(rec.Header().Get("Hx-Redirect")).To(BeEmpty())
		})

		It("allows safe redirect for HTMX requests", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			htmx.NewResponse(rec, req).Redirect("/users")
			Expect(rec.Header().Get("Hx-Redirect")).To(Equal("/users"))
		})
	})

	Describe("Trigger", func() {
		It("appends multiple triggers", func() {
			htmx.NewResponse(rec, req).Trigger("evt1").Trigger("evt2").Apply()
			Expect(rec.Header().Get("Hx-Trigger")).To(Equal("evt1,evt2"))
		})
	})

	Describe("TriggerWithDetail", func() {
		It("sets HX-Trigger header with JSON detail", func() {
			htmx.NewResponse(rec, req).
				TriggerWithDetail("userCreated", map[string]string{"id": "123"}).
				Apply()
			triggerHeader := rec.Header().Get("Hx-Trigger")
			Expect(triggerHeader).To(ContainSubstring("userCreated"))
			Expect(triggerHeader).To(ContainSubstring("123"))
		})

		It("merges with existing JSON trigger data", func() {
			resp := htmx.NewResponse(rec, req)
			resp.TriggerWithDetail("evt1", map[string]string{"a": "1"})
			resp.TriggerWithDetail("evt2", map[string]string{"b": "2"})
			resp.Apply()

			trigger := rec.Header().Get("Hx-Trigger")
			Expect(trigger).To(ContainSubstring("evt1"))
			Expect(trigger).To(ContainSubstring("evt2"))
		})

		It("falls back to comma when existing header is not JSON", func() {
			resp := htmx.NewResponse(rec, req)
			rec.Header().Set("Hx-Trigger", "not-json")
			resp.TriggerWithDetail("newEvent", map[string]string{"x": "1"})
			resp.Apply()
			Expect(rec.Header().Get("Hx-Trigger")).To(Equal("not-json,newEvent"))
		})

		It("falls back to the bare event name when the detail cannot be encoded", func() {
			htmx.NewResponse(rec, req).TriggerWithDetail("evt", make(chan int)).Apply()
			Expect(rec.Header().Get("Hx-Trigger")).To(Equal("evt"))
		})
	})

	DescribeTable(
		"trigger merge across repeated calls",
		func(build func(*htmx.Response) *htmx.Response, expected string) {
			build(htmx.NewResponse(rec, req))
			Expect(rec.Header().Get("Hx-Trigger")).To(Equal(expected))
		},
		Entry(
			"Trigger then Trigger appends with a comma",
			func(resp *htmx.Response) *htmx.Response { return resp.Trigger("a").Trigger("b") },
			"a,b",
		),
		Entry(
			"TriggerWithDetail writes one JSON object",
			func(resp *htmx.Response) *htmx.Response { return resp.TriggerWithDetail("x", 1) },
			`{"x":1}`,
		),
		Entry(
			"Trigger then TriggerWithDetail falls back to the comma form",
			func(resp *htmx.Response) *htmx.Response { return resp.Trigger("a").TriggerWithDetail("x", 1) },
			"a,x",
		),
	)

	// The merged and notification triggers are built from Go maps, and
	// encoding/json/v2 emits map keys in iteration order, so only the JSON
	// value can be compared, not the bytes.
	DescribeTable(
		"trigger merge with JSON detail",
		func(build func(*htmx.Response) *htmx.Response, expected string) {
			build(htmx.NewResponse(rec, req))
			Expect(decodeJSON(rec.Header().Get("Hx-Trigger"))).To(Equal(decodeJSON(expected)))
		},
		Entry(
			"TriggerWithDetail twice merges both objects",
			func(resp *htmx.Response) *htmx.Response {
				return resp.TriggerWithDetail("x", 1).TriggerWithDetail("y", 2)
			},
			`{"x":1,"y":2}`,
		),
		Entry(
			"NotifySuccess fires showMessage",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifySuccess("Saved") },
			`{"showMessage":{"level":"success","message":"Saved"}}`,
		),
		Entry(
			"NotifyError fires showMessage",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyError("Failed") },
			`{"showMessage":{"level":"error","message":"Failed"}}`,
		),
		Entry(
			"NotifyWarning fires showMessage",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyWarning("Check") },
			`{"showMessage":{"level":"warning","message":"Check"}}`,
		),
		Entry(
			"NotifyInfo fires showMessage",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyInfo("FYI") },
			`{"showMessage":{"level":"info","message":"FYI"}}`,
		),
	)

	DescribeTable(
		"notification methods",
		func(notify func(*htmx.Response) *htmx.Response, level, message string) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)
			notify(htmx.NewResponse(recorder, request)).Apply()
			trigger := recorder.Header().Get("Hx-Trigger")
			Expect(trigger).To(ContainSubstring(level))
			Expect(trigger).To(ContainSubstring(message))
		},
		Entry(
			"NotifySuccess",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifySuccess("Created") },
			"success",
			"Created",
		),
		Entry(
			"NotifyError",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyError("Failed") },
			"error",
			"Failed",
		),
		Entry(
			"NotifyWarning",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyWarning("Warn") },
			"warning",
			"Warn",
		),
		Entry(
			"NotifyInfo",
			func(resp *htmx.Response) *htmx.Response { return resp.NotifyInfo("FYI") },
			"info",
			"FYI",
		),
	)

	Describe("Apply", func() {
		It("sets Content-Type to text/html for HTMX requests", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			htmx.NewResponse(rec, req).Apply()
			Expect(rec.Header().Get("Content-Type")).To(Equal("text/html; charset=utf-8"))
		})

		It("does not set Content-Type for regular requests", func() {
			htmx.NewResponse(rec, req).Apply()
			Expect(rec.Header().Get("Content-Type")).To(BeEmpty())
		})

		It("returns false and writes nothing for a plain request", func() {
			written := htmx.NewResponse(rec, req).Apply()
			Expect(written).To(BeFalse())
			Expect(rec.Header()).To(BeEmpty())
			Expect(rec.Code).To(Equal(http.StatusOK))
			Expect(rec.Body.Len()).To(BeZero())
		})

		It("returns true after writing a deferred redirect", func() {
			written := htmx.NewResponse(rec, req).Redirect("/users").Apply()
			Expect(written).To(BeTrue())
			Expect(rec.Code).To(Equal(http.StatusSeeOther))
			Expect(rec.Header().Get("Location")).To(Equal("/users"))
		})
	})

	Describe("Status", func() {
		It("defers the status code to Apply()", func() {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)
			resp := htmx.NewResponse(recorder, request)
			result := resp.Status(http.StatusCreated)
			Expect(result).To(Equal(resp))
			Expect(recorder.Code).To(Equal(http.StatusOK)) // not written yet
			resp.Apply()
			Expect(recorder.Code).To(Equal(http.StatusCreated))
		})

		It("allows Status then Redirect without breaking the chain", func() {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)
			resp := htmx.NewResponse(recorder, request)
			resp.Status(http.StatusCreated).Redirect("/users").Apply()
			Expect(recorder.Code).To(Equal(http.StatusSeeOther))
			Expect(recorder.Header().Get("Location")).To(Equal("/users"))
		})
	})

	Describe("Header", func() {
		It("sets a custom header", func() {
			resp := htmx.NewResponse(rec, req)
			result := resp.Header("X-Custom", "value")
			Expect(result).To(Equal(resp))
			Expect(rec.Header().Get("X-Custom")).To(Equal("value"))
		})
	})

	Describe("ContentType", func() {
		It("sets Content-Type header", func() {
			resp := htmx.NewResponse(rec, req)
			result := resp.ContentType("text/xml")
			Expect(result).To(Equal(resp))
			Expect(rec.Header().Get("Content-Type")).To(Equal("text/xml"))
		})
	})

	Describe("JSON", func() {
		It("encodes and writes JSON body", func() {
			htmx.NewResponse(rec, req).JSON(map[string]string{"s": "ok"})
			Expect(rec.Header().Get("Content-Type")).To(ContainSubstring("application/json"))
			Expect(rec.Body.String()).To(ContainSubstring(`"s":"ok"`))
		})

		It("keeps the chain on a marshal error and answers 500", func() {
			resp := htmx.NewResponse(rec, req)
			result := resp.JSON(make(chan int))
			Expect(result).To(Equal(resp))
			Expect(rec.Code).To(Equal(http.StatusInternalServerError))
		})
	})

	Describe("WriteString", func() {
		It("writes string body", func() {
			htmx.NewResponse(rec, req).WriteString("hello world")
			Expect(rec.Body.String()).To(Equal("hello world"))
		})

		It("writes via Write when StringWriter is not available", func() {
			recorder := httptest.NewRecorder()
			writer := &nonStringWriter{ResponseWriter: recorder, recorder: recorder}
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)
			htmx.NewResponse(writer, request).WriteString("fallback")
			Expect(recorder.Body.String()).To(Equal("fallback"))
		})

		It("keeps going when the client has gone away", func() {
			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				"/",
				nil,
			)

			failing := &failingWriter{headers: http.Header{}}
			htmx.NewResponse(failing, request).Body([]byte("lost")).WriteString("lost")
			Expect(failing.writes).To(Equal(2))

			failingString := &failingStringWriter{headers: http.Header{}}
			htmx.NewResponse(failingString, request).WriteString("lost")
			Expect(failingString.stringWrites).To(Equal(1))
		})
	})

	Describe("Body", func() {
		It("writes byte body", func() {
			result := htmx.NewResponse(rec, req).Body([]byte("raw bytes"))
			Expect(result).NotTo(BeNil())
			Expect(rec.Body.String()).To(Equal("raw bytes"))
		})
	})

	Describe("Chaining", func() {
		It("allows fluent method chaining", func() {
			req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
			htmx.NewResponse(rec, req).
				Trigger("userCreated").
				PushURL("/users/1").
				Retarget("#user-list").
				Reswap(htmx.SwapInnerHTML).
				Apply()

			Expect(rec.Header().Get("Hx-Trigger")).To(Equal("userCreated"))
			Expect(rec.Header().Get("Hx-Push-Url")).To(Equal("/users/1"))
			Expect(rec.Header().Get("Hx-Retarget")).To(Equal("#user-list"))
			Expect(rec.Header().Get("Hx-Reswap")).To(Equal("innerHTML"))
		})
	})
})

// decodeJSON unmarshals a JSON document into generic values, so two JSON
// strings compare equal regardless of their key order.
func decodeJSON(doc string) any {
	var value any
	Expect(json.Unmarshal([]byte(doc), &value)).To(Succeed())

	return value
}

// nonStringWriter wraps an http.ResponseWriter without implementing
// io.StringWriter, forcing WriteString to fall back to Write.
type nonStringWriter struct {
	http.ResponseWriter

	recorder *httptest.ResponseRecorder
}

func (n *nonStringWriter) Write(p []byte) (int, error) {
	return n.recorder.Write(p)
}

func (n *nonStringWriter) Header() http.Header {
	return n.recorder.Header()
}

func (n *nonStringWriter) WriteHeader(code int) {
	n.recorder.WriteHeader(code)
}

// failingWriter is an http.ResponseWriter whose writes fail, standing in for
// a client that went away before the body was written.
type failingWriter struct {
	headers http.Header

	writes int
}

func (f *failingWriter) Header() http.Header {
	return f.headers
}

func (f *failingWriter) WriteHeader(int) {}

func (f *failingWriter) Write([]byte) (int, error) {
	f.writes++

	return 0, io.ErrClosedPipe
}

// failingStringWriter is an http.ResponseWriter that implements
// io.StringWriter, with failing string writes.
type failingStringWriter struct {
	headers http.Header

	stringWrites int
}

func (f *failingStringWriter) Header() http.Header {
	return f.headers
}

func (f *failingStringWriter) WriteHeader(int) {}

func (f *failingStringWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func (f *failingStringWriter) WriteString(string) (int, error) {
	f.stringWrites++

	return 0, io.ErrClosedPipe
}

func BenchmarkResponseJSON(b *testing.B) {
	data := map[string]string{"s": "ok", "message": "hello world"}

	for b.Loop() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/", nil)
		htmx.NewResponse(rec, req).JSON(data)
	}
}

func BenchmarkResponseWriteString(b *testing.B) {
	for b.Loop() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/", nil)
		htmx.NewResponse(rec, req).WriteString("hello world")
	}
}

func BenchmarkResponseBody(b *testing.B) {
	body := []byte("hello world")

	for b.Loop() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/", nil)
		htmx.NewResponse(rec, req).Body(body)
	}
}
