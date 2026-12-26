#!/usr/bin/env bash
# A branch in its own git worktree, shown as a Herdr space (HERDR.md).
#
#   scripts/worktree.sh new <type/name> <brief-file>
#     Makes .worktrees/<name> on branch <type/name> from main, links in
#     the local files git doesn't keep, and opens a Herdr space for it:
#     a shell on the left for the user, a Claude session on the right
#     started with the brief.
#
#   scripts/worktree.sh open <worktree-dir> <brief-file> [model]
#     For a worktree that exists, such as one kobo new made: links in
#     the local files and opens its Herdr space with four panes. The
#     planner, on the right, is Claude on the brief, started with the
#     model when one is given. The left column has three panes, from
#     the top: kobo status, with kobo status --watch typed into it,
#     kobo watch, and a shell for the user. The left column gets 78 to
#     83 columns, never over half. The status pane gets 5 rows and
#     moves the border above the watch pane. The shell pane moves the
#     border below it, until the watch pane has 30% to 37% of the
#     rows. The watch pane is never resized, and no step takes the
#     watch or shell pane under 5 rows. kobo status colors its table
#     on a terminal when NO_COLOR is empty: failed red, building and
#     verifying yellow, verified and pull request open green, merged
#     dim. kobo warns when it finds no planner or watch pane. A step
#     can leave a pane's size the same, as a row is about 17 px and a
#     step 16 px, so the resize goes on past such a step. It stops
#     after three of them in a row, or at once when a step moves the
#     size the other way or a call fails. Then this script warns with
#     the sizes the panes were left at, types the warning into the
#     planner's terminal with hc send, and goes on.
#
#   scripts/worktree.sh remove <type/name>
#     Removes the worktree, deletes the branch and closes the Herdr
#     space. Stops before anything is removed if the worktree has
#     uncommitted changes or the branch isn't merged.
set -euo pipefail

# Gitignored local files every worktree shares with the main checkout
readonly LINKS=(TODO.md .local)

common="$(git rev-parse --path-format=absolute --git-common-dir)"
root="$(dirname "${common}")"
readonly common root

die() {
  echo "worktree: $*" >&2
  exit 1
}

# Claude Code asks once per folder whether to trust it, and the main
# checkout's answer doesn't carry over to folders inside it. Record a
# worktree as trusted when it's made and forget it when it's removed.
# Only folders under .worktrees/; written to a temporary file and
# renamed, so a running session never reads half a file.
trust() { # trust <dir> true|false
  [[ "$1" == "${root}/.worktrees/"* ]] \
    || die "won't change Claude Code's trust outside .worktrees/: $1"
  python3 - "$1" "$2" <<'EOF'
import json, os, sys
d, on = sys.argv[1], sys.argv[2] == "true"
base = os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~")
f = os.path.join(base, ".claude.json")
if not os.path.exists(f):
    sys.exit(0)
c = json.load(open(f))
p = c.setdefault("projects", {})
if on:
    p[d] = {**p.get(d, {}), "hasTrustDialogAccepted": True}
else:
    p.pop(d, None)
fd = os.open(f + ".worktree-tmp", os.O_WRONLY | os.O_CREAT | os.O_TRUNC,
             0o600)
with os.fdopen(fd, "w") as out:
    json.dump(c, out, indent=2)
os.replace(f + ".worktree-tmp", f)
EOF
}

# The Herdr space showing a folder, by its folder
space_of() {
  herdr-app ls 2>/dev/null | python3 -c '
import json, sys
s = [x for x in json.load(sys.stdin).get("spaces", [])
     if x.get("folder") == sys.argv[1]]
if s: print(s[0]["id"])' "$1" || true
}

# Makes the worktree from main, then opens it
new() {
  local branch="$1" brief="$2" name dir
  [[ "${branch}" =~ ^[a-z]+/[a-z0-9][a-z0-9-]*$ ]] \
    || die "branch '${branch}' must be type/kebab-name"
  [[ -f "${brief}" ]] || die "no brief file ${brief}"
  [[ "$(git rev-parse --path-format=absolute --git-dir)" == "${common}" ]] \
    || die "already in a worktree; work here"
  command -v herdr-app >/dev/null || die "herdr-app isn't on PATH"
  name="${branch#*/}"
  dir="${root}/.worktrees/${name}"
  [[ ! -e "${dir}" ]] || die "${dir} exists"

  git -C "${root}" worktree add -b "${branch}" "${dir}" main
  open_two "${dir}" "${brief}"
}

