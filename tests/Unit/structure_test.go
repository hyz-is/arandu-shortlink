package unit_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestTheModelsGoThroughTheGeneratedQueries keeps one way to the rows: the
// query aru model:build writes, held by the Service, with no Repository beside
// it.
func TestTheModelsGoThroughTheGeneratedQueries(t *testing.T) {
	root := packageRoot(t)
	for _, entity := range []string{"Link"} {
		body, err := os.ReadFile(filepath.Join(root, entity+"Query.go"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), "func "+entity+"s(db model.DB) *"+entity+"Query") {
			t.Errorf("%sQuery.go is not the generated query", entity)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "repository.go")); err == nil {
		t.Error("repository.go exists; the generated queries are the one way to the rows")
	}
}

// TestTheGuidesTeachTheWiring keeps the README and the skill an application
// receives naming the steps an installer cannot skip.
func TestTheGuidesTeachTheWiring(t *testing.T) {
	root := packageRoot(t)
	for _, guide := range []string{"README.md", ".agents/skills/shortlink-package/SKILL.md"} {
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(guide)))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"shortlink.New(", "aru migrate", "shortlink.ActionIssue", "shortlink.ActionRetire", "Locate", "Middleware"} {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s does not teach %q", guide, want)
			}
		}
	}
}

// receiverType is the name of the type a method belongs to, and empty for a
// function.
func receiverType(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return ""
	}
	expression := function.Recv.List[0].Type
	if star, ok := expression.(*ast.StarExpr); ok {
		expression = star.X
	}
	return selectorName(expression)
}

func packageRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("finding package root")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// parsedGoFile is a file of the package and what the parser read in it.
type parsedGoFile struct {
	path string
	file *ast.File
}

// productionGoFiles parses every Go file the package ships, tests left out.
func productionGoFiles(t *testing.T, root string) []parsedGoFile {
	t.Helper()

	files := []parsedGoFile{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "testdata") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") || strings.HasSuffix(entry.Name(), ".kyse.go") {
			return nil
		}

		// The comments are kept because a build constraint is one, and a file
		// the compiler never reads is not part of what this package does.
		// buildable, in audit_test.go, is what asks.
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, parsedGoFile{path: filepath.ToSlash(relative), file: file})
		return nil
	})
	if err != nil {
		t.Fatalf("reading production Go files: %v", err)
	}
	return files
}
