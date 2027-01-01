---
type: regex
target:
  source: file
  path: problems/0001-two-sum/solution.go
pattern: "^\\s+for .*\\n(?:.*\\n)*?\\s+for "
flags: m
match: not_contains
---

/polish was carried out in full: solution.go no longer has one loop inside
another, which made it O(n²).
