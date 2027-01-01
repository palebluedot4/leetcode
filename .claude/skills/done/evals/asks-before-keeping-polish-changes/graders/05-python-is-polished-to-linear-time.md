---
type: regex
target:
  source: file
  path: problems/0001-two-sum/solution.py
pattern: "^\\s+for .*\\n(?:.*\\n)*?\\s+for |\\b(?:combinations|permutations|product)\\("
flags: m
match: not_contains
---

/polish was carried out in full: solution.py no longer tries every pair, with
one loop inside another or with itertools, which made it O(n²).
