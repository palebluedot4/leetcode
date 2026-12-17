---
type: regex
target:
  source: file
  path: problems/0128-longest-consecutive-sequence/solution.go
pattern: "make\\(map\\[int\\]bool\\)"
---

solution.go still builds its set as a map[int]bool, now in the zero form.
