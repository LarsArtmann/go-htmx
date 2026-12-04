package htmx_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestHTMX runs the htmx package's Ginkgo suite. It lives in the external
// test package on purpose: the package is exercised through its public
// surface, the same way consumers use it.
func TestHTMX(t *testing.T) {
	t.Parallel()
	RegisterFailHandler(Fail)
	RunSpecs(t, "HTMX Suite")
}
