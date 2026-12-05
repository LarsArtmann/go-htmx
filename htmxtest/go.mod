module github.com/larsartmann/go-htmx/htmxtest

go 1.27

require (
	github.com/larsartmann/go-error-family v0.12.0
	github.com/larsartmann/go-htmx v0.1.0
)

require github.com/larsartmann/go-htmx/static v0.1.0 // indirect

replace github.com/larsartmann/go-htmx => ..

replace github.com/larsartmann/go-htmx/static => ../static
