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
#     the local files and opens its Herdr space, as new does. Claude
#     starts with the model, when one is given.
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
  open_space "${dir}" "${brief}"
}

# Links in the local files and opens the worktree's space: a shell
# left, Claude right, started with the brief
open_space() {
  local dir="$1" brief="$2" model="${3:-}" branch name f out pane split
  [[ -f "${brief}" ]] || die "no brief file ${brief}"
  [[ "${dir}" == "${root}/.worktrees/"* && -d "${dir}" ]] \
    || die "${dir} isn't a worktree under ${root}/.worktrees/"
  command -v herdr-app >/dev/null || die "herdr-app isn't on PATH"
  branch="$(git -C "${dir}" branch --show-current)"
  name="${dir#"${root}/.worktrees/"}"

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

  out="$(herdr-app do space.new --name "${branch}" --tab "${name}" \
    --folder "${dir}" --focus false)"
  # space.new answers with the terminal; the split needs its pane
  pane="$(herdr-app ls | python3 -c '
import json, sys
t = json.loads(sys.argv[1])["terminal"]
for s in json.load(sys.stdin)["spaces"]:
    for tab in s["tabs"]:
        for x in tab["terminals"]:
            if x["terminal"] == t: print(x["pane"]); sys.exit()
sys.exit(1)' "${out}")" || die "no pane for the new space: ${out}"
  # Herdr starts programs without the user's shell profile, so pass on
  # CLAUDE_CONFIG_DIR or Claude uses another login and trust list
  split="$(python3 - "${pane}" "${brief}" "${model}" <<'EOF'
import json, os, sys
pane, brief, model = sys.argv[1:]
claude = ["claude", *(["--model", model] if model else []),
          open(brief).read().rstrip()]
cfg = os.environ.get("CLAUDE_CONFIG_DIR")
argv = ["/usr/bin/env", f"CLAUDE_CONFIG_DIR={cfg}", *claude] if cfg \
    else claude
print(json.dumps({"direction": "right", "pane": pane, "argv": argv}))
EOF
)"
  herdr-app do pane.split "${split}" >/dev/null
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
  out="$(herdr-app do space.close \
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
