#!/usr/bin/env bash
# Accept a security finding of a skill, with the reason it is safe.
#
#   scripts/security-accept.sh [--llm] skills/<name> <rule>:<file> "<reason>"
#
# The finding is named as scripts/check-security.sh or make security
# prints it, such as TM1:references/git-hooks.md. Every occurrence of
# that rule in that file is accepted, in
# skills/<name>/evals/security/baseline.yaml.
#
# A static finding is accepted by SkillSpector's fingerprint of each
# occurrence, so no one edits a fingerprint by hand. A fingerprint covers
# the whole file, so any later edit to the file reopens the finding.
#
# A finding only the LLM stage reports has no fingerprint. With --llm it
# is accepted by a rule that matches its rule ID and file, whatever the
# line. The rule also accepts later findings of that rule in that file.
# See specs/0042-skill-security-score.
set -euo pipefail

# The tools come from the repository this script is in.
tools="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly tools

readonly GENERATED_REASON="Accepted finding (auto-generated baseline)"

usage() {
  echo "usage: $0 [--llm] skills/<name> <rule>:<file> \"<reason>\"" >&2
  exit 2
}

# new_baseline writes an empty baseline for the SkillSpector version.
new_baseline() {
  mkdir -p "$(dirname "$1")"
  cat >"$1" <<BASELINE
# Security findings of this skill that a maintainer accepted, with the
# reason each is safe. Add entries with make security-accept. See
# specs/0042-skill-security-score.
version: 2
scanner_version: $2
rules: []
fingerprints: []
BASELINE
}

# add_rule puts a rule for rule and file in the baseline's rules list,
# which comes before its fingerprints.
add_rule() {
  local baseline="$1" rule="$2" file="$3" reason="$4"
  local id path entry
  id="$(jq -rn --arg v "${rule}" '$v | tojson')"
  path="$(jq -rn --arg v "${file}" '$v | tojson')"
  if grep -qxF "  path: ${path}" \
    < <(grep -A1 -xF -- "- id: ${id}" "${baseline}"); then
    echo "${baseline} already accepts ${rule}:${file}."
    return 0
  fi
  entry="- id: ${id}"$'\n'"  path: ${path}"$'\n'
  entry+="  reason: $(jq -rn --arg v "${reason}" '$v | tojson')"
  # The entry goes in through the environment: awk -v takes no newline.
  ENTRY="${entry}" awk '
    /^rules: \[\]$/ { print "rules:"; next }
    /^fingerprints:/ && !done { print ENVIRON["ENTRY"]; done = 1 }
    { print }
  ' "${baseline}" >"${baseline}.new"
  mv "${baseline}.new" "${baseline}"
  echo "Accepted ${rule}:${file}, from the LLM stage, in ${baseline}."
}

main() {
  local llm=0
  if [[ "${1:-}" == "--llm" ]]; then
    llm=1
    shift
  fi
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

  # The static baseline also gives the SkillSpector version.
  "${tools}/scripts/skillspector.sh" baseline "${skill}" --no-llm \
    --output - >"${tmp}/all.json"
  # A rule never reopens, so a static finding keeps its fingerprints.
  if ((llm)) && jq -e --arg rule "${rule}" --arg file "${file}" \
    'any(.fingerprints[]; .rule_id == $rule and .file == $file)' \
    "${tmp}/all.json" >/dev/null; then
    echo "${finding} is a static finding. Accept it without LLM=1." >&2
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
    new_baseline "${baseline}" "${version}"
  fi

  if ((llm)); then
    add_rule "${baseline}" "${rule}" "${file}" "${reason}"
    return 0
  fi

  jq --arg rule "${rule}" --arg file "${file}" \
    '[.fingerprints[] | select(.rule_id == $rule and .file == $file)]' \
    "${tmp}/all.json" >"${tmp}/match.json"

  if [[ "$(jq length "${tmp}/match.json")" == "0" ]]; then
    echo "${skill} has no static finding ${finding}. Its findings:" >&2
    jq -r '.fingerprints[] | "  \(.rule_id):\(.file)"' "${tmp}/all.json" \
      | sort -u >&2
    echo "For a finding only the LLM reports, add LLM=1." >&2
    exit 1
  fi

  sed -i.bak 's/^fingerprints: \[\]$/fingerprints:/' "${baseline}"
  rm -f "${baseline}.bak"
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
