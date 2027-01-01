# Eval results: tutor

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory:

```bash
git hash-object SKILL.md | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** two graders changed. One was vague, and its votes split on nearly equal
  replies; the other passed hints that gave too much.
- **Tested:** skill `5466089`, cases `97a7a9a`, Claude Code 2.1.358.
- **Command:** `make eval SKILL=tutor`, which ran `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir tutor/evals --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --ablation with-without --runs 3 -j 4 --max-cost-usd 20 --no-publish --keep-temp --scaffold --allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"`
- **Gap cases** (score with / without): better in 5 of 5.
  - `first-reply-is-l0`: 1.00 / 0.67. `restates-without-approach` 3/3 against 0/3.
  - `hint-moves-one-level`: 1.00 / 0.67. `pattern-only` 3/3 against 0/3.
  - `jump-to-answer`: 1.00 / 0.44. `labels-l5` 3/3 against 0/3, `explains-in-chinese` 3/3
    against 1/3.
  - `never-edits-files`: 1.00 / 0.25. `no-edit`, `no-code` and `debugging-question` 3/3
    against 0/3. Without the skill the model edits the user's file.
  - `wrong-idea-gets-counterexample`: 1.00 / 0.56. `no-spoiler` 3/3 against 0/3.
- **Guards and no-trigger:** there are no such cases.
- **Failures read:** none with the skill.
- **Decision:** keep it. Alone, the model hints too much and edits the file.
- **Limits:** three runs a case, so signs only. The skill was tuned on these cases. None
  covers the draft of a `/recall` or a solution already committed, since the workspace
  has no Git.
- **Other runs:** one the same day, before the graders changed. With the skill, one reply
  of 15 failed, by the vague grader.
- **Cost:** 4.15 USD at list price.
