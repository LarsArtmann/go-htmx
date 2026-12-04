# htmxtest

The test kit for HTTP handlers built on [`go-htmx`](https://github.com/LarsArtmann/go-htmx). It builds the requests an HTMX browser sends and asserts the headers it reads, so a handler test states the behaviour and not the header spelling.

```bash
go get github.com/larsartmann/go-htmx/htmxtest
```

## Example

```go
func TestItemsSaves(t *testing.T) {
	handler := htmx.Middleware(http.HandlerFunc(items))

	browser := htmxtest.Serve(t, handler, htmxtest.PageRequest())
	htmxtest.AssertBody(t, browser, "<html><body>full page</body></html>")

	fragment := htmxtest.Serve(t, handler, htmxtest.Request(
		htmxtest.WithMethod(http.MethodPost),
		htmxtest.WithTarget("#items"),
		htmxtest.WithTriggerName("save"),
	))
	htmxtest.AssertBody(t, fragment, "<ul id=\"items\"></ul>")
	htmxtest.AssertTrigger(t, fragment, "itemsLoaded")
	htmxtest.AssertNoScripts(t, fragment)
}
```

The end-to-end test of this package (`e2e_test.go`) exercises a handler built from `htmx.Render`, `htmx.ErrorHandler` and `htmx.NewResponse` only through the kit.

## API

| Function                                              | Does                                                                              |
| ----------------------------------------------------- | --------------------------------------------------------------------------------- |
| `Request(opts...)`                                    | An HTMX request (`Hx-Request: true`), which the library treats as a fragment load |
| `PageRequest(opts...)`                                | A browser request without HTMX headers                                            |
| `WithMethod`, `WithHeader`                            | Method and any header                                                             |
| `WithTarget`, `WithTrigger`, `WithTriggerName`        | The `Hx-Target`, `Hx-Trigger`, `Hx-Trigger-Name` headers                          |
| `WithBoosted`, `WithHistoryRestore`                   | Mark the request as a page load                                                   |
| `WithCurrentURL`, `WithPrompt`                        | `Hx-Current-Url`, `Hx-Prompt`                                                     |
| `Serve(t, h, r)`                                      | Run the handler, return the recorder                                              |
| `Record(h, r)`                                        | Same without a test, for examples and helpers                                     |
| `StringRenderer(s)`                                   | An `htmx.Renderer` that writes `s`                                                |
| `FailingRenderer{Partial, Err}`                       | Writes `Partial`, then fails                                                      |
| `Render(r)`                                           | Run a renderer, return its output                                                 |
| `MustRender(t, r)`                                    | Same, fails the test on error                                                     |
| `TriggerNames(header)`                                | Event names of an `Hx-Trigger` value                                              |
| `HasTrigger(header, event)`                           | Whether the header names the event                                                |
| `TriggerDetail(header, event, &v)`                    | Decode one event's detail                                                         |
| `HasOOB(body, id)`, `HasScript(body)`                 | Body inspection                                                                   |
| `AssertStatus`, `AssertBody`, `AssertHeader`          | The basics                                                                        |
| `AssertTrigger`, `AssertTriggerIn`, `AssertNoTrigger` | Triggers, by header                                                               |
| `AssertRedirect`, `AssertNoRedirect`                  | `Hx-Redirect` or `Location`                                                       |
| `AssertRefresh`, `AssertNoRefresh`                    | `Hx-Refresh`                                                                      |
| `AssertRetarget`                                      | `Hx-Retarget`                                                                     |
| `AssertOOB`, `AssertNoScripts`                        | Body shape                                                                        |
| `AssertScope(t, r, want)`                             | What `htmx.LoadScopeFor` answers for a request                                    |

## License

MIT, like the repository.
