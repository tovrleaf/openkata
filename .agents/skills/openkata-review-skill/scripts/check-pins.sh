#!/usr/bin/env bash
# Lists every version a skill leaves loose: a tool run by `npx` without
# @x.y.z, and a dependency in an eval fixture with ^, ~, * or latest. Prints
# file:line for each and exits 1 when there is any, 0 when all are
# pinned.
#
#   check-pins.sh <skill-directory>
set -euo pipefail

# A tool run by `npx`, as a command or as a "-y", "<tool>" argument
# list, with no @version after its name.
readonly NPX_CMD='npx (-y |--yes )?@?[a-z0-9][^@ `"]*([ `"]|$)'
readonly NPX_ARGS='"(-y|--yes)", "@?[a-z0-9][^@"]*"'
readonly NPX="${NPX_CMD}|${NPX_ARGS}"
# A dependency range in package.json. engines is left out: it states
# the Node versions the fixture supports, not a package to install.
readonly NPM_RANGE='"[^"]+": "([~^*]|latest)'
# A requirements.txt line with no == version.
readonly PIP_LOOSE='^[][A-Za-z0-9_.-]+ *((>=|~=|>)[^=]*)?$'

main() {
  local dir="${1:-}"
  if [[ -z "${dir}" || ! -d "${dir}" ]]; then
    echo "Usage: check-pins.sh <skill-directory>" >&2
    exit 2
  fi

  local found=0
  grep -rnE "${NPX}" "${dir}" --exclude-dir=evals && found=1
  if [[ -d "${dir}/evals" ]]; then
    grep -rnE "${NPM_RANGE}" "${dir}/evals" --include='package.json' \
      | grep -v '"node": ' && found=1
    grep -rnE "${PIP_LOOSE}" "${dir}/evals" \
      --include='requirements*.txt' && found=1
  fi

  if (( found )); then
    echo "Pin these to exact versions." >&2
    exit 1
  fi
  echo "All versions in ${dir} are pinned."
}

main "$@"
