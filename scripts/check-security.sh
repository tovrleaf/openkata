#!/usr/bin/env bash
# Fail when a changed skill ships a HIGH or CRITICAL security finding.
#
#   scripts/check-security.sh [<base>]
#
# For each skill that changed since base, it runs SkillSpector with the
# static rules only and the skill's baseline, and reads the JSON report.
# HEAD^1 is the default base: in the pull request build it is main. It
# fails on:
#   - a HIGH or CRITICAL finding that the baseline does not accept
#   - a baseline entry with no reason, or SkillSpector's generated one
#   - a scan that did not finish
# MEDIUM and LOW findings are printed and pass. SkillSpector's exit code
# is not used: one HIGH finding scores under 50, and it exits with 0.
# See specs/0042-skill-security-score.
set -euo pipefail

# The tools come from the repository this script is in.
tools="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly tools

readonly GENERATED_REASON="Accepted finding (auto-generated baseline)"
tmp=""

# no_reason prints the first line of each baseline entry, a rule or a
# fingerprint, that has no reason or an empty one.
no_reason() {
  awk '
    function close_entry() { if (entry != "" && !reason) print entry }
    /^- / { close_entry(); entry = $0; reason = 0; next }
    /^[^ -]/ { close_entry(); entry = "" }
    /^  reason: *[^ "]/ || /^  reason: *"[^"]/ { reason = 1 }
    END { close_entry() }
  ' "$1"
}

# changed_skills prints the name of each skill whose installed files or
# baseline differ from base. A new measurement under evals/ is not a
# change.
changed_skills() {
  (cd "${tools}" && go build -o "${tmp}/measure" ./cmd/measure)
  "${tmp}/measure" changed "$1"
}

# check_skill scans one skill and prints its findings. It returns 1 when
# the skill fails the check.
check_skill() {
  local name="$1" report="$2"
  local skill="skills/${name}"
  local baseline="${skill}/evals/security/baseline.yaml"
  local args=(--no-llm --format json --output "${report}")
  local failed=0

  if [[ -f "${baseline}" ]]; then
    if grep -qF "${GENERATED_REASON}" "${baseline}"; then
      echo "${name}: ${baseline} has an entry with the generated reason."
      echo "  Write why the finding is safe in its reason."
      failed=1
    fi
    local missing
    missing="$(no_reason "${baseline}")"
    if [[ -n "${missing}" ]]; then
      echo "${name}: ${baseline} has an entry with no reason:"
      sed 's/^/    /' <<<"${missing}"
      failed=1
    fi
    args+=(--baseline "${baseline}")
  fi

  local rc=0
  "${tools}/scripts/skillspector.sh" scan "${skill}" "${args[@]}" \
    >/dev/null || rc=$?
  if ((rc > 1)) || [[ ! -s "${report}" ]] \
    || [[ "$(jq -r '.execution_successful' "${report}")" != "true" ]]; then
    echo "${name}: the scan did not finish (exit ${rc})."
    echo "  Run: scripts/skillspector.sh scan ${skill} --no-llm"
    return 1
  fi

  jq -r --arg name "${name}" '
    .risk_assessment as $r
    | "\($name): risk \($r.score) of 100, \($r.severity)",
      (.issues[] | "  \(.severity) \(.id):\(.location.file)"
        + " line \(.location.start_line // 1): \(.pattern)")
  ' "${report}"

  local blocking
  blocking="$(jq -r '
    .issues[] | select(.severity == "HIGH" or .severity == "CRITICAL")
    | "\(.id):\(.location.file)"
  ' "${report}" | sort -u)"
  if [[ -n "${blocking}" ]]; then
    echo "  ${name} has HIGH or CRITICAL findings. Fix them, or accept"
    echo "  each one that is safe, with a reason:"
    local id
    while read -r id; do
      echo "    make security-accept ${skill} FINDING=${id} REASON=\"<why>\""
    done <<<"${blocking}"
    failed=1
  fi
  return "${failed}"
}

main() {
  local base="${1:-HEAD^1}"
  cd "$(git rev-parse --show-toplevel)"

  tmp="$(mktemp -d)"
  # shellcheck disable=SC2064 # expand tmp now, while it is set
  trap "rm -rf '${tmp}'" EXIT

  local skills
  skills="$(changed_skills "${base}")"
  if [[ -z "${skills}" ]]; then
    echo "No skill changed since ${base}. Nothing to scan."
    return 0
  fi

  local name failed=0
  while read -r name; do
    check_skill "${name}" "${tmp}/${name}.json" || failed=1
  done <<<"${skills}"

  if ((failed)); then
    echo
    echo "The security check failed. Run it locally with:"
    echo "  scripts/check-security.sh ${base}"
    return 1
  fi
}

main "$@"
