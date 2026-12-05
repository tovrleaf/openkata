#!/usr/bin/env bash
set -euo pipefail

# Validates that criteria.json max_score values sum to 100
# for each eval scenario.
#
# Usage:
#   ./scripts/check-eval-weights.sh skills/<name>
#   ./scripts/check-eval-weights.sh  (checks all skills)

failed=0

if [[ $# -ge 1 ]]; then
  base="${1}"
else
  base="skills"
fi

while IFS= read -r file; do
  # Every "max_score": N in the file, added up; 0 when there is none
  sum="$(awk -F'"max_score": *' \
    '{ for (i = 2; i <= NF; i++) s += $i } END { print s + 0 }' "${file}")"

  if [[ "${sum}" != "100" ]]; then
    scenario=$(dirname "${file}")
    echo "FAIL: ${scenario} — sum=${sum} (expected 100)"
    failed=1
  fi
done < <(find "${base}" -path '*/evals/*/criteria.json' | sort)

if [[ "${failed}" -eq 0 ]]; then
  echo "All eval criteria weights sum to 100."
fi

exit "${failed}"
