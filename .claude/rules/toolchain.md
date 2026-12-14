---
paths:
  - "go.mod"
  - "pyproject.toml"
  - "uv.lock"
  - "package.json"
  - "pnpm-lock.yaml"
  - "Makefile"
  - ".golangci.yml"
---

# Toolchain

The checkers are pinned (`Makefile`, `pyproject.toml` with `uv.lock`,
`package.json` with `pnpm-lock.yaml`), so a formatter's minor release cannot
rewrite files nobody touched. A bump is a commit of its own.

When the judge moves to a new release, move with it in one change: the
table in `AGENTS.md`'s "Judge versions" and the settings it names;
golangci-lint, ruff and pyright to versions that know the release, since
they are what keeps "the newest idiom" current; and a reread of
`.claude/skills/polish/references/`, which deliberately lists no
version-specific APIs but cites guides that may have changed.
