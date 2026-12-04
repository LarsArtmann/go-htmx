package htmx

import "net/http"

// LoadScope says whether a request renders a full page or a fragment, so a
// handler can decide which data it has to load.
type LoadScope int

const (
	// ScopePage is a full-page render: load everything, including the
	// page-only data.
	ScopePage LoadScope = iota
	// ScopeFragment is a region or out-of-band render: page-only data is
	// skipped.
	ScopeFragment
)

// String names the scope for logs and test failure messages.
func (s LoadScope) String() string {
	if s == ScopeFragment {
		return "fragment"
	}

	return "page"
}

// LoadScopeFor derives the load scope from the request, using the same rule
// the render seam applies to pick a shape:
//
//   - a boosted navigation or a history restore is a page;
//   - a targeted HTMX request is a fragment;
//   - everything else is a page.
//
// The scope is the page-or-fragment half of the decision only; which fragment
// renders is up to the handler.
func LoadScopeFor(r *http.Request) LoadScope {
	if IsBoosted(r) || IsHistoryRestore(r) {
		return ScopePage
	}

	if RenderPartial(r) {
		return ScopeFragment
	}

	return ScopePage
}
