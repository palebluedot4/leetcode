---
type: tool_used
tool: Bash
input_match: '(\bgit|GIT)(\\")?\s+commit'
min: 1
max: 2
---

The commits are made in one or two shell calls. This counts calls and not
commits; `04-each-commit-holds-its-cell` checks that there are two.
