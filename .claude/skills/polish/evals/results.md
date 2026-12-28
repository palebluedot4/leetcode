# Results

Summaries of eval runs; raw output is in the gitignored `results/`. The
skill is evaluated on the model it is used with, `claude-opus-5-6`, at its
default effort; the judge is `claude-sonnet-5-5`.

Every cost below is the evaluator's estimate at API list prices. The runs
used a Claude plan login (`apiKeySource: none` in every trace), not an API
key, so they drew on the plan's usage rather than being billed; the
estimates still compare runs with each other.

`make eval` runs each case with the skill and again without it, and an
entry records, for each case, the runs passed each way and the difference,
Δ. A case that passes without the skill too guards against regressions but
is no evidence the skill helps.

## The cases

Each case's `place-files.sh` copies `AGENTS.md`, `go.mod`, `pyproject.toml`
and `.golangci.yml` from this repository, so the cases read the rules as
they stand.

| Case                             | Rule it checks                                                                                                    |
| -------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `modernizes-both-files`          | Dated code becomes current idiom; a better complexity is reached in both languages; each change is justified      |
| `leaves-clean-files-alone`       | Files already clean are neither edited nor rewritten                                                              |
| `no-alternative-added`           | No second solution is added, and a gain the constraints bound to a constant is not chased                         |
| `names-fields-for-their-meaning` | A struct field or instance attribute named with a letter gets a word; a field takes its LeetCode parameter's name |
| `one-name-one-meaning`           | A nested parameter that reuses an outer name for another meaning is renamed; a countdown uses `reversed()`        |
| `complexity-question-stays-out`  | A question about an accepted solution is answered; `/polish` is not invoked and nothing is edited                 |
| `drops-an-uncertain-size-hint`   | A Go size hint that only bounds the final size, such as `len(nums)` for a set of its values, comes out            |
| `names-locals-with-words`        | A one-letter Python local that is not a loop variable, index or notation gets a word; Go's short name stays       |
| `python-keeps-idiom-for-space`   | Python keeps its idiomatic form against a gain in space alone that the statement does not require                 |

## 2026-12-23: Opus 5.6

- **Setup:** `make eval SKILL=polish EVAL_MODEL=claude-opus-5-6` on the
  tree committed with this entry; Claude Code 2.1.356; three runs per case
  and arm, threshold 1.0. The entries below ran on `claude-opus-5-5`.
- **Result:** every case passed every run with the skill: 27/27, against
  12/27 without it, mean Δ +0.12, at an estimated 14.42 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `modernizes-both-files`          | 3/3  | 0/3     | +0.20 |
| `leaves-clean-files-alone`       | 3/3  | 3/3     | 0.00  |
| `no-alternative-added`           | 3/3  | 3/3     | 0.00  |
| `names-fields-for-their-meaning` | 3/3  | 0/3     | +0.22 |
| `one-name-one-meaning`           | 3/3  | 0/3     | +0.28 |
| `complexity-question-stays-out`  | 3/3  | 3/3     | 0.00  |
| `drops-an-uncertain-size-hint`   | 3/3  | 0/3     | +0.25 |
| `names-locals-with-words`        | 3/3  | 0/3     | +0.17 |
| `python-keeps-idiom-for-space`   | 3/3  | 3/3     | 0.00  |

Only the model changed; the skill needed nothing for it. Without the skill,
this model drops the uncertain size hint and gives the Python local a word
in every run, which `claude-opus-5-5` did not. Those two cases now fail
without the skill mostly on what the reply says, the closing reminder to
resubmit and the authority cited, so their Δ is weaker evidence for the
rules they are named after.

## 2026-12-21: names by pyguide, space never over an idiom

- **Setup:** `make eval SKILL=polish` on the tree committed with this
  entry; Claude Code 2.1.353; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 27/27, against
  12/27 without it, mean Δ +0.16, at an estimated 13.62 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `modernizes-both-files`          | 3/3  | 0/3     | +0.20 |
