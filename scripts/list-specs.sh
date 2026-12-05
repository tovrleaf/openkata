#!/usr/bin/env bash
# List all specs with status and title
set -euo pipefail

# The rest of the first line in a file that starts with a prefix, or
# nothing. Unlike grep, finding nothing is not an error.
first() { # first <prefix> <file>
  awk -v p="$1" \
    'index($0, p) == 1 { print substr($0, length(p) + 1); exit }' "$2"
}


for dir in specs/[0-9]*/; do
  [[ -d "${dir}" ]] || continue
  name="$(basename "${dir}")"
  spec="${dir}spec.md"

  [[ -f "${spec}" ]] || spec="${dir}brief.md"
  if [[ -f "${spec}" ]]; then
    status="$(first "status:" "${spec}" | sed 's/^ *//')"
    title="$(first "# " "${spec}")"
  else
    status="—"
    title="(no spec.md)"
  fi

  # Color the status
  case "${status}" in
    Done) status_color="\033[32m%-12s\033[0m" ;;
    "In Progress") status_color="\033[33m%-12s\033[0m" ;;
    *) status_color="\033[33m%-12s\033[0m" ;;
  esac

  printf "  \033[36m%s\033[0m  ${status_color} %s\n" "${name}" "${status}" "${title}"
done
