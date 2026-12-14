package harness

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// formatProject is a scratch project for .claude/hooks/format.sh, with the
// repository's Makefile, which pins golangci-lint, and recorders for every
// formatter: golangci-lint, Prettier and markdownlint at the paths the hook
// runs them from, and uv on PATH.
type formatProject struct {
	dir string
	// golangci is the name of the pinned golangci-lint binary.
	golangci string
	bin      string
	log      string
}

func newFormatProject(t *testing.T) formatProject {
	t.Helper()
	root := t.TempDir()
	p := formatProject{
		dir: filepath.Join(root, "project"),
		bin: filepath.Join(root, "bin"),
		log: filepath.Join(root, "log"),
	}
	makefile, err := os.ReadFile(repoPath(t, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(p.dir, "Makefile"), string(makefile), 0o600)

	// Where golangci-lint lives is make's to say; the hook reads it without
	// running make, and must agree.
	cmd := exec.CommandContext(t.Context(), "make", "--no-print-directory", "-s", "print-GOLANGCI_LINT")
	cmd.Dir = p.dir
	cmd.Env = environ(t)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("make print-GOLANGCI_LINT: %v", err)
	}
	golangci := strings.TrimSpace(string(out))
	p.golangci = filepath.Base(golangci)

	for _, fake := range []string{
		filepath.Join(p.dir, golangci),
		filepath.Join(p.dir, "node_modules", ".bin", "prettier"),
		filepath.Join(p.dir, "node_modules", ".bin", "markdownlint-cli2"),
		filepath.Join(p.bin, "uv"),
	} {
		writeFile(t, fake, recorder, 0o700)
	}
	return p
}

// run runs the hook as Claude Code does, with input on its standard input
// and extra in its environment, and returns the hook's result and the
// formatters it ran, one line each, in order.
func (p formatProject) run(t *testing.T, input string, extra ...string) (result, []string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), repoPath(t, ".claude/hooks/format.sh"))
	cmd.Stdin = strings.NewReader(input)
	cmd.Env = environ(t, append([]string{
		pathWith(p.bin),
		"CLAUDE_PROJECT_DIR=" + p.dir,
		"FAKE_LOG=" + p.log,
	}, extra...)...)
	r := runScript(t, cmd)
	return r, readLines(t, p.log)
}

// hookInput returns what Claude Code gives the hook on its standard input
// after Write wrote the file at path.
func hookInput(path string) string {
	// A map of strings always marshals.
	b, _ := json.Marshal(map[string]any{"tool_name": "Write", "tool_input": map[string]string{"file_path": path}})
	return string(b)
}

// TestFormatHookRunsTheFormatter guards the dispatch on the edited file's
// name: each kind of file reaches its formatters with the hook's flags, and
// only the edited file is formatted.
func TestFormatHookRunsTheFormatter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		file string
		want []string
	}{
		{"go", "problems/0001-two-sum/solution.go", []string{
			"{golangci} fmt --no-config --enable gofumpt {file}",
		}},
		{"python", "problems/0001-two-sum/solution.py", []string{
			"uv run --frozen ruff check --fix-only --unfixable F401 --quiet {file}",
			"uv run --frozen ruff format --quiet {file}",
		}},
		{"shell", ".claude/hooks/format.sh", []string{"uv run --frozen shfmt -w {file}"}},
		{"git-hook", ".githooks/pre-commit", []string{"uv run --frozen shfmt -w {file}"}},
		{"markdown", "lists/neetcode-250.md", []string{
			"prettier --write --log-level warn {file}",
			"markdownlint-cli2 --no-globs --fix {file}",
		}},
		{"yml", ".golangci.yml", []string{"prettier --write --log-level warn --ignore-unknown {file}"}},
		{"yaml", "pnpm-workspace.yaml", []string{"prettier --write --log-level warn --ignore-unknown {file}"}},
		{"json", "package.json", []string{"prettier --write --log-level warn --ignore-unknown {file}"}},
		{"jsonc", ".claude/skills/.markdownlint.jsonc", []string{"prettier --write --log-level warn --ignore-unknown {file}"}},
		{"other", "LICENSE", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newFormatProject(t)
			file := filepath.Join(p.dir, tt.file)
			writeFile(t, file, "", 0o600)
			r, got := p.run(t, hookInput(file))
			var want []string
			for _, w := range tt.want {
				want = append(want, strings.NewReplacer("{golangci}", p.golangci, "{file}", file).Replace(w))
			}
			if r.status != 0 || !slices.Equal(got, want) {
				t.Errorf("format.sh(%s) = exit %d, ran %q; want exit 0, ran %q", tt.file, r.status, got, want)
			}
		})
	}
}

