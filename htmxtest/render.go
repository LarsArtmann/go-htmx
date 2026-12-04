package htmxtest

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/larsartmann/go-htmx"
)

// StringRenderer is an htmx.Renderer that writes a fixed string, for tests
// that need a page or a fragment without a template engine.
type StringRenderer string

// Render writes the string.
func (s StringRenderer) Render(_ context.Context, responseWriter io.Writer) error {
	_, err := io.WriteString(responseWriter, string(s))
	if err != nil {
		return fmt.Errorf("htmxtest: write failed: %w", err)
	}

	return nil
}

// FailingRenderer is an htmx.Renderer that writes part of its output and
// then fails, the shape of a template that breaks half way through.
type FailingRenderer struct {
	// Partial is written before the failure.
	Partial string
	// Err is returned after Partial was written.
	Err error
}

// Render writes Partial, then returns Err.
func (f FailingRenderer) Render(_ context.Context, responseWriter io.Writer) error {
	_, _ = io.WriteString(responseWriter, f.Partial)

	return f.Err
}

// Render runs the renderer and returns its output.
func Render(r htmx.Renderer) (string, error) {
	var buf bytes.Buffer
	if err := r.Render(context.Background(), &buf); err != nil {
		return "", fmt.Errorf("htmxtest: render failed: %w", err)
	}

	return buf.String(), nil
}
