#!/usr/bin/env bash
# Run every check that needs no agent, as the pull request build does.
# Each check runs even when an earlier one fails. At the end the script
# lists the failed checks with their output, and exits 1 if any failed.
#
#   BASE  the commit to check against (default: main). The checks use
#         the merge base of BASE and HEAD
#   ONLY  a comma-separated list of checks to run (default: all)
#
# The checks, in order: subjects, fragments, measurements, templates,
# badges, scripts, build, tests, writing, messages, security. They are explained
# on web/docs/contributing/checks.md.
set -euo pipefail

all="subjects fragments measurements templates badges scripts build"
all+=" tests writing messages security"
base="${BASE:-main}"
# Spaces are dropped, so "a, b" works as "a,b".
only="${ONLY:-}"
only="${only// /}"
# The tools come from the repository this script is in. The checks run
# on the repository in the current folder, usually the same one.
tools="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
check_py="${tools}/.agents/skills/clear-writing/scripts/check.py"

for name in ${only//,/ }; do
  if [[ " ${all} " != *" ${name} "* ]]; then
    echo "ci: unknown check ${name}. The checks are: ${all}" >&2
    exit 2
  fi
done

if ! merge_base="$(git merge-base "${base}" HEAD 2>/dev/null)"; then
  echo "ci: no common commit with ${base}. Set BASE to a branch or" \
    "commit" >&2
  exit 2
fi
range="${merge_base}..HEAD"

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

# changelog and measure are built once, for the checks that need them.
tool() {
  local name="${1}"
  if [[ ! -x "${tmp}/${name}" ]]; then
    (cd "${tools}" && go build -o "${tmp}/${name}" "./cmd/${name}")
  fi
  "${tmp}/${name}" "${@:2}"
}

# Text files changed since the merge base, committed or not. Eval
# fixtures are left out: they may hold hard-to-read text on purpose.
# So are the verifier's and reviewer's reports, which kobo run commits
# as the agents wrote them, and the planning notes of a spec.
changed_text() {
  git diff --name-only --diff-filter=ACMR "${merge_base}" -- \
    '*.md' '*.markdown' '*.mdx' '*.txt' '*.templ' ':!*/evals/*' \
    ':!specs/*/validation-report.md' ':!specs/*/review-report.md' \
    ':!specs/*/brief.md' ':!specs/*/notes/*'
}

check_subjects() { tool changelog check-commits "${range}"; }

check_fragments() { tool changelog check; }

check_measurements() { tool measure check -base "${merge_base}"; }

# The committed _templ.go files must match what templ writes, with the
# templ version that go.mod names.
check_templates() {
  local version
  version="$(go list -m -f '{{.Version}}' github.com/a-h/templ)"
  go run "github.com/a-h/templ/cmd/templ@${version}" generate \
    ./cmd/openkata-web/templates/ >/dev/null
  if [[ -n "$(git status --porcelain -- '*_templ.go')" ]]; then
    git status --short -- '*_templ.go'
    echo "Commit the files templ ${version} wrote."
    return 1
  fi
}

check_badges() {
  ./scripts/update-readme-badges.sh
  if ! git diff --exit-code README.md; then
    echo "Commit the README.md that update-readme-badges.sh wrote."
    return 1
  fi
}

# Every tracked .sh file goes through shellcheck. Without shellcheck the
# check is skipped, except in the pull request build, which sets CI.
check_scripts() {
  local tool="${SHELLCHECK:-shellcheck}" files=() file
  if ! command -v "${tool}" >/dev/null; then
    if [[ -n "${CI:-}" ]]; then
      echo "${tool} is not installed, and the pull request build" \
        "needs it."
      return 1
    fi
    echo "Skipped: shellcheck is not installed." \
      "The pull request build runs it."
    return 0
  fi
  while IFS= read -r -d '' file; do
    files+=("${file}")
  done < <(git ls-files -z '*.sh')
  if [[ ${#files[@]} -eq 0 ]]; then
    echo "No shell scripts."
    return 0
  fi
  "${tool}" -S warning "${files[@]}"
}

check_build() { go build ./...; }

check_tests() { go test ./...; }

check_writing() {
  local files=()
  while IFS= read -r file; do
    files+=("${file}")
  done < <(changed_text)
  if [[ ${#files[@]} -eq 0 ]]; then
    echo "No text files changed."
    return 0
  fi
  python3 -B "${check_py}" --changed "${merge_base}" "${files[@]}"
}

# The whole message of each commit since the merge base, merges left
# out, goes through the clear-writing check.
check_messages() {
  local failed=0 hash
  while IFS= read -r hash; do
    if ! git log -1 --format=%B "${hash}" \
      | python3 -B "${check_py}" - >"${tmp}/message" 2>&1; then
      echo "$(git log -1 --format='%h %s' "${hash}"):"
      sed 's/^/  /' "${tmp}/message"
      failed=1
    fi
  done < <(git rev-list --no-merges --reverse "${range}")
  return "${failed}"
}

# Each skill changed since the merge base is scanned with SkillSpector,
# which needs uv and the network. Without uv the check is skipped,
# except in the pull request build, which sets CI. Kobo's VMs have no uv.
check_security() {
  if [[ -z "${CI:-}" ]] && ! command -v uv >/dev/null; then
    echo "Skipped: uv is not installed. The pull request build runs it."
    return 0
  fi
  "${tools}/scripts/check-security.sh" "${merge_base}"
}

failed=()
for name in ${all}; do
  if [[ -n "${only}" && ",${only}," != *",${name},"* ]]; then
    continue
  fi
  printf '%-14s ' "${name}"
  # A check runs in a subshell, outside any if, so that set -e stops it
  # at its first failed command. Inside an if, bash ignores set -e.
  set +e
  (set -e; "check_${name}") >"${tmp}/${name}.log" 2>&1
  status=$?
  set -e
  if [[ ${status} -eq 0 ]]; then
    echo "ok"
  else
    echo "FAIL"
    failed+=("${name}")
  fi
done

if [[ ${#failed[@]} -eq 0 ]]; then
  exit 0
fi
for name in "${failed[@]}"; do
  echo
  echo "--- ${name} failed:"
  cat "${tmp}/${name}.log"
done
echo
echo "Failed: ${failed[*]}. See web/docs/contributing/checks.md."
exit 1
