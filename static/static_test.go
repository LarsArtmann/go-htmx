package static_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/larsartmann/go-htmx/static"
)

// The sha pins are the single place the expected hashes live, recorded from
// the upstream npm dist artifacts at the CDN URLs named in
// docs/static-js.md; when bumping a bundle, recompute and update the pin in
// the same change.
func TestEmbeddedBundles_MatchPinnedSHA256(t *testing.T) {
	t.Parallel()

	pins := []struct {
		name   string
		body   []byte
		url    string
		sha    string
		marker string
	}{
		{
			name:   "htmx 2 runtime",
			body:   static.HTMX(),
			url:    "https://unpkg.com/htmx.org@" + static.HTMXVersion + "/dist/htmx.min.js",
			sha:    "d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717",
			marker: `version:"` + static.HTMXVersion + `"`,
		},
		{
			name:   "htmx 4 runtime",
			body:   static.HTMX4(),
			url:    "https://unpkg.com/htmx.org@" + static.HTMX4Version + "/dist/htmx.min.js",
			sha:    "a0abb04f2f45a1f89d1d4844023245537e5e6014c87b144553e0607b4cc32130",
			marker: `this.version="` + static.HTMX4Version + `"`,
		},
		{
			name: "sse extension",
			body: static.SSEExtension(),
			url:  "https://unpkg.com/htmx-ext-sse@" + static.SSEVersion + "/dist/sse.min.js",
			sha:  "98a46496de0c3605fbffdce9167ba427bdd9553184f83f149c261891a92c0136",
			// The extension bundles carry no in-file version string; the
			// identity marker plus the pin (recorded from the versioned
			// unpkg dist URL) is their version binding.
			marker: `htmx.defineExtension("sse"`,
		},
		{
			name:   "idiomorph extension",
			body:   static.IdiomorphExtension(),
			url:    "https://unpkg.com/idiomorph@" + static.IdiomorphVersion + "/dist/idiomorph-ext.min.js",
			sha:    "5811b9a7eda14878b7dab4378bf60432e1bb6f11fcfb970cc26540642650181e",
			marker: "var Idiomorph=function()",
		},
	}

	for _, pin := range pins {
		t.Run(pin.name, func(t *testing.T) {
			t.Parallel()

			if len(pin.body) == 0 {
				t.Fatalf("embedded %s is empty; the bundle is missing", pin.name)
			}

			sum := sha256.Sum256(pin.body)

			got := hex.EncodeToString(sum[:])
			if got != pin.sha {
				t.Fatalf(
					"embedded %s drifted:\n  got sha256 %s (%d bytes)\n  pin sha256 %s\n  expected source: %s\n"+
						"Re-vendor the intended bytes (pristine, never formatted) and update the pin in the same change.",
					pin.name,
					got,
					len(pin.body),
					pin.sha,
					pin.url,
				)
			}

			if !bytes.Contains(pin.body, []byte(pin.marker)) {
				t.Errorf(
					"embedded %s does not carry the marker %q; it may not be the bundle the pin was recorded from",
					pin.name,
					pin.marker,
				)
			}
		})
	}
}

// TestAccessors_StableAcrossCalls guards the shared-slice contract: every
// accessor hands out the embedded value itself, so callers observe identical
// content (and the same backing array) on repeated calls.
func TestAccessors_StableAcrossCalls(t *testing.T) {
	t.Parallel()

	accessors := []struct {
		name string
		body func() []byte
	}{
		{"HTMX", static.HTMX},
		{"HTMX4", static.HTMX4},
		{"SSEExtension", static.SSEExtension},
		{"IdiomorphExtension", static.IdiomorphExtension},
	}

	for _, tc := range accessors {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			first, second := tc.body(), tc.body()

			if len(first) == 0 {
				t.Fatal("accessor returned an empty slice; the embedded bundle is missing")
			}

			if !bytes.Equal(first, second) {
				t.Error("accessor returned different content across calls")
			}

			if &first[0] != &second[0] {
				t.Error("accessor returned copies rather than the shared embedded value")
			}
		})
	}
}
