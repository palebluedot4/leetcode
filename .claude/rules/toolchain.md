---
paths:
  - "go.mod"
  - "pyproject.toml"
---

# Judge versions

Go and Python follow LeetCode's judge, not the template: when a template update
or `make outdated` brings a newer one, keep the judge's.

LeetCode's
[environments page](https://support.leetcode.com/hc/en-us/articles/360011833974-What-are-the-environments-for-the-programming-languages)
is the source of truth for what the judge runs.

`go.mod`'s go line must equal the judge's release. `go build` does not reject a
standard-library API newer than that line; `go vet`'s `stdversion` analyzer does, which
golangci-lint runs, and `modernize` suggests only what the line allows. pyright's
`pythonVersion` gates both syntax and library.

When the judge moves to a new release, move with it in one change:

- the table in `AGENTS.md`'s "Judge versions" and the settings it names;
- golangci-lint, ruff and pyright at versions that know the release, since they
  are what keeps "the newest idiom" current. ruff is pinned in `pyproject.toml` and
  pyright in `package.json`, both this project's. The template pins golangci-lint, so
  if its version is too old, say that the template needs the bump;
- a reread of `.claude/skills/polish/references/`, which deliberately lists no
  version-specific APIs but cites guides that may have changed.
