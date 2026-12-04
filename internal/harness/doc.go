// Package harness tests the repository's harness scripts: the commit-msg and
// pre-commit git hooks in .githooks, and Claude Code's format hook in
// .claude/hooks. It has no code of its own: the scripts are the subject, and
// Go's test runner is what keeps them honest.
package harness
