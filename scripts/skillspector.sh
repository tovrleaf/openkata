#!/usr/bin/env bash
# Run NVIDIA SkillSpector on the files a user installs with one skill.
#
#   scripts/skillspector.sh scan|baseline [-at <tag>] skills/<name> [options]
#
# It copies the shipped files with `measure shipped`, so the scan never
# sees the eval fixtures, then runs the pinned SkillSpector on the copy
# with uv. The options go to SkillSpector, and relative paths in them
# start from the repository root. The exit code is SkillSpector's.
#
# This is the only place that names the SkillSpector version. See
# specs/0042-skill-security-score.
set -euo pipefail

readonly SKILLSPECTOR_VERSION="2.14.0"
# uv takes no package uploaded after this, so SkillSpector's dependencies
# resolve the same on every run. Move it with the version.
readonly RESOLVED_BEFORE="2026-12-18T00:00:00Z"

usage() {
  echo "usage: $0 scan|baseline [-at <tag>] skills/<name> [options]" >&2
  exit 2
}

main() {
  [[ $# -ge 2 ]] || usage
  local cmd="$1"
  shift
  case "${cmd}" in
    scan | baseline) ;;
    *) usage ;;
  esac

  local at=()
  if [[ "$1" == "-at" ]]; then
    [[ $# -ge 3 ]] || usage
    at=(-at "$2")
    shift 2
  fi
  local skill="$1"
  shift

  # The tools come from the repository this script is in. The skill is
  # read from the repository in the current folder, usually the same one.
  local tools
  tools="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
  cd "$(git rev-parse --show-toplevel)"
  local tmp
  tmp="$(mktemp -d)"
  # shellcheck disable=SC2064 # expand tmp now, while it is set
  trap "rm -rf '${tmp}'" EXIT

  (cd "${tools}" && go build -o "${tmp}/measure" ./cmd/measure)
  mkdir "${tmp}/skill"
  "${tmp}/measure" shipped ${at[@]+"${at[@]}"} "${skill}" "${tmp}/skill" \
    >/dev/null
  uv tool run --quiet --python 3.13 \
    --exclude-newer "${RESOLVED_BEFORE}" \
    --from "skillspector==${SKILLSPECTOR_VERSION}" \
    skillspector "${cmd}" "${tmp}/skill/$(basename "${skill}")" "$@"
}

main "$@"
