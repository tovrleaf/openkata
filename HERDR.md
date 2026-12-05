# Herdr

Follow this file only inside the Herdr app. Check first:

```bash
test -n "${HC_TERMINAL_ID:-}"
```

If the check fails, ignore this file and work as usual.

## New branches

Each new branch gets its own worktree under `.worktrees/` and its own
Herdr space. Name the branch as
[`rules/git-naming/RULE.md`](rules/git-naming/RULE.md) says, and name
the folder after the branch without its type. Run these from the main
checkout:

```bash
branch=feature/0033-example
dir="$PWD/.worktrees/${branch#*/}"
git worktree add -b "${branch}" "${dir}" main
herdr-app do space.new --name "${branch}" --folder "${dir}" \
  --focus false
```

Herdr shows the space under this project's space, because its folder is
inside the project. Tell the user the space's name, then do the work
in that folder.

Inside a worktree, do not create another one.

## Removing a worktree

When the branch is merged, and only when the user asks, remove the
worktree and close its space. Get the space ID from `herdr-app ls`:

```bash
git worktree remove "${dir}"
herdr-app do space.close --id <space-id> --confirmed true
```