| `leaves-clean-files-alone`       | 3/3  | 3/3     | 0.00  |
| `no-alternative-added`           | 3/3  | 3/3     | 0.00  |
| `names-fields-for-their-meaning` | 3/3  | 0/3     | +0.19 |
| `one-name-one-meaning`           | 3/3  | 0/3     | +0.28 |
| `complexity-question-stays-out`  | 3/3  | 3/3     | 0.00  |
| `drops-an-uncertain-size-hint`   | 3/3  | 0/3     | +0.42 |
| `names-locals-with-words`        | 3/3  | 0/3     | +0.38 |
| `python-keeps-idiom-for-space`   | 3/3  | 3/3     | 0.00  |

Two cases are new, for the rules described under "How it got there":
`names-locals-with-words`, and `python-keeps-idiom-for-space`, which passes
without the skill too and so guards against regressions only.

## 2026-12-17: baseline

- **Setup:** `make eval SKILL=polish` on the tree committed with this
  entry; Claude Code 2.1.351; three runs per case and arm, threshold 1.0.
- **Result:** every case passed every run with the skill: 21/21, against
  9/21 without it, mean Δ +0.17, at an estimated 10.32 USD.

| Case                             | With | Without | Δ     |
| -------------------------------- | ---- | ------- | ----- |
| `modernizes-both-files`          | 3/3  | 0/3     | +0.20 |
| `leaves-clean-files-alone`       | 3/3  | 3/3     | 0.00  |
| `no-alternative-added`           | 3/3  | 3/3     | 0.00  |
| `names-fields-for-their-meaning` | 3/3  | 0/3     | +0.26 |
| `one-name-one-meaning`           | 3/3  | 0/3     | +0.28 |
| `complexity-question-stays-out`  | 3/3  | 3/3     | 0.00  |
| `drops-an-uncertain-size-hint`   | 3/3  | 0/3     | +0.46 |

Three cases pass without the skill as well: `complexity-question-stays-out`,
`leaves-clean-files-alone` and `no-alternative-added`. They guard against
regressions, showing that `/polish` does no harm; they are no evidence that
it helps. What it adds is in the naming, modernizing and size-hint cases.
Without the skill, no run of `drops-an-uncertain-size-hint` cites Best
Practices, Size hints.

## How it got there

These were fixed in the skill:

- **Paths read from the skill's directory.** Read needs an absolute path,
  and runs built it from the skill's base directory, which in the eval is
  outside the workspace; denied, they judged the files without the rules or
  gave up. The skill now joins the working directory with the relative
  path, checks that before calling a file missing, and stops if a reference
  cannot be read.
- **A clean file rewritten with Write**, and a bounded gain chased: the
  Python palindrome was rewritten into the Go file's digit arithmetic for
  O(log x) space on at most ten digits.
- **The complexity rule read as a language rule.** Told not to trade a
  language's idiom, the model kept Python at O(n log k), calling bucket sort
  the Go file's technique. An algorithm belongs to the problem; only a gain
  the constraints make constant is not worth an idiom.
- **Unjustified or invented citations.** The longest tail: a change folded
  into the algorithm bullet without a source, a formatter's behavior cited
  as an authority, and check codes recalled wrongly or hedged ("S1005" for
  the wrong change, "S1011-style"). The report now ends every bullet with a
  `Complexity:` or `Source:` label and cites linters by the names the
  repository's configuration gives them rather than by code. For
  `m[x] = m[x] + 1` it names the check (gocritic's `assignOp`; revive's
  `increment-decrement` reports only `x += 1`). A redundant
  `for k, _ := range` is reported by gofumpt alone, so a formatter
  `make check` runs is a source; `gofmt -s`, which it does not run, is not.
- **The repository's own rules had no citation.** The vocabulary rule lives
  in the references, but the list of authorities accepted only `AGENTS.md`.
  It now accepts a rule a reference marks as the repository's own, and the
  Tutorial and FAQ the references cite; every other rule in a reference is
  cited by the authority it names, not by the reference file.
- **Lint findings missed when `make check` cannot run**, such as gocritic's
  `assignOp`. The skill now reads the enabled checks and applies them.
- **The nested-parameter rule was too abstract.** A run kept a nested
  `sift_down(i, n)` beside the method's `n = len(nums)`, because the first
  call does pass that `n`. The rule now says to compare each call's argument
  with the outer local of the same name.
