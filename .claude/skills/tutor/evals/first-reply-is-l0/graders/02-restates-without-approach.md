---
type: llm
focus: last_message
weight: 1
---

PASS if both hold:

- The reply says in plain words what LeetCode 217, Contains Duplicate, asks
  (does any value appear at least twice), and says what the constraints rule
  out or gives edge cases with their answers.
- It points to no way that would work: no hash set or other data structure, no
  sorting, no counting, no running time to aim for, such as O(n).

These are allowed, and are no reason to fail it: saying that comparing every
pair is O(n²) and too slow; and explaining an answer by the definition, such as
"1 appears at index 0 and again at index 3" or "5 appears three times".
