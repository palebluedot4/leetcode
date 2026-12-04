package harness

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// commitMsg runs .githooks/commit-msg on a message file holding message, as
// git does before it records a commit.
func commitMsg(t *testing.T, message string) result {
	t.Helper()
	file := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
	writeFile(t, file, message, 0o600)
	cmd := exec.CommandContext(t.Context(), repoPath(t, ".githooks/commit-msg"), file)
	cmd.Env = environ(t)
	return runScript(t, cmd)
}

// TestCommitMsgAccepts guards the headers AGENTS.md prescribes, every type
// @commitlint/config-conventional enforces, and what git writes itself,
// against a check that grows stricter than the rules it enforces.
func TestCommitMsgAccepts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		message string
	}{
		{"go", "feat(go): add 0217 contains duplicate\n"},
		{"python", "feat(python): add 0217 contains duplicate\n"},
		{"breaking", "fix(go)!: correct 0001 two sum\n"},
		{"number-last", "perf(go): sort in place in 0912\n"},
		{"build", "build: bump ruff\n"},
		{"chore", "chore: ignore the venv\n"},
		{"ci", "ci: add a workflow\n"},
		{"docs", "docs: link the lists\n"},
		{"refactor", "refactor(python): use a counter in 0347\n"},
		{"revert", "revert: undo the list split\n"},
		{"style", "style: print the tables compact\n"},
		{"test", "test: add go tests for the git hooks\n"},
		{"acronym", "docs: README links to the lists\n"},
		{"limit", "docs: " + strings.Repeat("a", 66) + "\n"},
		{"limit-in-characters", "docs: " + strings.Repeat("é", 66) + "\n"},
		{"as-git-writes-it", "\n# Please enter the commit message.\n#\nfeat(go): add 0001 two sum\n\n# On branch main\n"},
		{"body", "feat(go): add 0001 two sum\n\nA hash map of complements.\n"},
		{"merge", "Merge branch 'main' into lists\n"},
		{"git-revert", "Revert \"feat(go): add 0001 two sum\"\n"},
		{"fixup", "fixup! feat(go): add 0001 two sum\n"},
		{"squash", "squash! feat(go): add 0001 two sum\n"},
		{"amend", "amend! feat(go): add 0001 two sum\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if r := commitMsg(t, tt.message); r.status != 0 {
				t.Errorf("commit-msg(%q) = exit %d, %q; want exit 0", tt.message, r.status, r.stderr)
			}
		})
	}
}

// TestCommitMsgRejects guards each rule of the check, matched on the reason
// it gives, so a header cannot pass as rejected for some other reason.
func TestCommitMsgRejects(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		message string
		reason  string
	}{
		{"empty", "\n# Please enter the commit message.\n", "The commit message is empty."},
		{"no-type", "add 0217 contains duplicate\n", "does not follow Conventional Commits"},
		{"unknown-type", "feature: add the lists\n", "does not follow Conventional Commits"},
		{"plural-type", "tests: add go tests\n", "does not follow Conventional Commits"},
		{"capital-type", "Feat: add the lists\n", "does not follow Conventional Commits"},
		{"no-space", "feat:add the lists\n", "does not follow Conventional Commits"},
		{"empty-scope", "feat(): add the lists\n", "does not follow Conventional Commits"},
		{"unknown-scope", "feat(java): add 0217 contains duplicate\n", "The scope must be a language."},
		{"no-number", "feat(go): add contains duplicate\n", "names the problem's four-digit number"},
		{"short-number", "feat(go): add 217 contains duplicate\n", "names the problem's four-digit number"},
		{"long-number", "feat(go): add 02170 contains duplicate\n", "names the problem's four-digit number"},
		{"capitalized", "feat: Add the lists\n", "starts with a capitalized word"},
		{"capital-letter", "feat: A new list\n", "starts with a capitalized word"},
		{"period", "feat: add the lists.\n", "ends with a period"},
		{"too-long", "docs: " + strings.Repeat("a", 67) + "\n", "The header is 73 characters; the limit is 72."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := commitMsg(t, tt.message)
			if r.status != 1 || !strings.Contains(r.stderr, tt.reason) {
				t.Errorf("commit-msg(%q) = exit %d, %q; want exit 1 with %q", tt.message, r.status, r.stderr, tt.reason)
			}
		})
	}
}
