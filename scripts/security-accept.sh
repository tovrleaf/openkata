#!/usr/bin/env bash
# Accept a security finding of a skill, with the reason it is safe.
#
#   scripts/security-accept.sh skills/<name> <rule>:<file> "<reason>"
#
# The finding is named as scripts/check-security.sh prints it, such as
# TM1:references/git-hooks.md. Every occurrence of that rule in that file
# is accepted. It adds SkillSpector's fingerprint of each one to
# skills/<name>/evals/security/baseline.yaml, so no one edits a
# fingerprint by hand. A fingerprint covers the whole file, so any later
# edit to the file reopens the finding.
# See specs/0042-skill-security-score.
set -euo pipefail

# The tools come from the repository this script is in.
tools="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly tools

readonly GENERATED_REASON="Accepted finding (auto-generated baseline)"

usage() {
  echo "usage: $0 skills/<name> <rule>:<file> \"<reason>\"" >&2
  exit 2
}

main() {
  [[ $# -eq 3 ]] || usage
  local skill="${1%/}" finding="$2" reason="$3"
  local rule="${finding%%:*}" file="${finding#*:}"
  if [[ "${finding}" != *:* || -z "${rule}" || -z "${file}" ]]; then
    echo "${finding}: name the finding as <rule>:<file>" >&2
    exit 2
  fi
  if [[ -z "${reason// /}" || "${reason}" == "${GENERATED_REASON}" ]]; then
    echo "Give the reason the finding is safe, in one sentence." >&2
    exit 2
  fi

  cd "$(git rev-parse --show-toplevel)"
  local baseline="${skill}/evals/security/baseline.yaml"
  local tmp
  tmp="$(mktemp -d)"
  # shellcheck disable=SC2064 # expand tmp now, while it is set
  trap "rm -rf '${tmp}'" EXIT

  "${tools}/scripts/skillspector.sh" baseline "${skill}" --no-llm \
    --output - >"${tmp}/all.json"
  jq --arg rule "${rule}" --arg file "${file}" \
    '[.fingerprints[] | select(.rule_id == $rule and .file == $file)]' \
    "${tmp}/all.json" >"${tmp}/match.json"

  if [[ "$(jq length "${tmp}/match.json")" == "0" ]]; then
    echo "${skill} has no active finding ${finding}. Its findings:" >&2
    jq -r '.fingerprints[] | "  \(.rule_id):\(.file)"' "${tmp}/all.json" \
      | sort -u >&2
    exit 1
  fi

  local version
  version="$(jq -r '.scanner_version' "${tmp}/all.json")"
  if [[ -f "${baseline}" ]]; then
    if ! grep -qx "scanner_version: ${version}" "${baseline}"; then
      echo "${baseline} is for another SkillSpector version." >&2
      echo "Review every entry again for ${version} first." >&2
      exit 1
    fi
  else
    mkdir -p "$(dirname "${baseline}")"
    cat >"${baseline}" <<EOF
# Security findings of this skill that a maintainer accepted, with the
# reason each is safe. Add entries with make security-accept. See
# specs/0042-skill-security-score.
version: 2
scanner_version: ${version}
rules: []
fingerprints:
EOF
  fi

  local added=0 hash
  while read -r hash; do
    if grep -qF "${hash}" "${baseline}"; then
      continue
    fi
    jq -r --arg hash "${hash}" --arg reason "${reason}" '
      .[] | select(.hash == $hash)
      | "- hash: \(.hash)\n  rule_id: \(.rule_id)\n"
        + "  file: \(.file | tojson)\n  reason: \($reason | tojson)"
    ' "${tmp}/match.json" >>"${baseline}"
    added=$((added + 1))
  done < <(jq -r '.[].hash' "${tmp}/match.json")

  echo "Accepted ${added} occurrence(s) of ${finding} in ${baseline}."
}

main "$@"
