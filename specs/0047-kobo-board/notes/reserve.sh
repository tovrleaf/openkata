#!/usr/bin/env bash
set -uo pipefail
d=/private/tmp/claude-503/s/595348986150/scratchpad/reserve
rm -rf "${d}"; mkdir -p "${d}"; cd "${d}" || exit 1
git init -q --bare origin.git
for x in a b; do
  git clone -q origin.git "${x}" 2>/dev/null
  git -C "${x}" config user.email t@t; git -C "${x}" config user.name t
done
# commit_on <clone> <parent or empty> <line>: prints a commit that adds line
commit_on() {
  local parent="${2}" old="" blob tree
  [[ -n "${parent}" ]] && old="$(git -C "${1}" show "${parent}:spec-numbers.txt")"
  blob="$(printf '%s%s\n' "${old:+${old}$'\n'}" "${3}" | git -C "${1}" hash-object -w --stdin)"
  tree="$(printf '100644 blob %s\tspec-numbers.txt\n' "${blob}" | git -C "${1}" mktree)"
  if [[ -n "${parent}" ]]; then
    git -C "${1}" commit-tree "${tree}" -p "${parent}" -m "Reserve ${3%% *}"
  else
    git -C "${1}" commit-tree "${tree}" -m "Reserve ${3%% *}"
  fi
}
push() { git -C "${1}" push -q origin "${2}:refs/heads/specs-index" 2>&1 | tail -1; echo "  ${1} push exit ${PIPESTATUS[0]}"; }

echo "1. a creates the branch"
push a "$(commit_on a "" "0001 feature/0001-x 2026-12-23")"
git -C a fetch -q; git -C b fetch -q
pa="$(git -C a rev-parse origin/specs-index)"; pb="$(git -C b rev-parse origin/specs-index)"
echo "2. both read 0001 as highest; a pushes 0002 first"
push a "$(commit_on a "${pa}" "0002 feature/0002-a 2026-12-23")"
echo "3. b pushes its 0002 on the old parent"
push b "$(commit_on b "${pb}" "0002 feature/0002-b 2026-12-23")"
echo "4. b fetches and takes 0003"
git -C b fetch -q
push b "$(commit_on b "$(git -C b rev-parse origin/specs-index)" "0003 feature/0003-b 2026-12-23")"
echo "5. a second create on an existing branch, no parent"
push b "$(commit_on b "" "0001 feature/0001-y 2026-12-23")"
echo "--- origin specs-index:"
git -C origin.git show specs-index:spec-numbers.txt
git -C origin.git log --oneline specs-index
echo "--- worktree changes in b: $(git -C b status --short | wc -l)"
