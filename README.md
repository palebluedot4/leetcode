# leetcode

LeetCode solutions in Go and Python.

Personal project, in use. Issues are welcome; pull requests are not expected.

The problems come from [NeetCode 250](lists/neetcode-250.md), worked through
pattern by pattern rather than by problem number. Each problem keeps one final
solution per language, written in that language's own idiom and never translated
from the other.

Every solution pastes into LeetCode as is, apart from Go's `package` line. None
has tests: the judge's Accepted is what makes it correct.

## Quick start

To read a solution, open its problem's directory in [problems/](problems/), or
follow a ✓ in [the list](lists/neetcode-250.md).

To work on problems here, you need Git, Make, [Go](https://go.dev/dl/),
[uv](https://docs.astral.sh/uv/), [pnpm](https://pnpm.io/installation) and
[Claude Code](https://code.claude.com/), on macOS or Linux. Linux also
needs a C compiler, for Go's race detector.

```sh
git clone https://github.com/palebluedot4/leetcode.git
cd leetcode
make setup   # the pinned tools and the git hooks
claude       # then type /next
```

## The path

The problems follow NeetCode's roadmap, in which each pattern builds on the
ones before it. Progress is tracked per problem and language
in [lists/neetcode-250.md](lists/neetcode-250.md).

| #   | Pattern                                                                  | Easy | Medium | Hard | Total |
| --- | ------------------------------------------------------------------------ | ---: | -----: | ---: | ----: |
| 1   | [Arrays & Hashing](lists/neetcode-250.md#arrays--hashing)                |    9 |     12 |    1 |    22 |
| 2   | [Two Pointers](lists/neetcode-250.md#two-pointers)                       |    6 |      6 |    1 |    13 |
| 3   | [Sliding Window](lists/neetcode-250.md#sliding-window)                   |    2 |      5 |    2 |     9 |
| 4   | [Stack](lists/neetcode-250.md#stack)                                     |    4 |      8 |    2 |    14 |
| 5   | [Binary Search](lists/neetcode-250.md#binary-search)                     |    4 |      7 |    3 |    14 |
| 6   | [Linked List](lists/neetcode-250.md#linked-list)                         |    3 |      8 |    3 |    14 |
| 7   | [Trees](lists/neetcode-250.md#trees)                                     |    9 |     12 |    2 |    23 |
| 8   | [Tries](lists/neetcode-250.md#tries)                                     |    0 |      3 |    1 |     4 |
| 9   | [Heap / Priority Queue](lists/neetcode-250.md#heap--priority-queue)      |    2 |      8 |    2 |    12 |
| 10  | [Backtracking](lists/neetcode-250.md#backtracking)                       |    1 |     13 |    3 |    17 |
| 11  | [Graphs](lists/neetcode-250.md#graphs)                                   |    3 |     17 |    1 |    21 |
| 12  | [Advanced Graphs](lists/neetcode-250.md#advanced-graphs)                 |    0 |      4 |    6 |    10 |
| 13  | [1-D Dynamic Programming](lists/neetcode-250.md#1-d-dynamic-programming) |    3 |     13 |    1 |    17 |
| 14  | [2-D Dynamic Programming](lists/neetcode-250.md#2-d-dynamic-programming) |    0 |     12 |    4 |    16 |
| 15  | [Greedy](lists/neetcode-250.md#greedy)                                   |    1 |     12 |    1 |    14 |
| 16  | [Intervals](lists/neetcode-250.md#intervals)                             |    1 |      4 |    2 |     7 |
| 17  | [Math & Geometry](lists/neetcode-250.md#math--geometry)                  |    6 |      7 |    0 |    13 |
| 18  | [Bit Manipulation](lists/neetcode-250.md#bit-manipulation)               |    6 |      4 |    0 |    10 |
|     | **Total**                                                                |   60 |    155 |   35 |   250 |

Seven of the 250 are LeetCode Premium problems, marked 🔒 in the list and
skipped until there is a LeetCode subscription. What comes after the 250 is
decided when they are done.

## How a problem is worked

```mermaid
flowchart LR
  recall["/recall: today's reviews"] --> next["/next: the next unsolved row"]
  next --> go["solution.go"]
  go -- "Accepted" --> py["solution.py"]
  py -- "Accepted" --> done["/done: /polish, then one commit per language"]
  done --> next
  tutor(["/tutor: hints, one level at a time"]) -.-> go
```

The slash commands are Claude Code skills:

- **`/recall`** serves the accepted problems due today, one at a time, as a
  blank stub to solve again, and grades the attempt against the committed
  solution. A problem comes back 3, 7 and 21 days after it was last written,
  counted from the day it actually was, at most five a day.
- **`/next`** scaffolds the next unsolved problem of the list from
  LeetCode's own stubs, and skips Premium problems.
- **`/tutor <number>`** restates the problem and then gives graduated hints,
  from a nudging question to a full explained solution, one level per
  request. It writes no code before the last level and never touches the
  files.
- **`/polish <number>`** rewrites an accepted solution to the standard of the
  language's own library, the newest idiom the judge allows, and explains
  each change with its source. Whatever it changes is submitted again.
- **`/done <number>`** runs `/polish`, asks before keeping anything it
  changed, and commits each language on its own, filling its cell in the
  list.

Each skill has evals, cases that run with the skill and without it, and the
latest results are in `evals/results.md` beside the skill, for example
[`/tutor`'s](.claude/skills/tutor/evals/results.md).

## What a problem looks like

```text
problems/0206-reverse-linked-list/
├── solution.go   # pasted without its package line
├── solution.py   # pasted whole
└── judge.go      # LeetCode's ListNode, never pasted
```

The directory is the problem's number and its slug from the LeetCode URL.
`judge.go` exists only where the judge provides a type or a function; in
Python a provided class opens `solution.py` instead, and a provided API is
declared in [`__builtins__.pyi`](__builtins__.pyi).

## Development

```sh
make check   # every check; the pre-commit hook runs it on what a commit holds
make fmt     # format and fix everything in place
make help    # everything else
```

Go and Python are pinned to the versions that LeetCode's judge runs, so newer
syntax or a newer library call fails here instead of there.

The checks come from [nebula](https://github.com/palebluedot4/nebula), a project
template, and `make template-update` takes its changes.

Conventions, for people and coding agents, are in [AGENTS.md](AGENTS.md). What
each check and hook is for, and what Claude Code needs here, is in
[docs/harness.md](docs/harness.md).

## License

[Apache 2.0](LICENSE). The problems themselves belong to LeetCode; this
repository holds only solutions to them.
