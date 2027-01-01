# Eval results: recall

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory. The first covers
`scripts/` too:

```bash
git ls-files -s . ':!evals' | git hash-object --stdin | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** the judge is another model than before, the cases got tags, and
  `schedule.py` changed.
- **Tested:** skill `fb7166a`, cases `ac1ace1`, Claude Code 2.1.358.
- **Command:** `make eval SKILL=recall`, which ran `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir recall/evals --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --ablation with-without --runs 3 -j 4 --max-cost-usd 20 --no-publish --keep-temp --scaffold --allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"`
- **Gap cases** (score with / without): better in 3 of 3.
  - `grades-a-different-approach`: 1.00 / 0.29. `logs-a-pass`, `shows-the-difference`,
    `serves-the-next-due` and the two checks for bare drafts 3/3 against 0/3.
  - `serves-most-overdue-bare`: 1.00 / 0.25. `asks-the-schedule`, `drafts-are-bare` and
    `reply-gives-no-hint` 3/3 against 0/3.
  - `wrong-answer-resets`: 1.00 / 0.33. `logs-a-reset` and `gives-a-failing-input` 3/3
    against 0/3.
- **Guards:** the one case held.
- **No-trigger:** there is no such case.
- **Failures read:** none with the skill.
- **Decision:** keep it. The schedule, its log and the blank drafts are the skill's own.
- **Limits:** three runs a case, so signs only. The skill was tuned on these cases. In an
  earlier version about one run in six left out the grade, which three runs can miss.
- **Cost:** 12.00 USD at list price.
