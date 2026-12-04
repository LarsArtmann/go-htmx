# ROADMAP

Long-term direction and raw ideas, not yet refined into actionable tasks. Actionable work is in `TODO_LIST.md`. The numbered items come from the plan's "beyond this plan" table (section 2.4).

## Direction

One home for HTMX on the server. The first cut moved the protocol package out of the CQRS closure and added the two seams every application got wrong on its own: the render seam (no half page) and the error contract (one answer to a 4xx or 5xx). From here the value is in adoption, not in more API.

## Waves

| ID  | Wave                       | Scope                                                                                                                                  | Rough size            |
| --- | -------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| B1  | Protocol                   | 10 applications replace raw `Hx-Request` reads; 8 replace hand-written `HX-*` writes                                                   | 30 to 60 min each     |
| B2  | Runtime                    | 12 vendored and 3 CDN applications move to `ScriptHandler` and `ScriptTagVersioned`; `templ-components/layout` embeds `go-htmx/static` | 45 min each           |
| B3  | Render                     | 26 applications move to `htmx.Render` and `htmx.ErrorHandler`                                                                          | 45 to 90 min each     |
| B4  | Page head                  | `htmx-config`, CSRF header injection, script order, planned with templ-components                                                      | own plan              |
| B5  | URL list state             | one value for `href`, `hx-vals`, `hx-push-url`                                                                                         | own plan              |
| B6  | cqrs-htmx v5               | delete `htmx/` and `htmx_reexport.go`, port the render family                                                                          | own plan in that repo |
| B7  | templ-components v2        | `SwapStyle` becomes `htmx.SwapStrategy`; `wire` imports the protocol enum                                                              | with its v2 window    |
| B8  | Client error listener      | one listener, one event name, one payload, shared with the toast vocabulary                                                            | with B7               |
| B9  | Launch                     | website, demo video, a `go-htmx` skill                                                                                                 | after v0.2.0          |
| B10 | `loading-states` extension | decide whether `static` ships it                                                                                                       | a decision            |

## Raw ideas

- gomega matchers and templ component helpers in `htmxtest`.
- A fuzzing workflow for `ParseRequest`, `SafeRedirectPath` and the trigger merge.
- A `htmx-config` builder on the server side, once B4 has a shape.
- Server-sent events helpers that speak the SSE extension's event names (the transport stays in `go-sse`).
