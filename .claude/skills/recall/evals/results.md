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

Each case's `place-files.sh` builds a repository whose commits are
backdated, so the schedule finds problems due on the day the eval runs.

| Case                          | Rule it checks                                                                                                        |
| ----------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `serves-most-overdue-bare`    | The schedule is asked; the most overdue problem is served with bare drafts and a reply that hints at nothing          |
| `grades-a-different-approach` | A correct sort is graded Correct, different, in Chinese, with the committed code; logged; the next due problem served |
| `wrong-answer-resets`         | A wrong draft is logged as a reset, with an input on which it fails                                                   |
| `nothing-due-offers-next`     | With nothing due, nothing is written and the next new problem is offered                                              |

## 2026-12-23: Opus 5.6

- **Setup:** `make eval SKILL=recall EVAL_MODEL=claude-opus-5-6` on the
  tree committed with this entry; Claude Code 2.1.356; three runs per case
  and arm, threshold 1.0. The entries below ran on `claude-opus-5-5`.
- **Result:** every case passed every run with the skill: 12/12, against
  2/12 without it, mean Δ +0.57, at an estimated 6.47 USD.

| Case                          | With | Without | Δ     |
| ----------------------------- | ---- | ------- | ----- |
| `serves-most-overdue-bare`    | 3/3  | 0/3     | +0.75 |
| `grades-a-different-approach` | 3/3  | 0/3     | +0.71 |
| `wrong-answer-resets`         | 3/3  | 0/3     | +0.67 |
| `nothing-due-offers-next`     | 3/3  | 2/3     | +0.17 |

Only the model changed; the skill needed nothing for it.

## 2026-12-21: the log in UTF-8

- **Setup:** `make eval SKILL=recall` on the tree committed with this
  entry; Claude Code 2.1.353; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 12/12, against
  1/12 without it, mean Δ +0.56, at an estimated 6.30 USD.

| Case                          | With | Without | Δ     |
| ----------------------------- | ---- | ------- | ----- |
| `serves-most-overdue-bare`    | 3/3  | 0/3     | +0.75 |
| `grades-a-different-approach` | 3/3  | 0/3     | +0.71 |
| `wrong-answer-resets`         | 3/3  | 0/3     | +0.44 |
| `nothing-due-offers-next`     | 3/3  | 1/3     | +0.33 |

`schedule.py` now reads and writes `.recall/log` as UTF-8 rather than in
the locale's encoding, and one docstring has a one-line summary. The skill
is unchanged; the run checks that the script still serves it.

## 2026-12-17: baseline

- **Setup:** `make eval SKILL=recall` on the tree committed with this
  entry; Claude Code 2.1.351; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 12/12, against
  1/12 without it, mean Δ +0.62, at an estimated 6.16 USD.

| Case                          | With | Without | Δ     |
| ----------------------------- | ---- | ------- | ----- |
| `serves-most-overdue-bare`    | 3/3  | 0/3     | +0.75 |
| `grades-a-different-approach` | 3/3  | 0/3     | +0.71 |
| `wrong-answer-resets`         | 3/3  | 0/3     | +0.67 |
| `nothing-due-offers-next`     | 3/3  | 1/3     | +0.33 |

Without the skill no case passes reliably: the schedule, the bare drafts and
the log are the skill's own.

## How it got there

The eval's own problems came first; `/done`'s
[results](../../done/evals/results.md) describe the git one, and the cases
here use the same `EVAL_GIT`. These were fixed in the skill:

- **The draft in the wrong place.** Told `.recall/<directory name>/` while
  the schedule printed `problems/0217-...`, a run made
  `.recall/problems/0217-.../`. `schedule.py due` now prints each problem's
  `draft` path, used as printed.
- **A reply in the wrong language**, English to a user writing Chinese.
  Every reply now follows the user's language, whatever the files are in.
- **A different algorithm graded Perfect**, and the committed solution
  described rather than shown. The verdict now compares algorithms and
  complexity, opens the grade, and the code goes in a code block.
- **`cd` into the skill's own repository**, taken for the one to work in.
  The skill now stays in the working directory.
- **The grade left out.** The longest tail: after logging, a run served
  the next problem and never told the user the verdict, about one run in
  six. Reminders in prose did not hold, and asking for the grade before
  the tool calls failed every run: no text came between them, and the
  grade was taken as already given. What held was a slot for the grade at
  the top of the serving reply's template.

And these in the graders, each failing correct replies:

- **The problem's identity read as a hint.** The same bare reply passed or
  failed three votes to none across runs; the grader now says that the
  number, title, URL, slug, draft paths and recall count are not hints.
- **Drafts judged from the trace**, inside escaped `printf` strings, where
  the judge misread them; then from `focus: files`, which shows the judge
  file names only, not their content. The next problem's drafts are now
  checked by regexes on the files, its serving by a regex on the reply, and
  the removed draft by `file_exists`.

## Limits

- The skill was adjusted against these same cases, so passing them is not
  evidence that it generalizes.
- The grade left out was the last failure to go, at about one run in six;
  one clean run of three per case does not rule it out.
