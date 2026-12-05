//go:build docspec

package htmx_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestDocspec type-checks every Go block of README.md against the real
// packages, so a snippet that stops compiling fails CI instead of misleading
// a reader. It runs only with the docspec tag:
//
//	go test -tags docspec -run TestDocspec -count=1 ./...
//
// Each block is checked the way a reader meets it. A block of declarations
// becomes a file of a small package; a block of statements becomes the body
// of a function that receives a *testing.T, so a test-kit block can use t.
// The blocks and the prelude, which stands in for the application's own code,
// are checked together, so a later block may use what an earlier one
// declared. go/packages loads the real packages the blocks import, and they
// serve as the importer of the check. Run the test in workspace mode, because
// the root module does not require the test kit and go.work resolves it.
func TestDocspec(t *testing.T) {
	t.Parallel()

	blocks := readmeGoBlocks(t)
	if len(blocks) == 0 {
		t.Fatal("README.md has no fenced go block")
	}

	snippets := make([]snippet, 0, len(blocks))
	for _, block := range blocks {
		snippets = append(snippets, newSnippet(len(snippets)+1, block))
	}

	imported := loadRealPackages(t)

	// A pass reports "undefined: htmx" for a qualifier a block uses but its
	// file does not import yet; each pass imports what the pass before found.
	for range len(snippetImports) + 1 {
		found := typeCheck(t, imported, sources(prelude, snippets))

		added := false

		for _, err := range found {
			if importQualifier(snippets, err) {
				added = true
			}
		}

		if added {
			continue
		}

		for _, err := range found {
			t.Errorf(
				"README go block does not type-check: %s: %s",
				err.Fset.Position(err.Pos),
				err.Msg,
			)
		}

		if t.Failed() {
			for name, source := range sources(prelude, snippets) {
				t.Logf("%s:\n%s", name, source)
			}
		}

		return
	}

	t.Fatal("the imports of the README blocks did not settle")
}

// snippetImports maps every package qualifier a README block may use to its
// import path.
var snippetImports = map[string]string{
	"http":     "net/http",
	"htmx":     "github.com/larsartmann/go-htmx",
	"htmxtest": "github.com/larsartmann/go-htmx/htmxtest",
}

// prelude stands in for the application's own code the README blocks name:
// the error page of the app and the two views of the items handler.
const prelude = `package readme

import (
	"net/http"

	"github.com/larsartmann/go-htmx"
)

type appConfig struct{}

func (appConfig) ErrorPage(http.ResponseWriter, *http.Request, error) {}

var app appConfig

func ItemsPage(*http.Request) htmx.Renderer { return nil }

func ItemsList(*http.Request) htmx.Renderer { return nil }
`

// errPackageNotLoaded is the error of an import path that was not loaded.
var errPackageNotLoaded = errors.New("no package was loaded for the import path")

// realPackages holds the standard-library and repository packages a README
// block may import, by import path. It is the importer of the type check.
type realPackages map[string]*types.Package

func (loaded realPackages) Import(path string) (*types.Package, error) {
	if pkg, ok := loaded[path]; ok {
		return pkg, nil
	}

	return nil, fmt.Errorf("%w: %s", errPackageNotLoaded, path)
}

// loadRealPackages loads every path of snippetImports and testing, which a
// block of statements receives. go/packages is used because it is the
// module-aware loader: go/importer searches for export data the GOPATH way
// and cannot see a package of a module.
func loadRealPackages(t *testing.T) realPackages {
	t.Helper()

	config := &packages.Config{Mode: packages.NeedName | packages.NeedTypes}

	paths := append([]string{"testing"}, slices.Sorted(maps.Values(snippetImports))...)

	loaded, err := packages.Load(config, paths...)
	if err != nil {
		t.Fatalf("load %s: %v", strings.Join(paths, ", "), err)
	}

	byPath := make(realPackages, len(loaded))
	for _, pkg := range loaded {
		for _, err := range pkg.Errors {
			t.Errorf("load %s: %v", pkg.PkgPath, err)
		}

		byPath[pkg.PkgPath] = pkg.Types
	}

	if t.Failed() {
		t.FailNow()
	}

	return byPath
}

type snippet struct {
	name    string
	body    string
	wrapped bool
	imports map[string]string
}

func newSnippet(number int, body string) snippet {
	wrapped := !declarationsOnly(body)

	imports := map[string]string{}
	if wrapped {
		imports["testing"] = "testing"
	}

	return snippet{
		name:    "snippet" + strconv.Itoa(number) + ".go",
		body:    body,
		wrapped: wrapped,
		imports: imports,
	}
}

func (s snippet) source() string {
	var out strings.Builder

	out.WriteString("package readme\n\nimport (\n")

	for _, qualifier := range slices.Sorted(maps.Keys(s.imports)) {
		out.WriteString("\t" + qualifier + " " + strconv.Quote(s.imports[qualifier]) + "\n")
	}

	out.WriteString(")\n\n")

	if s.wrapped {
		out.WriteString("func " + s.name[:len(s.name)-len(".go")] + "(t *testing.T) {\n")
	}

	out.WriteString(s.body)

	if s.wrapped {
		out.WriteString("\n}\n")
	}

	return out.String()
}

// declarationsOnly reports whether the block parses at package level.
func declarationsOnly(body string) bool {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, "snippet.go", "package readme\n\n"+body, 0)

	return err == nil
}

func sources(head string, snippets []snippet) map[string]string {
	out := map[string]string{"prelude.go": head}
	for _, s := range snippets {
		out[s.name] = s.source()
	}

	return out
}

// importQualifier adds the import a type error asks for and reports whether
// it did. Only a known qualifier of the file the error points at is added.
func importQualifier(snippets []snippet, err types.Error) bool {
	qualifier, ok := strings.CutPrefix(err.Msg, "undefined: ")
	if !ok {
		return false
	}

	file := err.Fset.Position(err.Pos).Filename

	for index := range snippets {
		if snippets[index].name != file {
			continue
		}

		path, known := snippetImports[qualifier]
		if _, present := snippets[index].imports[qualifier]; known && !present {
			snippets[index].imports[qualifier] = path

			return true
		}
	}

	return false
}

// typeCheck checks the package built from sources, importing the real
// packages, and returns every type error, so the caller can act on them.
func typeCheck(t *testing.T, imported realPackages, sources map[string]string) []types.Error {
	t.Helper()

	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(sources))

	for _, name := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, name, sources[name], 0)
		if err != nil {
			t.Fatalf("%s does not parse: %v\n%s", name, err, sources[name])
		}

		files = append(files, file)
	}

	var found []types.Error

	conf := types.Config{
		Importer: imported,
		Error: func(err error) {
			if typeErr, ok := errors.AsType[types.Error](err); ok {
				found = append(found, typeErr)
			}
		},
	}

	_, _ = conf.Check("readme", fset, files, nil)

	return found
}

// readmeGoBlocks returns the code of every fenced block tagged go in
// README.md, in order.
func readmeGoBlocks(t *testing.T) []string {
	t.Helper()

	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}

	lines := strings.Split(string(raw), "\n")

	var blocks []string

	for first := 0; first < len(lines); {
		if strings.TrimSpace(lines[first]) != "```go" {
			first++

			continue
		}

		last := first + 1
		for last < len(lines) && !isFenceEnd(lines[last]) {
			last++
		}

		blocks = append(blocks, strings.Join(lines[first+1:last], "\n"))
		first = last + 1
	}

	return blocks
}

// isFenceEnd reports whether the line closes a fenced block.
func isFenceEnd(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "```")
}
