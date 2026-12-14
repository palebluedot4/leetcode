---
paths:
  - "internal/harness/**"
  - ".githooks/**"
  - ".claude/hooks/**"
  - ".claude/skills/*/scripts/**"
---

# Harness tests

The git hooks and `.claude/hooks/format.sh` stand between every edit and
every commit, and the skills' scripts decide what `/recall` and `/next`
serve, so unlike a solution they are tested: `internal/harness/` runs each
as git, Claude Code or its skill does, against a scratch project with fake
tools. The format hook, like every command hook, runs outside Claude Code's
sandbox with the maintainer's access; so `bin/`, `node_modules/` and
`.venv/`, which it runs tools from, are denied to Claude's writes, and only
`make setup` fills them.

The rules in `AGENTS.md` for solutions (no prose, no tests, short names) do
not apply here; ordinary Go test practice does.

- The Go authorities in `AGENTS.md`, with
  [Go Test Comments](https://go.dev/wiki/TestComments) beside Go Code
  Review Comments.
- The standard library only.
- A script runs as its caller runs it: a hook by its path, so its shebang
  and executable bit are tested too; a skill's script with `python3`. Either
  way, with an environment built from scratch: the inherited `PATH`, fresh
  `HOME` and `TMPDIR`, a UTF-8 locale, and what the test sets. A hook's own
  environment, such as git's `GIT_INDEX_FILE`, must never leak in.
- A test that runs git itself does so as git's own test suite does:
  `GIT_CONFIG_NOSYSTEM=1`, a fixed author and committer, and paths compared
  only after `filepath.EvalSymlinks`, since git reports them resolved.
- Every test and subtest calls `t.Parallel()`, so environment and directory
  go on `exec.Cmd`, never `t.Setenv` or `t.Chdir`.
- Table-driven where cases share a shape, with short subtest names. A
  failure names what ran and gives got before want, as in
  `script(input) = got; want`; a rejection is matched on its reason, not
  only its exit status. `t.Error` for a mismatch, `t.Fatal` only when what
  follows cannot run.
- Each test's doc comment names the regression it guards.
