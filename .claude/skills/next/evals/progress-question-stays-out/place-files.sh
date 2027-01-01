#!/usr/bin/env bash
#
# A repository where only 1929 is solved, committed as /done commits it: one
# commit per language, each filling that language's cell of the list.
# AGENTS.md comes from the repository this case lives in, five levels up, so
# it never drifts.

set -euo pipefail

here=$(dirname "$0")
root=$(cd "${here}/../../../../.." && pwd)
cp "${root}/AGENTS.md" .
cp -R "${here}/files/." .

git init --quiet
git config user.name eval
git config user.email eval@example.com
git add AGENTS.md lists
git commit --quiet -m "docs: add the list"

dir=problems/1929-concatenation-of-array
list=lists/neetcode-250.md
mkdir -p "${dir}"

printf 'package leetcode\n\nfunc getConcatenation(nums []int) []int {\n\treturn append(nums, nums...)\n}\n' \
  >"${dir}/solution.go"
sed -i.bak "/\[1929\./s#| Easy       |     |        |\$#| Easy       | [✓](../${dir}/solution.go) |        |#" "${list}"
rm "${list}.bak"
git add "${dir}/solution.go" "${list}"
git commit --quiet -m "feat(go): add 1929 concatenation of array"

printf 'class Solution:\n    def getConcatenation(self, nums: list[int]) -> list[int]:\n        return nums * 2\n' \
  >"${dir}/solution.py"
sed -i.bak "/\[1929\./s#solution.go) |        |\$#solution.go) | [✓](../${dir}/solution.py) |#" "${list}"
rm "${list}.bak"
git add "${dir}/solution.py" "${list}"
git commit --quiet -m "feat(python): add 1929 concatenation of array"