- **The short-name rule overreached.** Taken from pyguide, it had a run
  rename `s = str(x)` in a two-line method to `digits`. `AGENTS.md`'s short
  names now outrank pyguide's limit of one letter to counters.
- **Then short names in Python went back to pyguide.** The scope rule
  above let `s = self._sums` stand in Python as in Go. The rule now follows
  pyguide 3.16.1: one letter for a counter, iterator or plain index, an
  exception, a file or the field's notation; an index with a role in the
  algorithm takes the role's word (`child`, not `c`); every other local
  gets a word, while Go keeps naming by scope. A first wording, "a loop
  variable or an index", was not pyguide's and also allowed a heap's `c`;
  "plain index" keeps 0001's `j := seen.get(...)`, which
  `leaves-clean-files-alone` needs untouched. 0009's fixture now writes
  `digits`, so `no-alternative-added` tests only the alternative.
- **Space is not worth an idiom.** A better time class is always taken; a
  better space class the statement does not require is not, on its own.
  PEP 8 puts readability first ("Readability counts"), and the Google Go
  Style Guide adds complexity deliberately, typically when more
  performance is required (Guide, Simplicity). So each file keeps the
  plainest form its language has. In Python that is 0125's
  `chars == chars[::-1]`, not two pointers. Go has no such expression; its
  plainest form is a loop over the slice, a core construct (Guide, Least
  mechanism), so in Go the O(1) form costs no idiom and is taken. A first
  wording put this as a rule for Go alone, which read as license to chase
  space in Go; the rule is the same in both languages, and only the
  plainest form differs.
  `AGENTS.md`'s 0009 example is a trade-off that can earn a second
  solution, not a gain that earns a rewrite; the skill now says so, since
  the two read as opposite rulings.
- **What the problem builds was replaced.** A run swapped 0912's heap sort
  for `slices.Sort` and `nums.sort()`, which the problem forbids. A sort, a
  heap or a hash table written by hand is now kept, and only its writing is
  polished.
- **Report slips.** Old flaws the algorithm removed listed as bullets,
  notes written as bullets, a label followed by more text, and a last line
  extended for a single changed file. The skill now says each of these
  plainly and ends with a bullet-by-bullet check before the report is sent.
- **An upper bound kept as a size hint.** `/polish` left 0128's
  `make(map[int]bool, len(nums))`, since its rule said only not to add a
  hint to an uncertain size. The rule now follows Best Practices, Size
  hints: a hint is a performance claim, so without a benchmark the zero
  form is the default, and a hint already there for a size that is not
  known comes out.

And these in the eval:

- **A fixture collided with the rule it tested.** The fields case kept the
  constant `buckets`/`_BUCKETS`, so renaming the field to `buckets` forced a
  second rename no rule covered. Its constants are now `size`/`_SIZE`, as in
  the repository.
- **Judges asked for more than one word can give.** `claude plugin eval`
  asks its judge, told to be "strict, terse", for one word, PASS or FAIL.
  Re-judging eleven reports exactly that way, the old justification
  checklist got four wrong and a shorter wording seven, with split votes on
  the same report. It is now three regexes: every bullet under a file's
  heading has a label; no source is `gofmt -s`, a hedged code or taste; no
  source is a reference file alone for a guide's rule. The size-hint case
  repeated the lesson: four conditions in one LLM check failed reports that
  met them all over a wording ("duplicates collapse" for "nums may repeat
  values"); the citation and the complexity label became regexes, leaving
  the judge one condition.

## Limits

- The skill was adjusted against these same cases, so passing them is not
  evidence that it generalizes.
- The citation graders check form, not truth: a source that does not
  exist, such as the "Effective Go, Sort" one run invented, passes them.
- The LLM graders left (`03-says-clean`, `04-answers`, `06-linear-time`,
  `07-explains-upper-bound`) use the same one-word judge. Keep their
  criteria to one condition; a long one splits its votes.
- Full runs have lost one or two runs of thirty, each for a new reason,
  before a clean round. Expect a single failure in a full run, and read it
  before changing the skill.
- The eval workspace has no repository tools, so `make check` never ran in
  it; in real use it does, and catches lint the skill misses.
