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
#     the local files and opens its Herdr space with three panes. The
#     planner, on the right, is Claude on the brief, started with the
#     model when one is given. At the top left is the kobo run pane, a
#     shell with kobo status --watch typed into it. At the bottom left
#     is a shell for the user. The left column takes about 40% of the
#     width, and the kobo run pane about 60% of its height.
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

# Moves the border of a pane by 40 px a step until its size is reached:
# at most 42% of the two panes' columns, or at least 58% of their rows.
# Fails when a step fails or the size doesn't change in a second.
# resize_to <terminal> <pane> left|down <other terminal>
resize_to() {
  local term="$1" pane="$2" dir="$3" other="$4" field=columns
  local i j a b na nb done_
  [[ "${dir}" == down ]] && field=rows
  for ((i = 0; i < 30; i++)); do
    a="$(hc get "${term}" --json | json_field "${field}")"
    b="$(hc get "${other}" --json | json_field "${field}")"
    if [[ "${dir}" == left ]]; then
      ((a * 100 <= (a + b) * 42)) && return 0
    else
      ((a * 100 >= (a + b) * 58)) && return 0
    fi
    herdr-app 'do' pane.resize \
      "{\"pane\":\"${pane}\",\"direction\":\"${dir}\",\"amount\":40}" \
      >/dev/null || return 1
    done_=0
    for ((j = 0; j < 10; j++)); do
      sleep 0.1
      na="$(hc get "${term}" --json | json_field "${field}")"
      nb="$(hc get "${other}" --json | json_field "${field}")"
      if [[ "${na}" != "${a}" || "${nb}" != "${b}" ]]; then
        done_=1
        break
      fi
    done
    ((done_)) || return 1
  done
  return 1
}

# Opens the worktree's space as the work item layout: kobo run top
# left, the shell below it and the planner on the right
open_space() {
  local dir="$1" brief="$2" model="${3:-}" branch name out shown space
  local run_t run_p plan_t plan_p sh_t sh_p t
  prepare "${dir}" "${brief}"
  branch="$(git -C "${dir}" branch --show-current)"
  name="${dir#"${root}/.worktrees/"}"

  shown="$(herdr-app status 2>/dev/null | json_field space)" || shown=""
  out="$(herdr-app 'do' space.new --name "${branch}" --tab "${name}" \
    --folder "${dir}" --focus false)"
  space="$(json_field space <<<"${out}")" || space=""
  run_t="$(json_field terminal <<<"${out}")"
  run_p="$(pane_of "${run_t}")" || die "no pane for the new space: ${out}"
  out="$(herdr-app 'do' pane.split \
    "$(split_args right "${run_p}" "${brief}" "${model}")")"
  plan_t="$(json_field terminal <<<"${out}")"
  plan_p="$(json_field pane <<<"${out}")"
  out="$(herdr-app 'do' pane.split "$(split_args down "${run_p}")")"
  sh_t="$(json_field terminal <<<"${out}")"
  sh_p="$(json_field pane <<<"${out}")"

  for t in "${run_p}:kobo run" "${plan_p}:planner" "${sh_p}:shell"; do
    herdr-app 'do' pane.rename \
      "{\"pane\":\"${t%%:*}\",\"name\":\"${t#*:}\"}" >/dev/null \
      || echo "worktree: warning: could not name pane ${t%%:*}" >&2
  done
  for t in "${run_t}:kobo-run" "${plan_t}:planner" "${sh_t}:shell"; do
    { hc label "${t%%:*}" "openkata.pane=${t#*:}" \
      && hc label "${t%%:*}" "openkata.worktree=${dir}"; } >/dev/null \
      || echo "worktree: warning: could not label ${t%%:*}" >&2
  done
  local watch_cmd
  watch_cmd="$(printf %q "${root}/bin/kobo") status --watch"
  hc send "${run_t}" "${watch_cmd}" >/dev/null \
    || echo "worktree: warning: could not start kobo status" >&2

  if [[ -n "${space}" ]] \
    && herdr-app 'do' space.select "{\"id\":\"${space}\"}" >/dev/null; then
    if ! { resize_to "${run_t}" "${run_p}" left "${plan_t}" \
      && resize_to "${run_t}" "${run_p}" down "${sh_t}"; }; then
      echo "worktree: warning: could not resize the panes" >&2
    fi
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
