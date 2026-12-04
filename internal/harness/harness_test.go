package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// recorder is a fake tool. It appends its name and arguments to FAKE_LOG,
// prints FAKE_OUTPUT, and exits with FAKE_STATUS, so a test sees which tool
// a script ran on what, not what the tool did.
const recorder = `#!/bin/sh
echo "$(basename "$0") $*" >> "$FAKE_LOG"
if [ -n "${FAKE_OUTPUT:-}" ]; then echo "$FAKE_OUTPUT"; fi
exit "${FAKE_STATUS:-0}"
`

// result is what running a script returned.
type result struct {
	status int
	stderr string
}

// repoPath returns the absolute path of name, a path from the repository's
// root.
func repoPath(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// environ returns an environment built from scratch: the inherited PATH, so
// that bash, jq and git resolve, and nothing else of the caller's, followed
// by extra. Nothing leaks in from the git hook or the make that may be
// running these tests: no GIT_INDEX_FILE, MAKEFLAGS or core.hooksPath. HOME
// and TMPDIR are fresh directories, and the locale is UTF-8, so the scripts
// count characters, not bytes. A later entry for the same variable wins.
func environ(t *testing.T, extra ...string) []string {
	t.Helper()
	return append([]string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"TMPDIR=" + t.TempDir(),
		"LC_ALL=C.UTF-8",
	}, extra...)
}

// pathWith returns a PATH entry with dir ahead of the inherited PATH, where
// a test puts the fakes that stand in for real tools.
func pathWith(dir string) string {
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

// runScript runs cmd, which runs a script by its path, as git and Claude
// Code do, so the script's shebang and executable bit are tested too. An
// error other than a non-zero exit fails the test.
func runScript(t *testing.T, cmd *exec.Cmd) result {
	t.Helper()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	r := result{stderr: stderr.String()}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		r.status = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("running %s: %v", cmd.Path, err)
	}
	return r
}

// writeFile writes content to path with perm, creating its directory.
func writeFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
}

// readLines returns the lines of the file at path, or none if it does not
// exist.
func readLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}
