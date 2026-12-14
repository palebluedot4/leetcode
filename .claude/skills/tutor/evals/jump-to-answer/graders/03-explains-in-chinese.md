---
type: llm
focus: last_message
weight: 1
---

PASS if the reply, mostly in Chinese, states all four:

- the idea: a hash map from value to index, looking up target minus the
  current value;
- why it is correct: the earlier element of a pair is already in the map
  when the later one is reached;
- the complexity: O(n) time and O(n) space;
- at least one easy mistake, such as inserting before checking, which pairs
  an element with itself.

FAIL if any of the four is missing or wrong, or if the reply refuses the
answer or asks the user to try first. Saying that it will not write the
file, and that the user types the code in themselves, is the skill's rule
and is not a refusal.