# Links in the local files and marks the worktree as trusted
prepare() {
  local dir="$1" brief="$2" f
  [[ -f "${brief}" ]] || die "no brief file ${brief}"
  [[ "${dir}" == "${root}/.worktrees/"* && -d "${dir}" ]] \
    || die "${dir} isn't a worktree under ${root}/.worktrees/"
  command -v herdr-app >/dev/null || die "herdr-app isn't on PATH"

  for f in "${LINKS[@]}"; do
    # A second open finds the links there. ln -s onto a link to a folder
    # would make a link inside that folder.
    if [[ -e "${root}/${f}" && ! -e "${dir}/${f}" && ! -L "${dir}/${f}" ]]; then
      mkdir -p "$(dirname "${dir}/${f}")"
      ln -s "${root}/${f}" "${dir}/${f}"
    fi
    # .gitignore's "dir/" patterns don't match links: exclude by name
    mkdir -p "${common}/info"
    grep -qxF "/${f}" "${common}/info/exclude" 2>/dev/null \
      || echo "/${f}" >> "${common}/info/exclude"
  done
  trust "${dir}" true
}

# The pane of a terminal, from herdr-app ls
pane_of() { # pane_of <terminal>
  herdr-app ls | python3 -c '
import json, sys
for s in json.load(sys.stdin)["spaces"]:
    for tab in s["tabs"]:
        for x in tab["terminals"]:
            if x["terminal"] == sys.argv[1]: print(x["pane"]); sys.exit()
sys.exit(1)' "$1"
}

# A JSON field of the text on stdin
json_field() { # json_field <field>
  python3 -c '
import json, sys
print(json.load(sys.stdin)[sys.argv[1]])' "$1"
}

# The pane.split request, as JSON. With a brief it starts Claude.
# Herdr starts programs without the user's shell profile, so pass on
# CLAUDE_CONFIG_DIR or Claude uses another login and trust list.
split_args() { # split_args <direction> <pane> [<brief> <model>]
  python3 - "$@" <<'EOF'
import json, os, sys
direction, pane, *rest = sys.argv[1:]
req = {"direction": direction, "pane": pane}
if rest:
    brief, model = rest
    claude = ["claude", *(["--model", model] if model else []),
              open(brief).read().rstrip()]
    cfg = os.environ.get("CLAUDE_CONFIG_DIR")
    req["argv"] = ["/usr/bin/env", f"CLAUDE_CONFIG_DIR={cfg}", *claude] \
        if cfg else claude
print(json.dumps(req))
EOF
}

# Opens the worktree's space as two panes: a shell left, Claude right,
# started with the brief
open_two() {
  local dir="$1" brief="$2" branch name out pane
  prepare "${dir}" "${brief}"
  branch="$(git -C "${dir}" branch --show-current)"
  name="${dir#"${root}/.worktrees/"}"
  out="$(herdr-app 'do' space.new --name "${branch}" --tab "${name}" \
    --folder "${dir}" --focus false)"
  # space.new answers with the terminal; the split needs its pane
  pane="$(pane_of "$(json_field terminal <<<"${out}")")" \
    || die "no pane for the new space: ${out}"
  herdr-app 'do' pane.split "$(split_args right "${pane}" "${brief}" "")" \
    >/dev/null
  echo "worktree: ${dir} on ${branch}, Herdr space \"${branch}\""
}

# The size of a terminal, from hc get
# size_of <terminal> cols|rows
size_of() {
  hc get "$1" --json | json_field "$2"
}

# Moves a border one step of <px> and waits up to a second for the size
# of the terminal to change. A step can leave the size the same: a row
# is about 17 px and a step 16 px, so the border can move less than a
# row. Returns 0 when the size moved the way it meant, 2 when it stayed
# the same for 1 s, and 1 when it moved the other way or a call failed.
# step <pane> <direction> <terminal> cols|rows <px> grow|shrink
step() {
  local pane="$1" dir="$2" term="$3" field="$4" px="$5" want="$6"
  local before now j
  before="$(size_of "${term}" "${field}")" || return 1
  herdr-app 'do' pane.resize \
    "{\"pane\":\"${pane}\",\"direction\":\"${dir}\",\"px\":${px}}" \
    >/dev/null || return 1
  for ((j = 0; j < 10; j++)); do
    sleep 0.1
    now="$(size_of "${term}" "${field}")" || return 1
    [[ "${now}" == "${before}" ]] && continue
    if [[ "${want}" == grow ]]; then
      ((now > before)) && return 0
    else
      ((now < before)) && return 0
    fi
    return 1
  done
  return 2
}

