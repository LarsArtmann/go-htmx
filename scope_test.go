package htmx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-htmx"
)

func TestLoadScopeFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers map[string]string
		want    htmx.LoadScope
	}{
		{"plain browser request", nil, htmx.ScopePage},
		{
			"boosted navigation",
			map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderBoosted: htmx.HeaderTrue,
				htmx.HeaderTarget:  "rows",
			},
			htmx.ScopePage,
		},
		{
			"history restore",
			map[string]string{
				htmx.HeaderRequest:        htmx.HeaderTrue,
				htmx.HeaderHistoryRestore: htmx.HeaderTrue,
			},
			htmx.ScopePage,
		},
		{
			"partial",
			map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderTarget:  "rows",
			},
			htmx.ScopeFragment,
		},
		{
			"boosted partial",
			map[string]string{
				htmx.HeaderRequest: htmx.HeaderTrue,
				htmx.HeaderBoosted: htmx.HeaderTrue,
				htmx.HeaderTarget:  "rows",
			},
			htmx.ScopePage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			for key, value := range tt.headers {
				r.Header.Set(key, value)
			}

			if got := htmx.LoadScopeFor(r); got != tt.want {
				t.Errorf("LoadScopeFor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoadScopeString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		scope htmx.LoadScope
		want  string
	}{
		{htmx.ScopePage, "page"},
		{htmx.ScopeFragment, "fragment"},
		{htmx.LoadScope(99), "page"},
	}

	for _, tt := range tests {
		if got := tt.scope.String(); got != tt.want {
			t.Errorf("LoadScope(%d).String() = %q, want %q", tt.scope, got, tt.want)
		}
	}

	// The scope of a plain request reads as a page in logs and test output.
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	if got := htmx.LoadScopeFor(r).String(); got != "page" {
		t.Errorf("LoadScopeFor(plain request).String() = %q, want %q", got, "page")
	}
}
