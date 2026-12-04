package htmx_test

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"
)

// The module DAG is static -> root -> htmxtest (ADR 0002). The root stays
// free of templ, httputil and go-etag (ADR 0003). These tests parse the
// go.mod files semantically, so a mention inside a comment or a replace target
// can never false-positive, and a real require can never slip through.

const (
	rootPath     = "github.com/larsartmann/go-htmx"
	staticPath   = "github.com/larsartmann/go-htmx/static"
	htmxtestPath = "github.com/larsartmann/go-htmx/htmxtest"

	// errorFamilyPath is the one first-party module the root may require
	// besides its own static module: error classification for the error
	// contract.
	errorFamilyPath = "github.com/larsartmann/go-error-family"
)

// pathsThatMustStayOutOfTheRoot are forbidden in the root go.mod: templ would
// end the templ-free structural Renderer, httputil owns the CSRF and nonce
// middleware, and go-etag is replaced by stdlib conditional GET.
var pathsThatMustStayOutOfTheRoot = []string{
	"github.com/a-h/templ",
	"github.com/larsartmann/httputil",
	"github.com/larsartmann/go-etag",
	htmxtestPath,
}

func TestRootModuleDoesNotRequireHtmxtest(t *testing.T) {
	t.Parallel()

	assertRootRequiresNoneOf(t, []string{htmxtestPath})
}

func TestRootModuleStaysFreeOfTemplHttputilAndGoEtag(t *testing.T) {
	t.Parallel()

	assertRootRequiresNoneOf(t, pathsThatMustStayOutOfTheRoot)
}

func TestRootModuleRequiresOnlyApprovedFirstPartyModules(t *testing.T) {
	t.Parallel()

	file := parseGoMod(t, "go.mod")

	approved := map[string]bool{staticPath: true, errorFamilyPath: true}

	for _, require := range file.Require {
		if !strings.HasPrefix(require.Mod.Path, "github.com/larsartmann/") {
			continue
		}

		if !approved[require.Mod.Path] {
			t.Errorf(
				"root go.mod requires %q; the approved first-party requires are %q and %q (STACK.md)",
				require.Mod.Path,
				staticPath,
				errorFamilyPath,
			)
		}
	}
}

func TestStaticModuleRequiresNothing(t *testing.T) {
	t.Parallel()

	if requires := parseGoMod(t, "static/go.mod").Require; len(requires) != 0 {
		t.Errorf("static/go.mod must have zero requires (a leaf module); found %v", requires)
	}
}

func TestHtmxtestRequiresRoot(t *testing.T) {
	t.Parallel()

	for _, require := range parseGoMod(t, "htmxtest/go.mod").Require {
		if require.Mod.Path == rootPath {
			return
		}
	}

	t.Errorf("htmxtest/go.mod must require %q", rootPath)
}

func TestReplaceDirectivesUseRelativePaths(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"go.mod", "htmxtest/go.mod", "static/go.mod"} {
		for _, replace := range parseGoMod(t, name).Replace {
			if strings.HasPrefix(replace.New.Path, "/") {
				t.Errorf(
					"%s: replace %s => %s uses an absolute path; absolute paths break every other checkout",
					name,
					replace.Old.Path,
					replace.New.Path,
				)
			}
		}
	}
}

func assertRootRequiresNoneOf(t *testing.T, forbidden []string) {
	t.Helper()

	for _, require := range parseGoMod(t, "go.mod").Require {
		for _, path := range forbidden {
			if require.Mod.Path == path || strings.HasPrefix(require.Mod.Path, path+"/") {
				t.Errorf(
					"root go.mod requires %q; it must never do that (module boundary decision)",
					require.Mod.Path,
				)
			}
		}
	}
}

func parseGoMod(t *testing.T, name string) *modfile.File {
	t.Helper()

	content, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	file, err := modfile.Parse(name, content, nil)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}

	return file
}
