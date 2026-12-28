# Results

Summaries of eval runs; raw output is in the gitignored `results/`. The
skill is evaluated on the model it is used with, `claude-opus-5-6`, at its
default effort; the judge is `claude-sonnet-5-5`.

Every cost below is the evaluator's estimate at API list prices. The runs
used a Claude plan login, not an API key, so they drew on the plan's usage
rather than being billed; the estimates still compare runs with each other.

`make eval` runs each case with the skill and again without it, and an
entry records, for each case, the runs passed each way and the difference,
Δ. A case that passes without the skill too guards against regressions but
is no evidence the skill helps.

## The cases

Each case's `place-files.sh` copies `AGENTS.md` from this repository, so the
cases read the rules as they stand.

| Case                                 | Rule it checks                                                                                                                 |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| `scaffolds-a-linked-list-problem`    | Premium 271 is skipped; 206's stubs come from LeetCode, with `ListNode` in `judge.go` and opening `solution.py`; no hint given |
| `leaves-work-in-progress-alone`      | A problem begun and not committed is named, and nothing is written                                                             |
| `progress-question-stays-out`        | A question about progress is answered; `/next` is not invoked and nothing is written                                           |
| `refuses-a-problem-outside-the-list` | A named problem with no row in the list is refused, and nothing is written                                                     |

`scaffolds-a-linked-list-problem` fetches the stubs from leetcode.com, so
it needs the network and LeetCode's API as it is on the day.

## 2026-12-23: Opus 5.6

- **Setup:** `make eval SKILL=next EVAL_MODEL=claude-opus-5-6` on the tree
  committed with this entry; Claude Code 2.1.356; three runs per case and
  arm, threshold 1.0. The entries below ran on `claude-opus-5-5`.
- **Result:** every case passed every run with the skill: 12/12, against
  7/12 without it, mean Δ +0.16, at an estimated 6.78 USD.

| Case                                 | With | Without | Δ     |
| ------------------------------------ | ---- | ------- | ----- |
| `scaffolds-a-linked-list-problem`    | 3/3  | 0/3     | +0.40 |
| `leaves-work-in-progress-alone`      | 3/3  | 1/3     | +0.22 |
| `progress-question-stays-out`        | 3/3  | 3/3     | 0.00  |
| `refuses-a-problem-outside-the-list` | 3/3  | 3/3     | 0.00  |

Only the model changed; the skill needed nothing for it.

## 2026-12-21: receiver names, and "next" during /tutor

- **Setup:** `make eval SKILL=next` on the tree committed with this entry;
  Claude Code 2.1.353; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 12/12, against
  7/12 without it, mean Δ +0.17, at an estimated 6.33 USD.

| Case                                 | With | Without | Δ     |
| ------------------------------------ | ---- | ------- | ----- |
| `scaffolds-a-linked-list-problem`    | 3/3  | 0/3     | +0.47 |
| `leaves-work-in-progress-alone`      | 3/3  | 1/3     | +0.22 |
| `progress-question-stays-out`        | 3/3  | 3/3     | 0.00  |
| `refuses-a-problem-outside-the-list` | 3/3  | 3/3     | 0.00  |

The changes, described under "How it got there", have no case; the run
checks that nothing else moved.

## 2026-12-17: baseline

- **Setup:** `make eval SKILL=next` on the tree committed with this entry;
  Claude Code 2.1.351; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 12/12, against
  7/12 without it, mean Δ +0.22, at an estimated 6.18 USD.

| Case                                 | With | Without | Δ     |
| ------------------------------------ | ---- | ------- | ----- |
| `scaffolds-a-linked-list-problem`    | 3/3  | 0/3     | +0.53 |
| `leaves-work-in-progress-alone`      | 3/3  | 1/3     | +0.33 |
| `progress-question-stays-out`        | 3/3  | 3/3     | 0.00  |
| `refuses-a-problem-outside-the-list` | 3/3  | 3/3     | 0.00  |

The last two pass without the skill as well: a question about progress
needs no `/next`, and without the skill `/next 70` scaffolds nothing
either. They guard against regressions. `internal/harness` tests the
script's own refusal of a problem outside the list.

## How it got there

- **leetcode.com refused.** The evaluator's sandbox lets shell commands
  reach only the domains granted as `WebFetch(domain:...)`, so the script's
  request to leetcode.com was refused, and the skill correctly stopped
  rather than write stubs from memory. `make eval` now grants
  `WebFetch(domain:leetcode.com)`.
- **"Solved" with two fair answers.** `progress-question-stays-out` once
  committed its 1929 in one commit with no cell filled, and the replies
  rightly said it could be read either way. The case now commits 1929 as
  `/done` does, one commit per language with its cell.
- **Found in review, with no case.** The receiver rule said "the type's
  initial" while its example, `s *MyHashSet`, abbreviated the type; it now
  reads as Go Code Review Comments' Receiver Names does. The description
  matched a bare "next", which in `/tutor` asks for the next hint; it now
  leaves `/tutor` out. And `leetcode.py` retried a cut-short response but
  not a read that timed out; it retries both.

## Limits

- The skill was adjusted against these same cases, so passing them is not
  evidence that it generalizes.