// TestFormatHookLeavesFilesAlone guards what the hook must not touch: the
// eval fixtures /polish is meant to fix; files outside the project, which
// are not the repository's to format, whether named outright or reached by
// climbing out with ".." or through a symbolic link; and edits that left no
// file.
func TestFormatHookLeavesFilesAlone(t *testing.T) {
	t.Parallel()
	const fixture = "/.claude/skills/polish/evals/c/files/problems/0001-two-sum/solution.go"
	// {project} is replaced by the project's directory, and {root} by the
	// directory it sits in, beside outside/.
	tests := []struct {
		name  string
		input string
	}{
		{"eval-fixture", hookInput("{project}" + fixture)},
		{"outside", hookInput("{root}/outside/solution.go")},
		{"climbs-out", hookInput("{project}/../outside/solution.go")},
		{"links-out", hookInput("{project}/linked/solution.go")},
		{"missing", hookInput("{project}/gone.go")},
		{"directory", hookInput("{project}/problems")},
		{"no-file-path", `{"tool_name":"Write","tool_input":{}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newFormatProject(t)
			root := filepath.Dir(p.dir)
			writeFile(t, p.dir+fixture, "", 0o600)
			writeFile(t, filepath.Join(root, "outside", "solution.go"), "", 0o600)
			writeFile(t, filepath.Join(p.dir, "problems", "0001-two-sum", "solution.go"), "", 0o600)
			if err := os.Symlink(filepath.Join(root, "outside"), filepath.Join(p.dir, "linked")); err != nil {
				t.Fatal(err)
			}
			input := strings.NewReplacer("{project}", p.dir, "{root}", root).Replace(tt.input)
			r, got := p.run(t, input)
			if r.status != 0 || got != nil {
				t.Errorf("format.sh(%s) = exit %d, ran %q; want exit 0, ran nothing", input, r.status, got)
			}
		})
	}
}

// TestFormatHookReportsProblems guards the exit status Claude Code shows
// Claude, 2, and what it is shown: input the hook cannot read, a formatter
// that could not fix the file, with the formatter's own output, or a
// formatter that is not installed.
func TestFormatHookReportsProblems(t *testing.T) {
	t.Parallel()
	t.Run("unreadable-input", func(t *testing.T) {
		t.Parallel()
		p := newFormatProject(t)
		const input = `{"tool_name":"Write",`
		r, got := p.run(t, input)
		const want = "cannot read its input"
		if r.status != 2 || !strings.Contains(r.stderr, want) || got != nil {
			t.Errorf("format.sh(%s) = exit %d, %q, ran %q; want exit 2 with %q, ran nothing", input, r.status, r.stderr, got, want)
		}
	})
	t.Run("formatter-fails", func(t *testing.T) {
		t.Parallel()
		p := newFormatProject(t)
		file := filepath.Join(p.dir, "solution.py")
		writeFile(t, file, "", 0o600)
		const output = "solution.py:1:1: invalid-syntax"
		r, _ := p.run(t, hookInput(file), "FAKE_STATUS=1", "FAKE_OUTPUT="+output)
		if r.status != 2 {
			t.Errorf("format.sh(%s) with a failing formatter = exit %d, %q; want exit 2", file, r.status, r.stderr)
		}
		for _, want := range []string{"reported problems in " + file, output} {
			if !strings.Contains(r.stderr, want) {
				t.Errorf("format.sh(%s) with a failing formatter = %q; want %q in it", file, r.stderr, want)
			}
		}
	})
	t.Run("not-installed", func(t *testing.T) {
		t.Parallel()
		p := newFormatProject(t)
		if err := os.Remove(filepath.Join(p.dir, "node_modules", ".bin", "prettier")); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(p.dir, "README.md")
		writeFile(t, file, "", 0o600)
		r, got := p.run(t, hookInput(file))
		const want = "node_modules/.bin/prettier is not installed"
		if r.status != 2 || !strings.Contains(r.stderr, want) || got != nil {
			t.Errorf("format.sh(%s) without Prettier = exit %d, %q, ran %q; want exit 2 with %q, ran nothing", file, r.status, r.stderr, got, want)
		}
	})
}
