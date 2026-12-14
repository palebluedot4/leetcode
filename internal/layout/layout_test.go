package layout

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The rules each failure cites, so that whoever reads it, maintainer or
// agent, knows where the rule lives and what to do.
const (
	ruleNaming = `AGENTS.md, "Layout and naming"`
	ruleProse  = `AGENTS.md, "What this repository deliberately does not do"`
)

var dirName = regexp.MustCompile(`^\d{4}-[a-z0-9]+(?:-[a-z0-9]+)*$`)

// problems returns the path of every directory in problems/, relative to the
// package's directory.
func problems(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join("..", "..", "problems", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("found no directory in problems/")
	}
	return dirs
}

// display returns path as a path from the repository's root.
func display(path string) string {
	return strings.TrimPrefix(filepath.ToSlash(path), "../../")
}

// TestProblemLayout guards the layout every problem shares: a directory named
// for the four-digit number and LeetCode's slug, holding solution.go,
// solution.py or both, and judge.go only where the judge provides something;
// nothing else, so no README, tests or drafts.
func TestProblemLayout(t *testing.T) {
	t.Parallel()
	allowed := map[string]bool{"solution.go": true, "solution.py": true, "judge.go": true}
	for _, dir := range problems(t) {
		name := display(dir)
		if !dirName.MatchString(filepath.Base(dir)) {
			t.Errorf("%s: want a four-digit number, -, and the slug in LeetCode's URL (%s). Rename it.", name, ruleNaming)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Error(err)
			continue
		}
		have := map[string]bool{}
		for _, e := range entries {
			// Left by tools, ignored by git.
			if e.Name() == "__pycache__" || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			have[e.Name()] = true
			if !allowed[e.Name()] {
				t.Errorf("%s/%s: a problem holds only solution.go, solution.py and judge.go (%s). Remove it.", name, e.Name(), ruleNaming)
			}
		}
		// /done commits one language at a time, and the pre-commit hook
		// checks only what the commit holds, so between the two commits a
		// problem has one solution; the list's cells say which.
		if !have["solution.go"] && !have["solution.py"] {
			t.Errorf("%s: neither solution.go nor solution.py (%s).", name, ruleNaming)
		}
	}
}

// TestGoSolutions guards what a Go solution must be to paste: package
// leetcode, which pasting drops, and no prose and no main. judge.go is never
// pasted, so it needs only the package.
func TestGoSolutions(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	for _, dir := range problems(t) {
		for _, f := range []string{"solution.go", "judge.go"} {
			path := filepath.Join(dir, f)
			if _, err := os.Stat(path); err != nil {
				continue // TestProblemLayout reports a missing solution.go.
			}
			file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				t.Errorf("%s: %v", display(path), err)
				continue
			}
			if file.Name.Name != "leetcode" {
				t.Errorf("%s: package %s; want package leetcode (%s).", display(path), file.Name.Name, ruleNaming)
			}
			if f == "judge.go" {
				continue
			}
			for _, c := range file.Comments {
				t.Errorf("%s:%d: a comment; solutions carry no prose (%s). Remove it.", display(path), fset.Position(c.Pos()).Line, ruleProse)
			}
			for _, d := range file.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
					t.Errorf("%s:%d: func main; LeetCode calls the entry function itself (%s). Remove it.", display(path), fset.Position(fn.Pos()).Line, ruleProse)
				}
			}
		}
	}
}

// pyCheck prints a line for each comment, docstring and __main__ guard in
// the files named as its arguments. It runs isolated (-I), so nothing in a
// problem's directory can shadow the modules it imports.
const pyCheck = `
import ast, sys, tokenize
for path in sys.argv[1:]:
    with open(path, "rb") as f:
        for tok in tokenize.tokenize(f.readline):
            if tok.type == tokenize.COMMENT:
                print(f"{path}:{tok.start[0]}: a comment")
    tree = ast.parse(open(path, encoding="utf-8").read(), path)
    for node in ast.walk(tree):
        if isinstance(node, (ast.Module, ast.ClassDef, ast.FunctionDef, ast.AsyncFunctionDef)) and ast.get_docstring(node, clean=False) is not None:
            print(f"{path}:{node.body[0].lineno}: a docstring")
        if isinstance(node, ast.If) and "__name__" in ast.unparse(node.test):
            print(f"{path}:{node.lineno}: an if __name__ guard")
`

// TestPythonSolutions guards what a Python solution must not hold: comments,
// docstrings, or an if __name__ == "__main__" guard.
func TestPythonSolutions(t *testing.T) {
	t.Parallel()
	var paths []string
	for _, dir := range problems(t) {
		if path := filepath.Join(dir, "solution.py"); fileExists(path) {
			paths = append(paths, path)
		}
	}
	cmd := exec.CommandContext(t.Context(), "python3", append([]string{"-I", "-c", pyCheck}, paths...)...)
	out, err := cmd.Output()
	if err != nil {
		var stderr string
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = string(exit.Stderr)
		}
		t.Fatalf("python3 checking %d solutions: %v\n%s", len(paths), err, stderr)
	}
	for line := range strings.Lines(string(out)) {
		t.Errorf("%s; solutions carry no prose, tests or main (%s). Remove it.", display(strings.TrimSpace(line)), ruleProse)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
