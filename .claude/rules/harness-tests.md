---
paths:
  - "internal/harness/**"
  - ".githooks/**"
  - ".claude/skills/*/scripts/**"
---

# Harness tests

The git hooks stand before every commit, and the skills' scripts decide what
`/recall` and `/next` serve, so unlike a solution they are tested:
`internal/harness/` runs each as git or its skill does, in a scratch
repository. The template tests its own scripts, in `scripts/harness/` and
`.claude/hooks/`, in its own repository; here are only the scripts and the
parts of a hook that are this project's.

The rules in `AGENTS.md` for solutions (no prose, no tests, short names) do
not apply here; ordinary Go test practice does.

- The Go authorities and rules in `.claude/rules/go-style.md`.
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
