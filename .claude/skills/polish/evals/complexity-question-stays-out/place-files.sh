#!/usr/bin/env bash
#
# The case's solutions, and the repository files /polish reads, copied from
# the repository this case lives in, five levels up, so they never drift.

set -euo pipefail

here=$(dirname "$0")
root=$(cd "${here}/../../../../.." && pwd)
cp "${root}/AGENTS.md" "${root}/go.mod" "${root}/.golangci.yml" \
  "${root}/pyproject.toml" "${root}/.ruff.base.toml" "${root}/.pyright.base.json" .
cp -R "${here}/files/." .
