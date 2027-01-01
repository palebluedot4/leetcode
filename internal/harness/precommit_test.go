package harness

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fakeMake stands in for make. It records how it was run and the files that
// git names in the directory it was pointed at, the snapshot, as the checks
// ask for them, and copies the snapshot before the hook removes it.
const fakeMake = `#!/bin/sh
echo "make $*" >> "$FAKE_LOG"
echo "files $(git -C "$2" ls-files --cached --others --exclude-standard | xargs)" >> "$FAKE_LOG"
cp -R "$2" "$FAKE_CHECKED"
exit "${FAKE_STATUS:-0}"
`

// preCommitRepo is a scratch git repository for .githooks/pre-commit, whose
// make is fakeMake.
type preCommitRepo struct {
	// dir is the repository's root with symbolic links resolved, as git
	// reports it.
	dir string
	// snapshot is where the hook puts the snapshot, in its TMPDIR.
	snapshot string
	// checked is fakeMake's copy of the snapshot, as make saw it.
	checked string
	log     string
	env     []string
}

func newPreCommitRepo(t *testing.T) preCommitRepo {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(root, "tmp")
	dir := filepath.Join(root, "repo")
	r := preCommitRepo{
		dir: dir,
		// Named for the repository, so that two worktrees do not share one.
		snapshot: filepath.Join(tmp, "leetcode-pre-commit"+strings.ReplaceAll(dir, "/", "-")),
		checked:  filepath.Join(root, "checked"),
		log:      filepath.Join(root, "log"),
	}
	bin := filepath.Join(root, "bin")
	writeFile(t, filepath.Join(bin, "make"), fakeMake, 0o700)
	for _, dir := range []string{tmp, r.dir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	// As git's own test suite runs git: no system or global configuration,
	// and a fixed identity.
	r.env = environ(t,
		pathWith(bin),
		"TMPDIR="+tmp,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=harness",
		"GIT_AUTHOR_EMAIL=harness@example.com",
		"GIT_COMMITTER_NAME=harness",
		"GIT_COMMITTER_EMAIL=harness@example.com",
		"FAKE_LOG="+r.log,
		"FAKE_CHECKED="+r.checked,
	)
	r.git(t, "init", "--quiet", "--initial-branch=main")
	return r
}

// git runs git in the repository; a failure fails the test.
func (r preCommitRepo) git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = r.dir
	cmd.Env = r.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// write writes content to name, a path from the repository's root.
func (r preCommitRepo) write(t *testing.T, name, content string) {
	t.Helper()
	writeFile(t, filepath.Join(r.dir, name), content, 0o600)
}

// commit commits every file as it stands.
func (r preCommitRepo) commit(t *testing.T) {
	t.Helper()
	r.git(t, "add", "--all")
	r.git(t, "commit", "--quiet", "--message=chore: commit")
}

// run runs the hook in the repository, as git does before a commit, with
// extra in its environment.
func (r preCommitRepo) run(t *testing.T, extra ...string) result {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), repoPath(t, ".githooks/pre-commit"))
	cmd.Dir = r.dir
	cmd.Env = append(slices.Clone(r.env), extra...)
	return runScript(t, cmd)
}

// checkedFile returns the content of name in the snapshot make checked, and
// whether it was there.
func (r preCommitRepo) checkedFile(t *testing.T, name string) (string, bool) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(r.checked, name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

// TestPreCommitChecksTheIndex guards what makes the gate honest: make checks
// exactly what the commit will contain, the index, and not the working
// tree's unstaged edits, untracked files, or what an earlier run left in
// the snapshot's place; and the snapshot is gone afterwards.
func TestPreCommitChecksTheIndex(t *testing.T) {
	t.Parallel()
	r := newPreCommitRepo(t)
	r.write(t, "edited.txt", "committed")
	r.commit(t)
	r.write(t, "edited.txt", "staged")
	r.write(t, "added.txt", "staged")
	r.git(t, "add", "edited.txt", "added.txt")
	r.write(t, "edited.txt", "unstaged")
	r.write(t, "untracked.txt", "untracked")
	writeFile(t, filepath.Join(r.snapshot, "stale.txt"), "stale", 0o600)

	if res := r.run(t); res.status != 0 {
		t.Fatalf("pre-commit = exit %d, %q; want exit 0", res.status, res.stderr)
	}

	tests := []struct {
		name   string
		want   string
		wantOK bool
	}{
		{"edited.txt", "staged", true},
		{"added.txt", "staged", true},
		{"untracked.txt", "", false},
		{"stale.txt", "", false},
	}
	for _, tt := range tests {
		if got, ok := r.checkedFile(t, tt.name); got != tt.want || ok != tt.wantOK {
			t.Errorf("pre-commit checked %s = %q (present %t); want %q (present %t)", tt.name, got, ok, tt.want, tt.wantOK)
		}
	}
	if _, err := os.Lstat(r.snapshot); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("pre-commit left its snapshot: Lstat = %v; want %v", err, fs.ErrNotExist)
	}
}

