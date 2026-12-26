# Risk: Reserving a Number on `specs-index`

Tested on 2026-12-23 with git 2.x, against a bare repository in the
scratchpad. Nothing was pushed to GitHub. Result: **passed**.

## What ran

`reserve.sh` beside this note makes a bare `origin` and two clones,
`a` and `b`. Each reservation builds a commit without a checkout. `git show`
reads the parent's `spec-numbers.txt`. `hash-object` writes the file
with one more line. `mktree` and `commit-tree` make the commit. A
plain `git push origin <commit>:refs/heads/specs-index` sends it. No `--force`.

| Step | Push | Result |
|---|---|---|
| `a` creates the branch with 0001 | `a` | accepted |
| both fetched; `a` adds 0002 | `a` | accepted |
| `b` adds its own 0002 on the old parent | `b` | rejected, not a fast-forward |
| `b` fetches and adds 0003 | `b` | accepted |
| `b` creates the branch again, with no parent | `b` | rejected, not a fast-forward |

The file on `origin` ended as:

```text
0001 feature/0001-x 2026-12-23
0002 feature/0002-a 2026-12-23
0003 feature/0003-b 2026-12-23
```

`git status` in `b` showed no change: the worktree was never touched.

## The repository's rules

`gh api repos/tovrleaf/openkata/rulesets` lists one ruleset, "main:
require build", on `~DEFAULT_BRANCH` only, with
`required_status_checks` and `pull_request`. Nothing applies to
`specs-index`, so the app can push it with the `contents: write` it
pushes work branches with today.

## What it means for the plan

- A rejected push is the signal to fetch and try the next number. A
  second "create" is rejected the same way, so two first runs of
  `kobo number` cannot both make the branch (req 3, 6)
- kobo must push without `--force` and without a lease. A plain push
  already refuses anything that is not a fast-forward
- kobo tells a rejected push from another failure by fetching again:
  if `origin/specs-index` moved, someone else won
