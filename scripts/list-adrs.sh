#!/usr/bin/env bash
# List all ADRs with number, status, and title
set -euo pipefail

# The rest of the first line in a file that starts with a prefix, or
# nothing. Unlike grep, finding nothing is not an error.
first() { # first <prefix> <file>
  awk -v p="$1" \
    'index($0, p) == 1 { print substr($0, length(p) + 1); exit }' "$2"
}


for file in docs/adr/[0-9]*.md; do
  [[ -f "${file}" ]] || continue
  number="$(basename "${file}" .md | cut -d- -f1)"
  status="$(first "status:" "${file}" | sed 's/^ *//')"
  title="$(first "# " "${file}" | sed 's/^[0-9]*\. //')"
  # Color the status
  if [[ "${status}" == "ACCEPTED" ]]; then
    status_color="\033[32m%-10s\033[0m"
  else
    status_color="\033[33m%-10s\033[0m"
  fi

  printf "  \033[36m%s\033[0m  ${status_color} %s\n" "${number}" "${status}" "${title}"
done
