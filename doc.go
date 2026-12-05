// Package htmx is the HTMX vocabulary for Go servers: request facts, the
// response builder, the render seam, the error contract and the embedded
// runtime, in one module with no framework behind it.
//
// The package is the cqrs-htmx protocol package moved to its own module, so
// an application can use HTMX without the CQRS dependency closure. Names are
// kept wherever the move allowed it; an import-path change is the common
// migration.
//
// # Request facts
//
// [Middleware] parses the HX-* request headers once per request and stores
// the result in the context; [FromContext] reads it back, and the
// header-reading functions ([IsRequest], [Target], [Trigger], [Prompt], ...)
// work with or without the middleware. [LoadScopeFor] says whether the
// request needs a full page ([ScopePage]) or a fragment ([ScopeFragment]).
// [MethodOverrideMiddleware] turns the QUERY fallback POST into the method
// the handler was written for.
//
// # Responses
//
// [NewResponse] starts a fluent builder for the HX-* response headers:
// triggers with JSON detail, push and replace URL, retarget, reswap, the
// notify levels. [Redirect], [Response.Redirect] and [Response.Location] go
// through [SafeRedirectPath], the one redirect guard of the library: a
// same-origin path, query string kept, backslash and scheme rejected.
//
// # Rendering
//
// [Render] writes exactly one of two renderers: the fragment when the load
// scope is a fragment, the page otherwise (a boosted navigation and a history
// restore get the page). The chosen renderer writes into a buffer first, so a
// failed render never sends half a page: [Render] then writes nothing at all,
// not a header and not a status, and returns the error with the code
// [CodeRenderFailed] for the caller to answer, usually with [ErrorHandler].
// [WithStatus] overrides the 200 of the success path. [OOB] and [OOBHTML]
// wrap a fragment in an out-of-band envelope. Every templ component satisfies
// [Renderer].
//
// # The error contract
//
// [ErrorHandler] turns an error into the response the client can act on: an
// HTMX request with an auth error is redirected to the login page, any other
// HTMX request gets a 200 with a flash retarget and the detail text as body
// ([SafeDetail] unless [ErrorConfig] names a Detail function), and a browser
// gets the app's own error page or a plain status response with that text.
// Before it answers, it removes every Hx-* response header set earlier, so a
// trigger or a URL change never rides an error answer. [ErrorStatus] maps the
// error to its status, [Refresh] asks for a reload.
//
// # The runtime
//
// [ScriptHandler] serves the embedded htmx 2 runtime, [ScriptHandler4] htmx 4,
// [ExtensionHandler] and [ExtensionsHandler] the SSE and idiomorph
// extensions, each with a content-hash ETag and 24 hours of cache.
// [ScriptTagVersioned] and [ScriptTagVersioned4] are the script tags to mount
// them with: the version in the
// URL makes every release a new cache key. [ServeAsset] gives any
// pre-loaded asset the same headers.
//
// # Modules
//
// The repository holds three modules: static (the vendored JavaScript and its
// version constants, no dependencies), this root (static and go-error-family
// at run time, ginkgo, x/mod and x/tools for tests only) and htmxtest (a test
// kit for handlers built on this package). The
// root never requires templ, httputil or go-etag; a test enforces it.
package htmx