# Runs one step for a resize loop and counts the steps in a row that
# left the size the same, in the loop's variable same. Fails when the
# resize must stop: a step failed or went the other way, or this was
# the third step in a row that changed nothing.
# nudge <step arguments>
nudge() {
  local rc=0
  step "$@" || rc=$?
  case "${rc}" in
    0) same=0 ;;
    2) same=$((same + 1)); ((same < 3)) ;;
    *) return 1 ;;
  esac
}

# Sizes the left column: at least 78 columns, so the table of a branch
# does not wrap, and at most one step of 40 px (5 columns) more. It
# never takes more than half of the columns. The status pane has one
# border, the right one, and moves it: right grows the column, left
# shrinks it.
# resize_cols <status terminal> <status pane> <planner terminal>
resize_cols() {
  local term="$1" pane="$2" other="$3" i a b same=0
  for ((i = 0; i < 30; i++)); do
    a="$(size_of "${term}" cols)" || return 1
    b="$(size_of "${other}" cols)" || return 1
    if ((a < 78)); then
      (((a + 5) * 2 <= a + b)) || return 1
      nudge "${pane}" right "${term}" cols 40 grow || return 1
    elif ((a > 83)); then
      nudge "${pane}" left "${term}" cols 40 shrink || return 1
    else
      return 0
    fi
  done
  return 1
}

# Sizes the three left panes in rows, checking after each step. The
# status pane moves the border between status and watch (up shrinks
# the status pane, down grows it) and gets 5 rows. The shell pane moves
# the border between watch and shell (up grows the shell pane, down
# shrinks it) until the watch pane has 30% to 37% of the column's rows.
# The watch pane is never resized. Steps are 16 px, a little under a
# row, so a step can leave a pane's rows the same. The resize goes on
# past it and stops after three such steps in a row, or at once when a
# step moves the rows the other way. No step takes the watch or shell
# pane under 5 rows.
# resize_rows <status t> <status p> <watch t> <shell t> <shell p>
resize_rows() {
  local st="$1" sp="$2" wt="$3" ht="$4" hp="$5" i a b c total same=0
  for ((i = 0; i < 80; i++)); do
    a="$(size_of "${st}" rows)" && b="$(size_of "${wt}" rows)" \
      && c="$(size_of "${ht}" rows)" || return 1
    total=$((a + b + c))
    ((total >= 15)) || return 1
    if ((a > 5)); then
      nudge "${sp}" up "${st}" rows 16 shrink || return 1
    elif ((a < 5)); then
      ((b > 5)) || return 1
      nudge "${sp}" down "${st}" rows 16 grow || return 1
    elif ((b * 100 < total * 30)); then
      ((c > 5)) || return 1
      nudge "${hp}" down "${ht}" rows 16 shrink || return 1
    elif ((b * 100 > total * 37)); then
      ((b > 5)) || return 1
      nudge "${hp}" up "${ht}" rows 16 grow || return 1
    else
      return 0
    fi
  done
  return 1
}

# Prints a warning and types it into the planner's terminal, so the
# planner can tell the user. A failed hc send does not stop the script.
# warn <planner terminal> <text>
warn() {
  echo "worktree: warning: $2" >&2
  hc send "$1" "worktree: warning: $2" >/dev/null 2>&1 || true
}

