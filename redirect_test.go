package htmx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-htmx"
)

// The vectors merge every redirect test set of cqrs-htmx: the prefix-only
// SafeRedirectPath table, the loginpage and adminui copies of it, the
// sanitizeRedirectURL traversal and scheme tables, and the fuzz seeds.
func TestSafeRedirectPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		wantPath string
		wantOK   bool
	}{
		{"empty", "", "", false},
		{"root", "/", "/", true},
		{"simple path", "/users", "/users", true},
		{"nested path", "/admin/users/42", "/admin/users/42", true},
		{"query only path", "/?next=/x", "/?next=/x", true},
		{"protocol-relative", "//evil.com", "", false},
		{"protocol-relative with path", "//evil.com/a", "", false},
		{"backslash bypass", `/\/evil.com`, "", false},
		{"backslash only", `/\evil.com`, "", false},
		// Stricter than the prefix-only guard, which returned this unchanged.
		{"backslash after segment", `/a/\evil.com`, "", false},
		{"scheme-bearing", "https://evil.com", "", false},
		{"relative", "users", "", false},
		{"dot-dot stays relative", "/a/../b", "/a/../b", true},
		{"dashboard", "/dashboard", "/dashboard", true},
		{"relative path", "relative", "", false},
		{"admin users", "/admin/users", "/admin/users", true},
		{"admin tenant", "/admin/tenants/acme", "/admin/tenants/acme", true},
		{"protocol-relative sub path", "//evil.com/x", "", false},
		{"blocks escape above root", "/../../../etc/passwd", "", false},
		{"allows legitimate normalization", "/a/../b/c", "/a/../b/c", true},
		{"blocks deep traversal", "/../../../../../etc/passwd", "", false},
		{"path", "/path", "/path", true},
		{"javascript scheme", "javascript:alert(1)", "", false},
		{"data scheme", "data:text/html,<script>alert(1)</script>", "", false},
		{"fragment only", "#section", "", false},
		{"query only", "?foo=bar", "", false},
		{"userinfo URL", "http://user@host", "", false},
		{"unparseable", "://\x00bad", "", false},
		{"traversal after a segment", "/a/../../../b", "", false},
		{"mailto scheme", "mailto:x@y", "", false},
		{"encoded dot-dot", "/%2e%2e/x", "", false},
		{"control character", "/a\x00b", "", false},
		{"path with a space", "/a b", "/a b", true},
		{"query and fragment survive", "/users?next=/x#top", "/users?next=/x#top", true},
		// Browsers skip any run of leading slashes, so these leave the origin.
		{"bare double slash", "//", "", false},
		{"triple slash", "///evil.com", "", false},
		{"quadruple slash", "////evil.com", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := htmx.SafeRedirectPath(tt.raw)
			if got != tt.wantPath || ok != tt.wantOK {
				t.Errorf("SafeRedirectPath(%q) = (%q, %v), want (%q, %v)",
					tt.raw, got, ok, tt.wantPath, tt.wantOK)
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	t.Parallel()

	t.Run("HTMX request sets Hx-Redirect header", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), true)

		htmx.Redirect(rec, req, "/dashboard")

		if got := rec.Header().Get("Hx-Redirect"); got != "/dashboard" {
			t.Errorf("Hx-Redirect = %q, want /dashboard", got)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("non-HTMX request issues 303", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), false)

		htmx.Redirect(rec, req, "/dashboard")

		if got := rec.Header().Get("Location"); got != "/dashboard" {
			t.Errorf("Location = %q, want /dashboard", got)
		}

		if rec.Code != http.StatusSeeOther {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusSeeOther)
		}
	})

	t.Run("unsafe path falls back to / for an HTMX request", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), true)

		htmx.Redirect(rec, req, "https://evil.com")

		if got := rec.Header().Get("Hx-Redirect"); got != "/" {
			t.Errorf("Hx-Redirect = %q, want /", got)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("unsafe path falls back to / for a browser request", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), false)

		htmx.Redirect(rec, req, "//evil.com")

		if got := rec.Header().Get("Location"); got != "/" {
			t.Errorf("Location = %q, want /", got)
		}

		if rec.Code != http.StatusSeeOther {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusSeeOther)
		}
	})

	t.Run("keeps the query string on both request kinds", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		htmx.Redirect(rec, newRedirectRequest(t.Context(), true), "/login?next=/x")

		if got := rec.Header().Get("Hx-Redirect"); got != "/login?next=/x" {
			t.Errorf("Hx-Redirect = %q, want /login?next=/x", got)
		}

		rec = httptest.NewRecorder()
		htmx.Redirect(rec, newRedirectRequest(t.Context(), false), "/login?next=/x")

		if got := rec.Header().Get("Location"); got != "/login?next=/x" {
			t.Errorf("Location = %q, want /login?next=/x", got)
		}
	})
}

func TestResponseRedirect(t *testing.T) {
	t.Parallel()

	t.Run("HTMX request gets HX-Redirect with the query string", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), true)

		htmx.NewResponse(rec, req).Redirect("/login?next=/x").Apply()

		if got := rec.Header().Get("Hx-Redirect"); got != "/login?next=/x" {
			t.Errorf("Hx-Redirect = %q, want /login?next=/x", got)
		}

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("HTMX request gets no HX-Redirect for an unsafe target", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), true)

		htmx.NewResponse(rec, req).Redirect("/../../etc/passwd").Apply()

		if got := rec.Header().Get("Hx-Redirect"); got != "" {
			t.Errorf("Hx-Redirect = %q, want it empty", got)
		}
	})

	t.Run("browser request gets a 303 with the query string", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), false)

		written := htmx.NewResponse(rec, req).Redirect("/login?next=/x").Apply()

		if !written {
			t.Error("Apply() = false, want true after the redirect was written")
		}

		if rec.Code != http.StatusSeeOther {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusSeeOther)
		}

		if got := rec.Header().Get("Location"); got != "/login?next=/x" {
			t.Errorf("Location = %q, want /login?next=/x", got)
		}
	})

	t.Run("browser request gets 400 for an unsafe target", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), false)

		written := htmx.NewResponse(rec, req).Redirect("https://evil.com").Apply()

		if !written {
			t.Error("Apply() = false, want true because the 400 was written")
		}

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("Location = %q, want it empty", got)
		}
	})

	t.Run("browser request ignores an empty target", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := newRedirectRequest(t.Context(), false)

		written := htmx.NewResponse(rec, req).Redirect("").Apply()

		if written {
			t.Error("Apply() = true, want false when no redirect target was set")
		}

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

// newRedirectRequest returns a GET request that is an HTMX request or a plain
// browser request.
func newRedirectRequest(ctx context.Context, isHTMX bool) *http.Request {
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/login", nil)
	if isHTMX {
		req.Header.Set(htmx.HeaderRequest, htmx.HeaderTrue)
	}

	return req
}
