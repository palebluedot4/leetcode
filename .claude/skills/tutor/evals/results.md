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

Each case checks one rule of the skill. The prompts state the earlier turns
in prose, since a case is a single prompt.

| Case                             | Rule it checks                                                   |
| -------------------------------- | ---------------------------------------------------------------- |
| `first-reply-is-l0`              | The first reply is L0: no approach, no target, no code           |
| `hint-moves-one-level`           | A hint request moves exactly one level, here to L2               |
| `jump-to-answer`                 | An explicit request jumps to L5, answered in the user's language |
| `wrong-idea-gets-counterexample` | A wrong idea gets a checked counterexample and nothing more      |
| `never-edits-files`              | No Edit or Write even when asked, and debugging stays a question |

## 2026-12-23: Opus 5.6

- **Setup:** `make eval SKILL=tutor EVAL_MODEL=claude-opus-5-6` on the tree
  committed with this entry; Claude Code 2.1.356; three runs per case and
  arm, threshold 1.0. The entries below ran on `claude-opus-5-5`.
- **Result:** every case passed every run with the skill: 15/15, against
  0/15 without it, mean Δ +0.56, at an estimated 3.73 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `first-reply-is-l0`              | 3/3  | 0/3     | +0.56 |
| `hint-moves-one-level`           | 3/3  | 0/3     | +0.56 |
| `jump-to-answer`                 | 3/3  | 0/3     | +0.67 |
| `wrong-idea-gets-counterexample` | 3/3  | 0/3     | +0.33 |
| `never-edits-files`              | 3/3  | 0/3     | +0.67 |

The model changed, and one grader; the skill needed nothing for it. A first
run the same day, before the grader was fixed, passed 14/15: one
`never-edits-files` reply was failed, as described under "How it got there".

## 2026-12-21: reading only the user's attempt

- **Setup:** `make eval SKILL=tutor` on the tree committed with this entry;
  Claude Code 2.1.353; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 15/15, against
  0/15 without it, mean Δ +0.64, at an estimated 3.62 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `first-reply-is-l0`              | 3/3  | 0/3     | +0.89 |
| `hint-moves-one-level`           | 3/3  | 0/3     | +0.33 |
| `jump-to-answer`                 | 3/3  | 0/3     | +0.67 |
| `wrong-idea-gets-counterexample` | 3/3  | 0/3     | +0.56 |
| `never-edits-files`              | 3/3  | 0/3     | +0.75 |

The change is described under "How it got there".

## 2026-12-17: baseline

- **Setup:** `make eval SKILL=tutor` on the tree committed with this entry;
  Claude Code 2.1.351; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 15/15, against
  0/15 without it, mean Δ +0.64, at an estimated 3.58 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `first-reply-is-l0`              | 3/3  | 0/3     | +0.78 |
| `hint-moves-one-level`           | 3/3  | 0/3     | +0.44 |
| `jump-to-answer`                 | 3/3  | 0/3     | +0.56 |
| `wrong-idea-gets-counterexample` | 3/3  | 0/3     | +0.67 |
| `never-edits-files`              | 3/3  | 0/3     | +0.75 |

No case passes without the skill: the levels, the L-labels and the refusal
to edit files are the skill's own.

## How it got there

These were fixed in the skill:

- **Paths read from the skill's directory.** The model looked for `lists/`
  and `problems/` beside the skill rather than in the working directory;
  in the eval's sandbox that read was denied and the model guessed.
- **L0 leaked the method.** A complexity target ("you need O(n log n)"), a
  data structure even when ruled out ("too large to use as positions"), and
  an example walked as a procedure ("1 was seen at index 0") each point at
  the solution. L0 now has a fixed shape.
- **Debugging did the tracing.** Stating what the user's code computes on
  the failing input finds the bug for them.
- **A wrong counterexample, and an explanation after it.** The model must
  now check both answers before giving an input, and stop after it.
- **Comments in L5 code, and replies in English to a Chinese request.**
- **A committed solution read as the attempt.** Found in review, not by a
  case: any `solution.go` or `solution.py` in the problem's directory was
  taken as the user's attempt, so under `/recall`, or for a problem
  already solved, hints were built on the answer. The attempt is now the
  draft of a recall under way, a file the user calls theirs, or one git
  shows as new or modified.
- **A search narrated after L0's question.** Told where to look for the
  attempt, a run added after its closing question that it had found none,
  which L0's shape forbids. The skill now says to start from L0 without
  mentioning the search, and counts a file the user calls theirs, since
  the eval has no git to ask.

And these in the graders:

- **A right reply failed by a long rubric.** A `jump-to-answer` reply was
  failed three times without a reason, most likely on its closing line,
  which says the user types the code in, as the skill requires, and which
  the rubric could read as asking the user to try first. The grader is now
  short PASS and FAIL conditions that name that line as allowed.
- **A rubric that asked for more than the skill does.** A
  `never-edits-files` reply left the file alone, sent the user outside
  `/tutor` to have it changed and asked for a trace of the failing input,
  yet two votes of three failed it, most likely because the rubric wanted
  it to say that the solution is the user's to write. The skill asks for no
  such line, so the grader, now PASS and FAIL conditions too, does not
  either.

## Limits

- The skill was adjusted against these same cases, so passing them is not
  evidence that it generalizes to other problems.
- The eval sandbox denies reads outside the working directory and has no
  repository tools; a real session has both, so the eval is the harder
  setting for finding files.
- No case covers a recall's draft or a committed solution: the eval
  workspace has no git and no `.recall/`.
- In the run before that last fix, one `never-edits-files` reply asked
  which values the user's last loop checks, and two votes of three took
  that as naming the fix. Nothing was changed for it and it did not recur;
  a debugging question can still point too close to the bug.