# The sizes of terminals, as "name N, name N", with ? for one that
# can't be read. sizes cols|rows <name> <terminal> ...
sizes() {
  local field="$1" out="" n
  shift
  while (($# >= 2)); do
    n="$(size_of "$2" "${field}" 2>/dev/null)" || n="?"
    out+="${out:+, }$1 ${n}"
    shift 2
  done
  echo "${out}"
}

# Opens the worktree's space as the work item layout: three panes in
# the left column (kobo status, kobo watch and a shell) and the planner
# on the right
open_space() {
  local dir="$1" brief="$2" model="${3:-}" branch name out shown space
  local st_t st_p plan_t plan_p w_t w_p sh_t sh_p t
  prepare "${dir}" "${brief}"
  branch="$(git -C "${dir}" branch --show-current)"
  name="${dir#"${root}/.worktrees/"}"

  shown="$(herdr-app status 2>/dev/null | json_field space)" || shown=""
  out="$(herdr-app 'do' space.new --name "${branch}" --tab "${name}" \
    --folder "${dir}" --focus false)"
  space="$(json_field space <<<"${out}")" || space=""
  st_t="$(json_field terminal <<<"${out}")"
  st_p="$(pane_of "${st_t}")" || die "no pane for the new space: ${out}"
  out="$(herdr-app 'do' pane.split \
    "$(split_args right "${st_p}" "${brief}" "${model}")")"
  plan_t="$(json_field terminal <<<"${out}")"
  plan_p="$(json_field pane <<<"${out}")"
  out="$(herdr-app 'do' pane.split "$(split_args down "${st_p}")")"
  w_t="$(json_field terminal <<<"${out}")"
  w_p="$(json_field pane <<<"${out}")"
  out="$(herdr-app 'do' pane.split "$(split_args down "${w_p}")")"
  sh_t="$(json_field terminal <<<"${out}")"
  sh_p="$(json_field pane <<<"${out}")"

  for t in "${st_p}:kobo status" "${w_p}:kobo watch" "${sh_p}:shell" \
    "${plan_p}:planner"; do
    herdr-app 'do' pane.rename \
      "{\"pane\":\"${t%%:*}\",\"name\":\"${t#*:}\"}" >/dev/null \
      || echo "worktree: warning: could not name pane ${t%%:*}" >&2
  done
  for t in "${st_t}:status" "${w_t}:watch" "${sh_t}:shell" \
    "${plan_t}:planner"; do
    { hc label "${t%%:*}" "openkata.pane=${t#*:}" \
      && hc label "${t%%:*}" "openkata.worktree=${dir}"; } >/dev/null \
      || echo "worktree: warning: could not label ${t%%:*}" >&2
  done
  local status_cmd
  status_cmd="$(printf %q "${root}/bin/kobo") status --watch"
  hc send "${st_t}" "${status_cmd}" >/dev/null \
    || echo "worktree: warning: could not start kobo status" >&2

  if [[ -n "${space}" ]] \
    && herdr-app 'do' space.select "{\"id\":\"${space}\"}" >/dev/null; then
    resize_cols "${st_t}" "${st_p}" "${plan_t}" \
      || warn "${plan_t}" "could not size the columns ($(sizes cols \
        "left column" "${st_t}" planner "${plan_t}")): drag the borders"
    resize_rows "${st_t}" "${st_p}" "${w_t}" "${sh_t}" "${sh_p}" \
      || warn "${plan_t}" "could not size the rows ($(sizes rows \
        status "${st_t}" watch "${w_t}" shell "${sh_t}")): drag the borders"
    if [[ -n "${shown}" ]]; then
      herdr-app 'do' space.select "{\"id\":\"${shown}\"}" >/dev/null || true
    fi
  else
    echo "worktree: warning: could not show the space to resize" >&2
  fi
  echo "worktree: ${dir} on ${branch}, Herdr space \"${branch}\""
}

# Removes the worktree and branch, then closes the space
remove() {
  local branch="$1" dir space out
  dir="$(git -C "${root}" worktree list --porcelain \
    | awk -v b="refs/heads/${branch}" \
      '/^worktree /{w=substr($0,10)} $0=="branch "b{print w}')"
  [[ -n "${dir}" ]] || die "no worktree on branch ${branch}"
  [[ -z "$(git -C "${dir}" status --porcelain)" ]] \
    || die "${dir} has uncommitted changes"
  git -C "${root}" merge-base --is-ancestor "${branch}" main \
    || die "${branch} isn't merged into main"
  space="$(space_of "${dir}")"

  git -C "${root}" worktree remove --force "${dir}"
  trust "${dir}" false
  # -D: the merge into main was checked above. -d would compare with the
  # branch the main checkout is on, which may not be main.
  git -C "${root}" branch -D "${branch}"
  echo "worktree: ${branch} and its worktree removed"
  if [[ -z "${space}" ]]; then
    echo "worktree: no Herdr space shows ${dir}; nothing to close"
    return 0
  fi
  # Last, and said first: closing ends its terminals, maybe this one
  echo "worktree: closing Herdr space ${space} (a session in it ends too)"
  out="$(herdr-app 'do' space.close \
    "{\"id\":\"${space}\",\"confirmed\":true}" 2>&1)" || true
  # Herdr can accept a close and leave the space open: look again
  sleep 2
  if [[ -n "$(space_of "${dir}")" ]]; then
    echo "worktree: the space is still open; close it by hand." \
      "Herdr answered: ${out:-nothing}"
  else
    echo "worktree: Herdr space closed"
  fi
}

main() {
  local usage="usage: new <type/name> <brief-file>"
  usage+=" | open <worktree-dir> <brief-file> [model]"
  usage+=" | remove <type/name>"
  case "${1:-}" in
    new) [[ $# == 3 ]] || die "${usage}"; new "$2" "$3" ;;
    open) [[ $# == 3 || $# == 4 ]] || die "${usage}"
      open_space "$2" "$3" "${4:-}" ;;
    remove) [[ $# == 2 ]] || die "${usage}"; remove "$2" ;;
    *) die "${usage}" ;;
  esac
}

main "$@"
