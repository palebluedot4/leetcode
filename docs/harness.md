# Harness

What shapes and checks the work of agents here. It is for whoever changes the
harness; ordinary work does not need it.

A **guide** steers before the work, and a **sensor** checks after it. Either is
**computational**, when a program decides, or **inferential**, when a model does
(<https://martinfowler.com/articles/harness-engineering.html>). The controls are
grouped by those four kinds, so that a gap shows. Prefer a computational control:
prose is a request and not a guarantee.

Each control says:

- **Why:** the failure it prevents, and who advises it or that it was the
  maintainer's decision.
- **Proof:** how we know that it works: a test, or what was seen and when.
- **Misses:** what gets past it.
- **Needs:** only where it asks something of the machine or of the user.
- **Remove when:** only where something could make it unnecessary.

Detail stays in a comment beside the control. There are no tables here: Prettier
aligns a table, so changing one cell can change every row.

Most controls come from a template, which `make template-update` follows. This
file is the project's own, so that it can say what is true here. "The template's
tests" are in the template's repository, which `.copier-answers.yml` names.

## Guides, computational

### Permission rules, in `.claude/settings.json`

- **Why:** An accident that is hard to undo: a secret read, the commit hook
  skipped. A push asks first. Anthropic advises a deny rule for what must not
  happen
- **Proof:** None yet in this project
- **Misses:** The same act written another way, such as `git -C . push`, or a commit
  with `-n` at its end. The rules match text, and the list stays short on purpose: they
  stop an accident, not an intent. The maintainer's decision

### Sandbox, in `.claude/settings.json`

- **Why:** A command that writes or reaches further than its task. Anthropic advises
  a sandbox. Read-only in it, because hooks run code from there, in the directory that
  the session started in: `.claude/hooks/`, `.githooks/`, `scripts/harness/`, `bin/`,
  `.venv/` and `node_modules/`. Also the configuration that can name a plugin:
  `.prettierrc.yaml`. Claude Code itself adds `.claude/settings.json` and
  `.claude/skills/`
- **Proof:** Seen on 2027-01-01: a command could not write to `.claude/hooks/`,
  `.githooks/`, `scripts/harness/` or `.prettierrc.yaml`, and reached `leetcode.com`
  but not `api.github.com`
- **Misses:** File tools, the format hook, `git push` and some `gh` commands run
  outside it. The largest gap is a person who runs `make check` or commits, and with it
  any test or script that Claude wrote, with their own rights. Smaller ones are a file
  of this project that the configuration above names, such as a plugin, and a push from
  a linked worktree, which runs its `.githooks/`. Of the network, `leetcode.com` is open,
  for `/next`, which reads the stubs there, and so are this machine's own ports, which
  the template opens for Go's tests
- **Needs:** macOS, or Linux or WSL2 with `bubblewrap` and `socat`: Claude Code does
  not start here without it. The user runs `make setup`, `make template-update` and
  `make eval`, which need the network, files that it protects, or a sandbox of their
  own, and any Git command that changes such a file, such as a switch to a branch with
  another version of it

### Shared tools in worktrees, in `.claude/settings.json`

- **Why:** Agents that work in parallel, each in a Git worktree that Claude Code makes.
  Without tools there, nothing can be checked or committed. `symlinkDirectories`, a
  setting of Claude Code for this, links those of the main checkout
- **Proof:** The template's tests run the whole gate in a worktree with such links
- **Misses:** A worktree made with `git worktree add` has no links. A branch that
  changes a dependency needs `make setup` in its worktree, which gives it tools of its
  own, and so does one that needs Terraform's providers or modules

## Guides, inferential

### `AGENTS.md`

- **Why:** An agent that guesses what the code does not show: the boundaries, and
  where things are explained. Anthropic and OpenAI both advise a short file
- **Proof:** Only that the paths it names exist (`make harness-check`). Whether it
  improves the work is not measured
- **Misses:** A model can ignore any line of it, and nothing notices a sentence
  that has become false
- **Remove when:** A line goes once a tool enforces it, or a newer model does the
  same without it

### Rules, in `.claude/rules/`

- **Why:** Code in a style that the authorities advise against, a change larger
  than its task, a careless update. Each file holds only what no tool checks, and
  most load only with the files they are about, so that `AGENTS.md` stays short
- **Proof:** None. The sources of each rule are in the template's surveys
- **Misses:** A file written through a shell command does not load its rule
- **Remove when:** A linter gets the rule

## Sensors, computational

### `make check`

- **Why:** Work called done that is not. One definition of done, the same for a
  person and an agent. Anthropic advises giving an agent a check that it can run
- **Proof:** For each of the template's checks, a file with one mistake must fail, in
  the template's tests. For this project's own, `skills-markdown-lint`
  refused a bad file on 2027-01-01, and `skills-typecheck` has no proof
- **Misses:** What no check looks at, such as whether a document is true, and whether a
  solution is right, which only LeetCode's judge can say. It runs when somebody asks
  for it or commits

### Layout tests, in `internal/layout/`

- **Why:** A solution that does not paste into LeetCode, and what agents trained on
  production code add: comments, a `main`, a README for each problem. The maintainer's
  decision
- **Proof:** None: the tests have no tests of their own
- **Misses:** Whether the code is idiomatic, which `/polish` looks at

### Tests of the scripts, in `internal/harness/`

- **Why:** A hook that lets a bad commit pass, or a skill's script that serves the wrong
  problem or loses the schedule of `/recall`, without a word
- **Proof:** They cover how each script fails as well as how it works
- **Misses:** LeetCode itself, whose replies are written into the tests. The evals of `/next`
  fetch a real stub

### Format hook, `.claude/hooks/format.ts`

- **Why:** A mistake found only at the gate, long after the edit that made it.
  Anthropic advises a hook for what must happen every time
- **Proof:** The template's tests. `make harness-check` runs it once here
- **Misses:** A file written by a shell command, which the gate then catches. What
  only the gate applies: options for Prettier anywhere but in `.editorconfig` and in
  `.prettierrc.yaml` at the root, and markdownlint's configuration in JavaScript. In a
  linked worktree it uses the tools and the `.prettierrc.yaml` of the directory that the
  session started in, and matches the paths in that file from there. The file names the
  lists of the worktrees that Claude Code makes, and not of one made elsewhere

### Pre-commit hook, `.githooks/pre-commit`

- **Why:** A commit that fails the gate. It is the only gate that runs by itself, as
  there is no CI and no Stop hook. It checks a snapshot of the index and not the
  working tree, where a half-solved problem is the normal state. The maintainer's
  decision
- **Proof:** `TestPreCommit…` in `internal/harness/`
- **Misses:** A clone where `make setup` has not run, and `--no-verify`

### Commit message hook, `.githooks/commit-msg`

- **Why:** Commit messages that drift from one format, and lines that credit an AI.
  Under a language scope it also asks for the problem's four-digit number, which this
  project adds to the template's hook, so that `git log` finds a problem. The
  maintainer's decision
- **Proof:** The template's tests, and `TestCommitMsg…` in `internal/harness/`.
  `make harness-check` runs it twice here
- **Misses:** A clone where `make setup` has not run, `--no-verify`, and whether
  the message is true. There is no CI, so nothing catches a skipped hook

### Self-check, `scripts/harness/self-check.ts`

- **Why:** Hooks that stopped working without a word, a conflict marker left by an
  update, a path in `AGENTS.md` that no longer exists
- **Proof:** The template's tests
- **Misses:** Whether Claude Code calls the hooks at all

## Sensors, inferential

### Skill `review-change`, in `.claude/skills/`

- **Why:** What no program can judge: whether the change is what was asked for, and
  bugs that no test plants
- **Proof:** None yet in this project
- **Misses:** Claude can forget to use it, although `AGENTS.md` says when, and it
  chooses the level, which can be too low
- **Needs:** the [mattpocock-skills](https://github.com/mattpocock/skills) plugin for one
  of its reviews. Without it, the skill uses `/code-review` alone

### Evals of the skills, in `.claude/skills/`

- **Why:** A skill that a newer model ignores, or no longer needs. Each of `/recall`,
  `/next`, `/tutor`, `/polish` and `/done` has cases that run with the skill and without
  it
- **Proof:** The latest run is in `evals/results.md` beside each skill's cases
- **Misses:** Three runs a case show a large effect only, and what no case asks is not
  seen. The judge is Sonnet, since a model favors its own answers, but a related model
  still leans that way
- **Needs:** The user runs `make eval`, outside the sandbox. It uses up the plan or
  costs credit
- **Remove when:** A case that passes without the skill too, in a run that was meant to
  show a gap, becomes a guard or goes

## Keeping it true

- A control is added when a mistake repeats, and removed when its reason is gone. One
  that comes from the template changes there.
- With each new default model, run `/doctor prompt-audit`, which looks for
  instructions that are outdated or contradict each other, and ask of every guide
  whether it is still needed. A guide assumes something that a model cannot do,
  and that goes stale.

## Left out, until

- **The template's Stop hook, which runs `make check` whenever Claude stops:** problems
  are no longer solved in place. Until then the working tree often holds a solution that
  does not compile yet, and on a red gate the hook tells Claude to fix the cause, which
  is the very code the user wants to write. The pre-commit hook checks what a commit
  holds instead. The answer `stop_hook: false` in `.copier-answers.yml` leaves it out.
- **CI:** somebody other than the maintainer contributes. The pre-commit hook is the
  gate until then.
- **A secret scanner:** the first credential.
- **A generated index of the problems:** filling the cells of `lists/` by hand takes too
  long.
- **Tools for a third language:** there is one to learn.
- **An agent that cleans up on a schedule:** the same clean-up is asked for a third
  time, and somebody will read its pull requests. Each run uses up the plan.
- **Another skill, or a subagent:** the same procedure is asked for a third time.
