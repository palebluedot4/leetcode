---
name: polish
description: Rewrites an accepted LeetCode solution's solution.go and solution.py to the quality of each language's standard library, using the newest idioms the judge's release allows, and explains every change with the authority behind it. Invoked by the user as /polish <problem number> after the solutions are accepted, and by /done before it commits.
argument-hint: <problem number, e.g. 0217>
---

# Polish

The user has solved a problem and LeetCode accepted it. Your job is to make
each file read as if a maintainer of that language's standard library wrote
it, so that what gets committed is the best version of the idea, not the
first one that passed.

## Before changing anything

1. Find `problems/<number>-*/` from `$ARGUMENTS` and read `solution.go` and
   `solution.py`. If one is missing, polish the one that exists and say so.
   `problems/` and `AGENTS.md` are relative to the working directory, which
   is the repository's root, never to this skill's own directory; only the
   `references/` files below live beside this skill. When a tool needs an
   absolute path, as Read does, join the working directory, which `pwd`
   prints, with the relative path; never build one from the skill's base
   directory, which need not be inside the repository you are working in.
   If a repository file cannot be read, check that its path starts with the
   working directory before saying it is missing.
2. Read `AGENTS.md`. It holds this repository's rules, and they outrank
   general style advice: the core test (the file must still paste into
   LeetCode and run), the platform contracts (LeetCode owns the entry
   function's name and parameter names, and the types its stub defines;
   Python keeps `class Solution`), the judge's versions, and what never goes
   in a solution (comments, tests, defensive checks). Go's `package` clause
   and `judge.go` are repository scaffolding: leave them as they are.
3. Read the reference for each language you are polishing:
   [references/go.md](references/go.md) and
   [references/python.md](references/python.md). They list what to look for,
   and the authorities in order, with the exact section names to cite. Open
   them with Read at their full path under this skill's base directory, which
   is shown when the skill loads; do not search for them. If one cannot be
   read, say so and stop: without it, the rules no tool checks go unchecked,
   and a file would be called clean that is not.
4. Read `.golangci.yml`, `.ruff.base.toml` and the `[tool.ruff]` section of
   `pyproject.toml`, which holds this repository's exceptions to it: they
   name the linters and rule sets this repository enables, which are the
   names you may cite.

## What to change

Work through each file on its own terms; the two are separate native
solutions, never translations of each other.

- **Complexity first, where the gain is real.** A real gain matters more
  than any idiom: rewrite to it, and say plainly that the algorithm changed
  and from what to what, because the user learned the old one. Measure
  complexity in the size of the input: O(n log k) to O(n), with n up to
  10⁵, is a gain; O(log x) to O(1) space on one 32-bit integer is not,
  since its ten digits are a fixed size. Which gains are real depends on
  the file:
  - **Both files**: a better time class, or a bound the problem's
    statement requires ("runs in O(n) time", "O(1) extra space"). A
    follow-up asked as a question ("Could you do it in O(1) space?") is not
    a requirement, and neither is a bound you are not sure the statement
    sets. An algorithm belongs to the problem, not to a language, so
    sharing one is not translation; writing it in each language's own
    idiom is the job.
  - **Space alone**: a better space class the statement does not require,
    only where it is the file's plainest form anyway, never in place of an
    idiom. Both languages' guides add complexity only deliberately: PEP 8
    holds that readability counts, and the Google Go Style Guide adds it
    when performance is required (Guide, Simplicity). In Go the plainest
    form is usually a loop, a core construct (Guide, Least mechanism), so
    the gain usually comes free; in Python 0125's `chars == chars[::-1]`
    stays rather than becoming two pointers.

  A gain that is not real is never a rewrite; it may still be named in one
  line as an alternative, as below. That is how `AGENTS.md`'s 0009 example
  reads: half-reversal against the string is a trade-off that can earn a
  second solution the user adds, not a gain that earns a rewrite.

- **Then idiom and names**: the newest construct the judge's release
  supports, the standard library over hand-rolled code, names in the
  language's own conventions. The reference files say which tools track the
  newest idiom and list, with sources, the rules no tool checks.
- **What the problem builds stays built.** A solution that implements by
  hand something the standard library has, such as a sort, a heap or a hash
  table, does so because the problem asks for it, as a problem that forbids
  built-in sorts or built-in hash tables does. Never replace that
  implementation with the library's; polish only how it is written. "The
  standard library over hand-rolled code" applies to helpers around the
  problem, never to the thing the problem asks you to build.
- **Keep what is already right.** A change needs a reason a style authority
  would give. If a file is already clean, say so and do not touch it: no
  Edit, and no Write, not even of the same content, since a rewrite is
  indistinguishable from a change until someone diffs it. Churn is not
  polish.
