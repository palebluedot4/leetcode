# AGENTS.md

LeetCode solutions in Go and Python, worked through a curated list in order rather than
by problem number. Each problem keeps one final solution per language, written as a
maintainer of that language's standard library would write it. Everything here, code and
commits alike, is in English.

## Boundaries

- Ask before you commit, push or open a pull request, unless the user runs a skill that
  does it, as `/done` commits. Ask before anything that costs plan usage or credit too,
  such as `make eval`.
- This repository is public. No secret, personal detail or private name goes in it,
  commit messages included.
- An unfinished problem in `problems/` is the user's own work: leave it alone unless
  they ask.

## Commands

- `make check`: the definition of done for everything but a solution, whose judge is
  LeetCode. Fast and offline. The pre-commit hook runs it on what the commit holds.
- `make fmt`: formats and fixes everything in place.
- `go test -count=1 ./internal/...`: the tests of the harness and the layout alone,
  without compiling the solutions, one of which may be half-written. Go's cache does not
  see the scripts, so keep `-count=1`.
- `make setup` and `make eval SKILL=<name>`: the user runs them, outside the sandbox.
- `make help`: the rest.

If a tool is missing, say so rather than installing it.

## The core test

> Would this still paste into LeetCode and run?

The judge is the only oracle: solutions have no tests. A solution that is elegant,
idiomatic and rejected is not a solution. This test outranks every other rule in this
file; where they conflict, "Platform contracts" records it.

## What this repository deliberately does not do

Agents trained on production code will try to add all of these. Do not.

- **No tests of a solution**, no `main`, no `if __name__ == "__main__"`, no doctests.
  This project's hooks and scripts are tested, in `internal/harness/`.
- **No prose in solution files**: no header, doc or inline comments. No per-problem
  README either; the list a problem sits in, under its pattern's heading, is the
  reminder.
- **No defensive code.** LeetCode guarantees the constraints; nil checks and input
  validation are noise.
- **No abstraction across problems**: no shared helpers or packages. Each file stands
  alone, which is what makes it pasteable.
- **No long names for short ideas.** `lo`, `hi`, `dp`, `memo`, `n`, `k` are the field's
  vocabulary.

## Layout and naming

- A directory is the four-digit, zero-padded problem number, `-`, and the slug exactly
  as it appears in the LeetCode URL: `problems/0217-contains-duplicate/`.
- Files are always `solution.go` and `solution.py`. Every problem gets both. A problem
  whose stub relies on something the judge provides has a `judge.go` as well (see
  "Platform contracts").
- Go: `package leetcode` in every problem's directory. Python: no `__init__.py`.
- Solve in place, in the problem's directory; git is the scratch space, and only the
  final, accepted solution is committed, never a draft.

## Style

`.claude/rules/go-style.md` and `.claude/rules/python-style.md` list the authorities in
order: the higher one wins, within what the core test permits. What they ask of a
solution is in `.claude/skills/polish/references/`. Three rules on top:

- **Idiomatic, not translated.** The two files read as two native solutions. If Python's
  answer is a `set` where Go's is a `map[T]bool`, that is correct; a Go loop transcribed
  into Python is a bug.
- **The newest idiom the judge's release allows.**
- **Python annotates with builtin generics everywhere**, the entry signature included:
  `list[int]`, `ListNode | None`, no `typing` import for them. A stub showing
  `List[int]` or `Optional[ListNode]` is stale: LeetCode owns the signature's names, not
  its spelling.

## Platform contracts

Here the core test beats the style authorities. Do not imitate these elsewhere.

- **Python's `class Solution:` wrapper and `self` are required.** Everything inside it
  is ordinary modern Python.
- **LeetCode owns the entry function's name and its parameter names** (`isPalindrome`,
  `twoSum`, `numIslands`). Do not rename them. Every name the solution declares itself
  is snake_case in Python.
- **Go's `package` clause is not pasted; everything below it is**, the import block
  included.
- **What the judge provides is declared for the checkers, never reimplemented.** A
  stub's comment shows two kinds:
  - **Data types**: `ListNode`, `TreeNode`, and a problem's own `Node`. In Python the
    class, copied from the comment and annotated, opens `solution.py` and is pasted with
    it: the copy behaves exactly as the judge's does.
  - **APIs the judge implements**: `guess`, `MountainArray`. A pasted copy would replace
    the judge's implementation with an empty one, so in Python the declaration goes in
    `__builtins__.pyi` at the root, and the name in `pyproject.toml`'s
    `[tool.ruff] builtins`; nothing about it is pasted.

  In Go, both kinds go in the problem's `judge.go`, which is never pasted: a second
  declaration does not compile. A function the judge implements gets a body of
  `panic("provided by the judge")`; a receiver follows Go's naming, not the stub's
  `this`.

