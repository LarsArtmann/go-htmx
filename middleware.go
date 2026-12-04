package htmx

import "net/http"

// Middleware parses HTMX request headers once and stores them in context.
// Apply this once to your router so downstream handlers can use
// FromContext, RenderPartial, and the accessor functions without
// repeated header parsing.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := ParseRequest(r)
		r = r.WithContext(WithRequest(r.Context(), h))
		next.ServeHTTP(w, r)
	})
}
