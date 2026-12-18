#!/usr/bin/env bash
# Lists every version a skill leaves loose: a tool run by `npx` without
# an exact @x.y.z, such as @latest or @^1, and a dependency in an eval
# fixture with ^, ~, * or latest. Prints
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
# A tool run by `npx` with a version after its name. Each match is kept
# only when the version is not exact.
readonly NPX_VERSIONED='npx (-y |--yes )?@?[a-z0-9][^@ `"]*@[^ `"]*'
readonly NPX_ARGS_VERSIONED='"(-y|--yes)", "@?[a-z0-9][^@"]*@[^"]*"'
readonly EXACT='^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$'
# A dependency range in package.json. engines is left out: it states
# the Node versions the fixture supports, not a package to install.
readonly NPM_RANGE='"[^"]+": "([~^*]|latest)'
# A requirements.txt line with no == version.
readonly PIP_LOOSE='^[][A-Za-z0-9_.-]+ *((>=|~=|>)[^=]*)?$'

# loose_versions prints file:line for each `npx` tool whose version is
# not an exact x.y.z, and returns 1 when there is none.
loose_versions() {
  grep -rnoE "${NPX_VERSIONED}|${NPX_ARGS_VERSIONED}" "$1" \
    --exclude-dir=evals \
    | awk -v exact="${EXACT}" '{
        version = $0
        sub(/"$/, "", version)
        sub(/.*@/, "", version)
        if (version !~ exact) { print; loose = 1 }
      }
      END { exit !loose }'
}

main() {
  local dir="${1:-}"
  if [[ -z "${dir}" || ! -d "${dir}" ]]; then
    echo "Usage: check-pins.sh <skill-directory>" >&2
    exit 2
  fi

  local found=0
  grep -rnE "${NPX}" "${dir}" --exclude-dir=evals && found=1
  loose_versions "${dir}" && found=1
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
