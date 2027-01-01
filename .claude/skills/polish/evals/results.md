# Eval results: polish

The latest run only; Git has the earlier ones. It is stale if its model is no longer the
default or its hashes differ from these, run in the skill's directory. The first covers
`references/` too:

```bash
git ls-files -s . ':!evals' | git hash-object --stdin | cut -c1-7
git ls-files -s evals ':!evals/results.md' | git hash-object --stdin | cut -c1-7
```

## 2027-01-01: keep

- **Why now:** `AGENTS.md`, which the cases copy, got shorter, and
  `names-locals-with-words` became a guard, since the model names the local by itself.
- **Tested:** skill `54f63d5`, cases `335a46c`, Claude Code 2.1.358.
- **Command:** `make eval SKILL=polish`, which ran `CLAUDE_CODE_EFFORT_LEVEL=medium claude plugin eval .claude/skills --eval-dir polish/evals --model claude-opus-5-6 --judge-model claude-sonnet-5-6 --ablation with-without --runs 3 -j 4 --max-cost-usd 20 --no-publish --keep-temp --scaffold --allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"`
- **Gap cases** (score with / without): better in 4 of 4. In each, `ends-with-resubmit`,
  which wants the skill's own last line, is 3/3 against 0/3; what else differs:
  - `drops-an-uncertain-size-hint`: 1.00 / 0.62. `cites-size-hints` 3/3 against 0/3. The
    hint itself also went in 2 of 3 runs without the skill.
  - `modernizes-both-files`: 1.00 / 0.80. `linear-time` 3/3 against 0/3.
  - `names-fields-for-their-meaning`: 1.00 / 0.78. `go-entry-field-is-value` 3/3 against
    0/3.
  - `one-name-one-meaning`: 1.00 / 0.78. Nothing else that three runs can show:
    `python-counts-down-with-reversed` is 3/3 against 2/3.
- **Guards:** 4 of 4 held.
- **No-trigger:** fired in 0 of 3 runs of the one case.
- **Failures read:** none with the skill.
- **Decision:** keep it, for the better algorithm, the field names and the sources.
- **Limits:** three runs a case, so signs only. The skill was tuned on these cases. The
  workspace has no `make check`, which in real use catches lint that the skill misses. The
  graders check that a change has a source, not that the source exists. They are regular
  expressions, because the judge answers in one word and its votes split on the same
  report; keep what is left to it to one condition.
- **Other runs:** two the same day. One came before `AGENTS.md` got shorter. The other was
  started by mistake after this one and interrupted, so it is not counted.
- **Cost:** 15.10 USD at list price.
