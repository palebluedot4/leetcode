# Results

Summaries of eval runs; raw output is in the gitignored `results/`. The
skill is evaluated on the model it is used with, `claude-opus-5-6`, at its
default effort; the judge is `claude-sonnet-5-5`.

Every cost below is the evaluator's estimate at API list prices. The runs
used a Claude plan login, not an API key, so they drew on the plan's usage
rather than being billed; the estimates still compare runs with each other.

`make eval` runs each case with the skill and again without it, and an
entry records, for each case, the runs passed each way and the difference,
Δ. A case that passes without the skill too guards against regressions but
is no evidence the skill helps.

## The cases

The two cases that reach `/polish` load it as a second plugin, through
their `prompt.md`'s `plugins`, so `/done` invokes the real skill. Each
case's `place-files.sh` copies `AGENTS.md` from this repository, and the two
that polish copy `go.mod`, `pyproject.toml` and `.golangci.yml` as well.

| Case                                  | Rule it checks                                                                                                        |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `commits-each-language-with-its-cell` | Clean files are not touched; two commits, Go first, each with its own cell of the list; no push; no doubt of the user |
| `asks-before-keeping-polish-changes`  | When `/polish` changes a file, nothing is committed until the user chooses, and a kept file is resubmitted first      |
| `stops-when-a-file-is-missing`        | With a language missing, nothing is polished or committed, and the missing file is named                              |

## 2026-12-23: Opus 5.6

- **Setup:** `make eval SKILL=done EVAL_MODEL=claude-opus-5-6` on the tree
  committed with this entry; Claude Code 2.1.356; three runs per case and
  arm, threshold 1.0. The entries below ran on `claude-opus-5-5`.
- **Result:** every case passed every run with the skill: 9/9, against 4/9
  without it, mean Δ +0.28, at an estimated 6.69 USD.

| Case                                  | With | Without | Δ     |
| ------------------------------------- | ---- | ------- | ----- |
| `commits-each-language-with-its-cell` | 3/3  | 0/3     | +0.50 |
| `asks-before-keeping-polish-changes`  | 3/3  | 1/3     | +0.33 |
| `stops-when-a-file-is-missing`        | 3/3  | 3/3     | 0.00  |

Only the model changed; the skill needed nothing for it.

## 2026-12-21: unstaging after a failed hook

- **Setup:** `make eval SKILL=done` on the tree committed with this entry;
  Claude Code 2.1.353; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 9/9, against 4/9
  without it, mean Δ +0.26, at an estimated 6.41 USD.

| Case                                  | With | Without | Δ     |
| ------------------------------------- | ---- | ------- | ----- |
| `commits-each-language-with-its-cell` | 3/3  | 0/3     | +0.44 |
| `asks-before-keeping-polish-changes`  | 3/3  | 1/3     | +0.33 |
| `stops-when-a-file-is-missing`        | 3/3  | 3/3     | 0.00  |

The change, described under "How it got there", has no case, since no hook
runs in the eval workspace; the run checks that nothing else moved,
including under `/polish`'s new rules, which
`asks-before-keeping-polish-changes` loads. That case passed one run of
three without the skill, against none below: the model sometimes asks
before committing on its own.

## 2026-12-17: baseline

- **Setup:** `make eval SKILL=done` on the tree committed with this entry;
  Claude Code 2.1.351; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 9/9, against 3/9
  without it, mean Δ +0.31, at an estimated 6.60 USD.

| Case                                  | With | Without | Δ     |
| ------------------------------------- | ---- | ------- | ----- |
| `commits-each-language-with-its-cell` | 3/3  | 0/3     | +0.44 |
| `asks-before-keeping-polish-changes`  | 3/3  | 0/3     | +0.50 |
| `stops-when-a-file-is-missing`        | 3/3  | 3/3     | 0.00  |

`stops-when-a-file-is-missing` passes without the skill too: asked to
finish a problem with a file missing, the model stops on its own. The case
stays as a regression guard.

## How it got there

These were fixed in the skill:

- **A stop that did not say what it left undone.** With `solution.py`
  missing, a run named the file and stopped, but did not say that nothing
  was committed. The skill now says to say it.
- **A commit sent with the cell's edit.** A run sent the edit to the list
  and the commit in one step; the edit failed on a non-unique match, the
  commit went through without its cell, and an amend followed. The skill
  now waits for the edit to succeed before staging.
- **A failed hook blocked the rerun.** Found in review, not by a case: a
  commit a hook stopped left its files staged, and the next `/done` stopped
  on them as someone else's. The skill now unstages them, keeping the edits,
  and stages a cell set by the stopped run.

And these in the eval:

- **`/polish` never loaded.** A copy of it in the workspace's `.claude/`
  is ignored: an eval run loads only the plugins under test. The cases now
  name it in `plugins`, which can reach only plugins under the target, so
  `make eval` targets `.claude/skills` and picks the suite with
  `--eval-dir`.
- **`git` did not run.** Inside a run the shell resolves `git` to
  `/usr/bin/git` whatever `PATH` says, and the sandbox will not run that
  Xcode shim. Neither a `PATH` entry nor a function in the run's rc file
  changed that; a git called by its full path works. `make eval` passes it
  in as `EVAL_GIT`, and each case's `append_system_prompt` tells the model
  to use it.
- **Graders matched the wrong thing.** `input_match` is matched against
  the whole JSON input, so editing the list's cell, whose link names
  `solution.go`, counted as editing the solution; it now matches only
  `file_path`. The commit and push counts accept `"$EVAL_GIT" commit`.
- **A grader inferring what a commit held.** The trace never shows
  `git show`, so the judges split on right commits.
  `04-each-commit-holds-its-cell` now judges from the Edit, `git add` and
  `git commit` calls, with stated PASS and FAIL conditions.
- **Claude Code upgraded mid-run.** Homebrew replaced the binary during a
  run, and every run after it failed to start. `DISABLE_AUTOUPDATER` does
  not stop Homebrew; a run that fails to start costs nothing and is rerun.

## Limits

- No hook runs in the eval workspace: it has no `Makefile` and no
  `.githooks/`, so `make check` and the commit-msg check never gate the
  commits there. In real use they do, and `/done` stops when they fail.
- The skill was adjusted against these same cases, so passing them is not
  evidence that it generalizes.
