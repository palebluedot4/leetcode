# This project's own targets, which the Makefile includes. The template never
# changes this file.

# A solution has no tests (AGENTS.md) and the skills' scripts are tested from Go, in
# internal/harness, so there is nothing for pytest to run, and it fails on that.
PYTEST := @:

# pyright skips every directory that starts with a dot, even one its include
# names, so the skills' scripts get a run of their own, rooted in
# .claude/skills, whose pyrightconfig.json extends pyproject.toml.
CHECKS += skills-typecheck

.PHONY: skills-typecheck
skills-typecheck: installed ## Types of the skills' scripts
	node_modules/.bin/pyright -p .claude/skills --pythonpath .venv/bin/python

# The template's markdownlint leaves skills out, since some are installed from
# elsewhere. These are this project's own, all but review-change, which is the
# template's. Run from their directory, where the template's globs do not apply.
CHECKS += skills-markdown-lint

.PHONY: skills-markdown-lint
skills-markdown-lint: installed ## Markdown of this project's skills and their evals
	cd .claude/skills && ../../node_modules/.bin/markdownlint-cli2 "**/*.md" "!review-change/**"

# Skill evals run full Claude sessions on the logged-in credential: they draw
# on the plan's usage, or bill API credit if ANTHROPIC_API_KEY is set, so they
# are never part of the gate. They run outside Claude Code's sandbox only: the
# evaluator starts a sandbox of its own. The method is nebula's:
# https://github.com/palebluedot4/nebula/blob/main/docs/research/eval-records.md
#
# Each case runs three times with the skill and three times without it. Its tag says
# what was expected before the run: a `gap` case fails without the skill, the only
# evidence that the skill helps; a `guard` can only show harm, since what it is about
# goes right without the skill too; and at a `no-trigger` case the skill stays out.
# EVAL_ABLATION=none halves the cost while iterating on graders.
#
# The model is the one the skills are used with, and the effort its default, written
# down because the default differs by model. The judge is another model, since a model
# favors its own answers. The cost cap is the evaluator's list-price estimate, not a
# bill. --keep-temp keeps each run's workspace and trace, so that a failure can be
# read before its cause is written in the skill's evals/results.md.
#
# The target is the skills directory, with the skill's evals/ picked by
# --eval-dir, because a case may load only plugins under the target: /done's
# cases load /polish beside /done through their prompt.md's plugins, and a
# case that names none loads only its own skill. --scaffold runs each case's
# place-files.sh, written here; Edit and Write are granted so a case can check
# that /tutor never uses them and that /polish does, and Bash because /next,
# /recall and /done run their scripts and git. The evaluator's sandbox lets
# shell commands reach only the domains granted as WebFetch(domain:...), and
# /next's script fetches the stubs from leetcode.com. --allow-tools takes every
# word after it, so it goes last.
#
# Inside a run, the shell resolves `git` to /usr/bin/git whatever PATH says,
# and on macOS that is an Xcode shim the evaluator's sandbox will not run; a
# git called by its full path works. The run inherits EVAL_* variables, so
# EVAL_GIT carries this machine's git in, and the cases that need git tell
# the model, through append_system_prompt, to run it as "$EVAL_GIT".
SKILL ?= tutor
EVAL_GIT ?= $(shell command -v git)
EVAL_MODEL ?= claude-opus-5-6
EVAL_EFFORT ?= medium
EVAL_JUDGE_MODEL ?= claude-sonnet-5-6
EVAL_RUNS ?= 3
EVAL_MAX_COST_USD ?= 20
EVAL_ABLATION ?= with-without
# Extra flags, e.g. --case <name> to run one case.
EVAL_FLAGS ?=

.PHONY: eval
eval: ## Run a skill's evals (SKILL=tutor|polish|next|recall|done); uses plan usage or API credit
	@test -d .claude/skills/$(SKILL)/evals || { echo ".claude/skills/$(SKILL) has no evals/ yet" >&2; exit 1; }
	@echo "== $(SKILL) on $(EVAL_MODEL)"
	@EVAL_GIT=$(EVAL_GIT) DISABLE_AUTOUPDATER=1 CLAUDE_CODE_EFFORT_LEVEL=$(EVAL_EFFORT) \
		claude plugin eval .claude/skills --eval-dir $(SKILL)/evals \
		--model $(EVAL_MODEL) --judge-model $(EVAL_JUDGE_MODEL) --ablation $(EVAL_ABLATION) \
		--runs $(EVAL_RUNS) -j 4 --max-cost-usd $(EVAL_MAX_COST_USD) --no-publish --keep-temp \
		--scaffold $(EVAL_FLAGS) \
		--allow-tools Edit Write Bash "WebFetch(domain:leetcode.com)"