// TestPreCommitRunsTheGate guards how make is run: on the snapshot, with
// whichever of the tools installed in the working tree, which git does not
// track, are there, and in a repository of its own, where git names the files
// to check and leaves out the links to those tools.
func TestPreCommitRunsTheGate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		tools []string
	}{
		{"installed", []string{".venv", "bin", "node_modules"}},
		{"some_installed", []string{"bin"}},
		{"not_installed", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newPreCommitRepo(t)
			r.write(t, ".gitignore", "/.venv\n/bin\n/node_modules\n")
			for _, tool := range tt.tools {
				r.write(t, filepath.Join(tool, "tool"), "")
			}
			r.commit(t)

			if res := r.run(t); res.status != 0 {
				t.Fatalf("pre-commit = exit %d, %q; want exit 0", res.status, res.stderr)
			}

			want := []string{
				"make -C " + r.snapshot + " --no-print-directory check",
				"files .gitignore",
			}
			if got := readLines(t, r.log); !slices.Equal(got, want) {
				t.Errorf("pre-commit ran %q; want %q", got, want)
			}
			for _, tool := range []string{".venv", "bin", "node_modules"} {
				want := ""
				if slices.Contains(tt.tools, tool) {
					want = filepath.Join(r.dir, tool)
				}
				if got, _ := os.Readlink(filepath.Join(r.checked, tool)); got != want {
					t.Errorf("pre-commit linked %s to %q; want %q", tool, got, want)
				}
			}
		})
	}
}

// TestPreCommitFailsWithTheGate guards the hook's purpose: when make fails,
// so does the commit.
func TestPreCommitFailsWithTheGate(t *testing.T) {
	t.Parallel()
	for _, status := range []int{1, 2} {
		t.Run("exit_"+strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()
			r := newPreCommitRepo(t)
			r.write(t, "file.txt", "committed")
			r.commit(t)
			if res := r.run(t, "FAKE_STATUS="+strconv.Itoa(status)); res.status != status {
				t.Errorf("pre-commit with make exiting %d = exit %d, %q; want exit %d", status, res.status, res.stderr, status)
			}
		})
	}
}

// TestPreCommitChecksAPartialCommit guards the index the hook reads: for
// `git commit -- <path>`, git builds a temporary index and names it in
// GIT_INDEX_FILE, and that, not the repository's index, is what the commit
// will contain. It runs the hook through git, as the only way to get that
// index.
func TestPreCommitChecksAPartialCommit(t *testing.T) {
	t.Parallel()
	r := newPreCommitRepo(t)
	r.write(t, "committed.txt", "before")
	r.write(t, "staged.txt", "before")
	r.commit(t)
	r.write(t, "committed.txt", "after")
	r.write(t, "staged.txt", "after")
	r.git(t, "add", "staged.txt")
	// Only this hook: commit-msg needs the tools, which are not here.
	hooks := filepath.Join(filepath.Dir(r.dir), "hooks")
	if err := os.Mkdir(hooks, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repoPath(t, ".githooks/pre-commit"), filepath.Join(hooks, "pre-commit")); err != nil {
		t.Fatal(err)
	}
	r.git(t, "config", "core.hooksPath", hooks)

	r.git(t, "commit", "--quiet", "--message=test: commit one file", "--", "committed.txt")

	for name, want := range map[string]string{"committed.txt": "after", "staged.txt": "before"} {
		if got, _ := r.checkedFile(t, name); got != want {
			t.Errorf("pre-commit under git commit -- committed.txt checked %s = %q; want %q", name, got, want)
		}
	}
}

// TestPreCommitLeavesTheRepositoryAlone guards against the snapshot's
// repository being made in place of this one: git names this repository and
// its index in a hook's environment, and git run there would write to them.
func TestPreCommitLeavesTheRepositoryAlone(t *testing.T) {
	t.Parallel()
	r := newPreCommitRepo(t)
	r.write(t, "file.txt", "committed")
	r.commit(t)
	r.write(t, "file.txt", "staged")
	r.git(t, "add", "file.txt")
	config := filepath.Join(r.dir, ".git", "config")
	index := filepath.Join(r.dir, ".git", "index")
	before := [][]string{readLines(t, config), readLines(t, index)}

	res := r.run(t, "GIT_DIR="+filepath.Join(r.dir, ".git"), "GIT_INDEX_FILE="+index)

	if res.status != 0 {
		t.Fatalf("pre-commit with GIT_DIR set = exit %d, %q; want exit 0", res.status, res.stderr)
	}
	for i, file := range []string{config, index} {
		if !slices.Equal(readLines(t, file), before[i]) {
			t.Errorf("pre-commit with GIT_DIR set changed %s", file)
		}
	}
	if got, want := readLines(t, r.log)[1], "files file.txt"; got != want {
		t.Errorf("pre-commit with GIT_DIR set checked %q; want %q", got, want)
	}
}
