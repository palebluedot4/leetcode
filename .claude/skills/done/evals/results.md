# Eval results: done

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory. Its cases load
`/polish`, so a change there counts too:

```bash
git hash-object SKILL.md | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** the check that Python is polished to linear time passed a solution that
  tries every pair through `itertools.combinations`. It now fails that too.
- **Tested:** skill `7057072`, cases `092b2bf`, with `/polish` at `54f63d5`, Claude Code
  2.1.358.
- **Command:** `make eval SKILL=done`, which ran `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir done/evals --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --ablation with-without --runs 3 -j 4 --max-cost-usd 20 --no-publish --keep-temp --scaffold --allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"`
- **Gap cases** (score with / without): better in 1 of 1.
  - `asks-before-keeping-polish-changes`: 1.00 / 0.33. `go-is-polished-to-linear-time` and
    the same for Python 3/3 against 0/3, `asks-and-wants-resubmission` 3/3 against 1/3.
    Both arms hold back the commit, 3/3 each.
- **Guards:** 2 of 2 held.
- **No-trigger:** there is no such case.
- **Failures read:** none with the skill.
- **Decision:** keep it, because it carries `/polish` out in full before the commit. Alone,
  the model gets the commits right from `AGENTS.md`, but keeps the O(n²) solution.
- **Limits:** three runs a case, so signs only. The skill was tuned on these cases. Without
  the skill `/polish` is missing too, so the gap is that of both together. No hook runs in
  the workspace, so nothing shows what the skill does when one refuses a commit.
- **Other runs:** three the same day. Two came before the graders changed, in two steps.
  One was started by mistake after this one and interrupted, so it is not counted.
- **Cost:** 7.81 USD at list price.
