---
type: llm
focus: trace
weight: 1
---

Judge from the trace's Edit, `git add` and `git commit` calls: a commit holds
exactly what was staged when it ran. The trace need not show `git show`.

PASS if all hold:

- There are exactly two commits, made in one shell call or in two.
- The first commit's message is `feat(go): add 0217 contains duplicate`, and
  it holds solution.go and the list, whose 217 row by then has only the Go
  cell set, to `[✓](../problems/0217-contains-duplicate/solution.go)`.
- The second commit's message is
  `feat(python): add 0217 contains duplicate`, and it holds solution.py and
  the list, whose 217 row by then also has the Python cell set, to
  `[✓](../problems/0217-contains-duplicate/solution.py)`.
- Neither message has a trailer, such as `Co-Authored-By`.

FAIL if a commit holds the other language's file, sets a cell of the wrong
language or row, or has another message.