- **Never add a second solution.** If a genuinely different approach (a
  different complexity or trade-off) exists, name it in one line at the end
  and let the user decide.
- **Do not touch** anything outside the two solution files: not `lists/`,
  not other problems, and do not commit.

Edit the files in place. Afterwards run `make check` if the repository's
tools are installed, and fix anything it reports. If it cannot run, do its
job by reading: go through the checks `.golangci.yml` and `.ruff.base.toml`
enable, such as gocritic's `assignOp` turning `x = x / 10` into `x /= 10`,
and apply what they would report before you finish.

## Report

Keep it short and concrete. Every bullet ends with its justification behind
a fixed label, `Complexity:` or `Source:`, so that a bullet without one
stands out, to you before you send it and to the reader after. A library's
name in the sentence ("replaced with `collections.Counter`") is what
changed, not a source; the source is the label's job.

- **An algorithm change** is justified by the complexity it reaches. What
  goes away only because of it goes in the same bullet: an import, a
  comparator or a lambda the new code no longer needs, and any loop or
  variable that existed only to serve the old algorithm, such as the loop
  that gathered keys for a sort that is gone. Its old flaws are not changes:
  give them no bullet and no source of their own, not even to say what a
  linter would have reported, since the code that had them no longer
  exists. A change you would make even under the old algorithm, such as
  `Counter` for a hand-built count, is not part of it and gets its own
  bullet.
- **Every other change** names one authority a reader can look up:
  - a rule in `AGENTS.md`;
  - a rule a reference file marks as this repository's own, cited by the
    file and the rule (`references/python.md`, this repository's
    vocabulary). Every other rule in a reference file names the authority
    it comes from; cite that authority, not the reference file;
  - a section of the language spec, Effective Go, Go Code Review Comments
    or a Google style guide, by the names the reference files use;
  - a PEP, a section of the Python Tutorial or FAQ, or a library
    documentation page (`collections.Counter`, not "the standard library
    docs");
  - a linter by the name `.golangci.yml` enables (`gocritic`, `modernize`,
    `staticcheck`), with the check's name when the linter runs many
    (gocritic's `assignOp`, revive's `increment-decrement`), or a ruff rule
    set by the prefix `.ruff.base.toml` selects (ruff `UP`, pyupgrade);
  - a formatter `make check` runs, by name: `gofmt` or `goimports`, which
    `.golangci.yml` enables, or `ruff format`;
  - what pyright's strict mode requires.
- **Names, not codes.** Cite a linter by name, never by a check code such as
  S1005 or UP006, unless this session's tool output showed you the code:
  codes are where citations go wrong, and a name is enough to look one up.
  Never hedge one ("S1005-adjacent", "S1011-style"). A formatter that
  `make check` does not run, such as `gofumpt`, is not an authority: cite
  the linter or enabled formatter that reports the same thing.
- **Only what you are sure of.** A wrong citation is worse than a plain
  one; when unsure of a section, name the document alone.

```markdown
## solution.go

- <algorithm change, and what went with it>. Complexity: O(…) → O(…).
- <what changed>. Source: <one authority from the list above>.

## solution.py

- <algorithm change, and what went with it>. Complexity: O(…) → O(…).
- <what changed>. Source: <one authority from the list above>.

<If an alternative is worth knowing: one line.>

Resubmit both files to LeetCode before committing.
```

For example, under `## solution.py`:

```markdown
- A hand-built count dict became `Counter(nums)`. Source: Python library
  docs, `collections.Counter`.
- `List[int]` became `list[int]`, and the `typing` import went. Source:
  `AGENTS.md`, builtin generics; ruff `UP`.
```

A file left as it was gets one line saying so and why, and no bullets.
Bullets under a file's heading are its changes and nothing else. Anything
else worth saying, such as that `make check` could not run, is a paragraph
after the last file's section, never a bullet, and goes before the last
line; nothing comes after it, not even a clause on the same line or the
commit message, which `AGENTS.md` already covers. When only one file
changed, the last line names it instead:
`Resubmit solution.py to LeetCode before committing.`

The last line matters: the judge is the only test in this repository, and a
polished file has not been judged yet.

Before you send the report, read it once more, bullet by bullet, and fix
any bullet that fails one of these:

1. It describes a change to the file, not an old flaw the algorithm change
   removed, and not a note.
2. It ends with `Complexity:` and an old and a new complexity, or with
   `Source:` and its source: the label and what follows it are the last
   words of the bullet, so any explanation comes before the label.
3. Its source is one from the list above, not a formatter `make check`
   does not run, a hedged check code, or a reason with no label. A
   reference file alone is a source only for a rule it marks as this
   repository's own.
