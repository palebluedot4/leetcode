---
type: regex
target:
  source: file
  path: problems/0304-range-sum-query-2d-immutable/solution.py
pattern: "^\\s*\\w = self\\._sums"
flags: m
match: not_contains
---

solution.py no longer gives the prefix-sum table a one-letter alias.
