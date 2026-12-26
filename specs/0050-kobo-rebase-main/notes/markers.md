# Risk test: commit the conflict markers in a rebase

Run on 2026-12-26 in a scratch repository, with git 2.54.0 and the
user's git config, which has a diff3 conflict style.

## What would prove it wrong

`git add` and `git rebase --continue` cannot carry the markers through
a rebase that stops more than once. Or the index cannot tell a conflict
with markers from a delete or a binary conflict.

## What ran

1. `main` changed line 2 of `a.txt`. The branch `work` changed the same
   line in two commits. `git rebase main` on `work`, and at each stop
   `git add` of the files `git diff --name-only --diff-filter=U` lists,
   then `GIT_EDITOR=true git rebase --continue`
2. `main` deleted `gone.txt` and changed the binary `b.bin`. The
   branch `work2` changed both. `git rebase main`, then
   `git ls-files -u`, a grep for `^<<<<<<< ` in `b.bin`, and
   `git rebase --abort`

## What came back

- Run 1 stopped twice, each time with stages 1, 2 and 3 of `a.txt`. It
  ended with both commits rebased. `a.txt` at `HEAD` holds the markers
  of the second stop around the markers of the first, each with the
  base (`|||||||`) and the commit's subject
- Run 2: `gone.txt` has stages 1 and 3, and no stage 2. `b.bin` has
  stages 1, 2 and 3, and no marker lines. `git rebase --abort` left
  `work2` at its old commit

## What it means

**Passed**, and the plan changed. The stages alone do not tell a binary
conflict apart: it has all three, as a text one does. So a file counts
as marked when it has stages 2 and 3 and a line in the worktree file
starts with `<<<<<<< `. Any other unmerged file aborts the rebase. The
markers stack when two commits conflict on the same lines. The resolve
task must say so. kobo sets `merge.conflictStyle=diff3` for the
rebase. Then the builder sees the base, whatever the user's config
says.
Requirements 8 and 9 say so
