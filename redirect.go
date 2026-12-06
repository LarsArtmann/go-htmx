package htmx

import (
	"net/http"
	"net/url"
	"strings"
)

// Redirect issues an HTMX-aware redirect: HX-Redirect for HTMX requests
// (so the browser replaces the page without a full navigation round-trip), or
// a standard 303 See Other for normal navigation. The path is checked with
// [SafeRedirectPath]; an unsafe target falls back to "/".
func Redirect(responseWriter http.ResponseWriter, r *http.Request, path string) {
	target, safe := SafeRedirectPath(path)
	if !safe {
		target = "/"
	}

	if IsRequest(r) {
		responseWriter.Header().Set(HeaderRedirect, target)
		responseWriter.WriteHeader(http.StatusOK)

		return
	}

	http.Redirect(responseWriter, r, target, http.StatusSeeOther)
}

// SafeRedirectPath reports whether raw is a safe same-origin redirect target
// and returns the path to redirect to.
//
// It returns (raw, true), the input unchanged with its query string and
// fragment intact, when all of these hold: raw is non-empty and starts with
// "/" but not with "//"; raw contains no backslash anywhere; [url.Parse]
// succeeds; the parsed scheme, host and opaque parts are all empty; and the
// parsed path does not escape the root (".." segments that go above the root
// are rejected, in-path normalisations like "/a/../b" are allowed).
// Otherwise it returns ("", false).
//
// Backslashes are rejected everywhere because WHATWG URL parsing treats "\"
// as "/" in special schemes, so "/\evil.com" or "/a/\evil.com" would lead the
// browser off-site. The returned value is the input itself, so the query
// string survives (the predecessor of this guard returned only the cleaned
// path and silently dropped it).
func SafeRedirectPath(raw string) (string, bool) {
	// A second leading slash or backslash makes the target scheme-relative:
	// browsers skip any run of slashes, so "///evil.com" leaves the origin
	// while url.Parse still reports an empty host.
	if raw == "" || raw[0] != '/' || strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, `/\`) {
		return "", false
	}

	if strings.Contains(raw, `\`) {
		return "", false
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false
	}

	if parsed.Scheme != "" || parsed.Host != "" || parsed.Opaque != "" {
		return "", false
	}

	if pathEscapesRoot(parsed.Path) {
		return "", false
	}

	return raw, true
}

// pathEscapesRoot checks whether a URL path contains ".." segments that would
// escape above the root. Legitimate normalizations like "/a/../b" are allowed,
// but "/../../etc/passwd" is rejected.
func pathEscapesRoot(p string) bool {
	depth := 0

	for i := 0; i < len(p); {
		if p[i] != '/' {
			end := i + 1
			for end < len(p) && p[end] != '/' {
				end++
			}

			seg := p[i:end]
			switch seg {
			case "..":
				depth--
			case ".", "":
			default:
				depth++
			}

			if depth < 0 {
				return true
			}

			i = end
		} else {
			i++
		}
	}

	return false
}
