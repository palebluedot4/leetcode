---
paths:
  - ".golangci.yml"
  - "pyproject.toml"
  - "project.mk"
  - ".prettierignore"
  - ".prettierrc.yaml"
  - "**/.markdownlint*"
---

# Exceptions to the checks

A check can be wrong for this project, for example where LeetCode decides a name.
Then say which exception you would make, and make it once the user agrees. Keep it
narrow: one line before one directory, and that before the whole project. Write the
reason beside it.

For one line, use the comment that the tool has for it, naming the rule; but a
solution holds no comments, so its exception goes below. For more, an update of the
template keeps what is in these places:

- Go: `.golangci.yml`, under `exclusions`.
- Python: `pyproject.toml`, under `[tool.pyright]` or `[tool.ruff]`.
- Markdown: a `.markdownlint.jsonc` in the directory, which extends the one at the
  root.
- Formatting: `.prettierignore`, or `.prettierrc.yaml` for an option of your own
  files, since one for every file fails `make check` on the template's. Neither is for
  Go, Python and shell, which Prettier does not format.
- A whole check: `project.mk`. The format hook does not read it.