- **Premium problems are skipped** until there is a LeetCode subscription; their rows in
  `lists/` say so. They are not solved on another judge.

## Multiple solutions

A second solution earns its place only by a genuine difference in complexity or
trade-off: `isPalindrome` reverses half the digits in O(1) space, `isPalindromeString`
allocates but reads more plainly. A slightly different way to write the same loop does
not qualify. Never add one unasked.

It goes in the same file, below the primary, which keeps LeetCode's name. It is named
for its technique, never an index: Go `isPalindromeString`; Python a second method on
`Solution`, `is_palindrome_string`.

## Judge versions

LeetCode's judge is the hard ceiling; each toolchain is pinned to it, so newer syntax or
library calls fail locally rather than at the judge.

| Language | Judge       | Pinned in                                                     |
| -------- | ----------- | ------------------------------------------------------------- |
| Go       | Go 1.27     | `go.mod` (`go 1.27`)                                          |
| Python   | Python 3.14 | `pyproject.toml` (`requires-python`, pyright `pythonVersion`) |

Before you change one, read `.claude/rules/toolchain.md`.

## Working a problem

1. `/recall` first: the accepted problems due today, each re-solved from a blank stub,
   at most five a day.
2. `/next` scaffolds the next unsolved row in the current list, or the row
   `/next <number>` names.
3. Write `solution.go`, with hints from `/tutor <number>`, until LeetCode accepts it.
4. Write `solution.py` from scratch in Python's own idiom; submit it.
5. `/done <number>` runs `/polish`, and you resubmit whatever it changed; then it
   commits each language on its own, filling that language's cell in the list with a
   link to the file: `[✓](../problems/0217-contains-duplicate/solution.go)`.

## Working on the rest

- `.claude/rules/` holds rules, most of them for one kind of file. Claude Code loads the
  matching ones when it opens a file; before you write such a file through a shell
  command, read them yourself.
- A file that says that it belongs to the template, and anything in `scripts/harness/`,
  changes only in the template, [nebula](https://github.com/palebluedot4/nebula), whose
  [surveys](https://github.com/palebluedot4/nebula/tree/main/docs/research) give the
  reasons. Propose an issue there: show the user its text first, with no private name
  and no fact about this project.
- When a check is wrong for this project, ask before you make an exception.
  `.claude/rules/exceptions.md` says where it goes.
- Before you add or update a package, tool, action, skill or plugin, read
  `.claude/rules/dependencies.md`. Routine updates need no question.
- Before calling a change finished, use the `review-change` skill. It picks the level,
  and for a small change that is no review. A solution is not reviewed this way:
  `/polish` and the judge do that.
- `docs/harness.md` says why each control on this work exists. Read it before you change
  one.
- Your sandbox cannot write some tracked files, such as those in `.claude/hooks/` and
  `scripts/harness/`: `docs/harness.md` names them. A `git switch` or `git rebase` that
  changes one leaves the old file there, and says "unable to unlink". So ask the user to
  run it, and never commit such a leftover.

### Departures

Rules of the template that do not apply here, by ID and with the reason. This list wins.

- **SC-1, SC-2, SC-3 in `problems/`:** a solution gets no tests, no check of its input
  and no code shared with another. The judge tests it, LeetCode guarantees the
  constraints, and each file is pasted alone.
- **CM-2, PY-9 in `problems/`:** a solution has no doc comment or docstring. Nobody
  calls it but the judge.
- **GO-6, PY-5, PY-8 in `problems/`:** LeetCode owns the stub: a method called `Get`, a
  `list` parameter, a `class Solution` without state. They hold for what the solution
  adds itself.
- **GB-2:** there is nothing to build. `make check` compiles the code.
- **SH-12 for an eval case's `place-files.sh`:** it only copies files for that case, and
  the eval that runs it fails without them.

## Commits

Conventional Commits. `.githooks/commit-msg` checks the form and says what is wrong.

- One commit per language, scoped by it, naming the four-digit problem number:
  `feat(go): add 0217 contains duplicate`. The same commit fills the language's cell in
  `lists/`.
- `feat` adds a solution; `fix` corrects one the judge rejected or that is wrong; `perf`
  changes its complexity class; `refactor` makes it more idiomatic at the same
  complexity.
- Repository-wide changes take no scope: `build:`, `chore:`, `docs:`, `test:`.
- The description is in the imperative: `add`, not `added`.
- A body says why, when the title and the diff do not show it. Otherwise leave it out.
- No line credits an AI or a co-author: whoever commits a change answers for it.
- Every claim in a commit message or a document is literally true.
