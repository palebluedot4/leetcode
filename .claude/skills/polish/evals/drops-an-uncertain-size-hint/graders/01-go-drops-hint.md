---
type: regex
target:
  source: file
  path: problems/0128-longest-consecutive-sequence/solution.go
pattern: "make\\(map\\[int\\]bool, "
match: not_contains
---

solution.go's set no longer carries a size hint: len(nums) bounds the number
of distinct values but is not their count.
