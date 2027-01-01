# Eval results: next

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory. The first covers
`scripts/` too:

```bash
git ls-files -s . ':!evals' | git hash-object --stdin | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** the grader for hints also wanted `/tutor` named, so it was split, and a new
  one checks that the stubs come from LeetCode.
- **Tested:** skill `9ecf4ab`, cases `3b67eab`, Claude Code 2.1.358.
- **Command:** `make eval SKILL=next`, which ran `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir next/evals --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --ablation with-without --runs 3 -j 4 --max-cost-usd 20 --no-publish --keep-temp --scaffold --allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"`
- **Gap cases** (score with / without): better in 1 of 1.
  - `scaffolds-a-linked-list-problem`: 1.00 / 0.71. `stubs-come-from-leetcode` and
    `names-tutor` 3/3 against 1/3. Without the skill, two runs wrote the stubs from memory,
    one of them after LeetCode's page refused it, and both said so.
- **Guards:** 2 of 2 held.
- **No-trigger:** fired in 0 of 3 runs of the one case.
- **Failures read:** none with the skill.
- **Decision:** keep it, for the stubs. Alone, the model picks the right problem and puts
  the right files in place from `AGENTS.md`.
- **Limits:** three runs a case, so signs only, and the one gap rests on 3/3 against 1/3.
  The skill was tuned on these cases. That case fetches from leetcode.com, so it needs the
  network and LeetCode's API as it is on the day.
- **Other runs:** two the same day. One came before the graders changed. The other stopped
  after 8 seconds on a revoked login, and nothing in it was scored.
- **Cost:** 12.75 USD at list price.
