# Herdr

Follow this file only inside the Herdr app. Check first:

```bash
test -n "${HC_TERMINAL_ID:-}"
```

If the check fails, ignore this file and work as usual.

## New branches

Each new branch gets its own worktree under `.worktrees/` and its own
Herdr space. The left pane of the space is a shell for the user. The
right pane is a new Claude session that does the work.

1. Name the branch as
   [`rules/git-naming/RULE.md`](rules/git-naming/RULE.md) says.
2. Write a short brief to the scratchpad. Give the task in the user's
   words, what you already know, and the skills or commands to use.
   The new session does the research.
3. From the main checkout, run:

   ```bash
   scripts/worktree.sh new <type/name> <brief-file>
   ```

   It makes `.worktrees/<name>` from main, links in the local files git
   doesn't keep, and opens the space with Claude started on the brief.
4. Tell the user the space's name. The work goes on in that session.
   Do not do it in this one too.

Inside a worktree, do not create another one.

## Removing a worktree

When the branch is merged into main, and only when the user asks, run
this from the main checkout:

```bash
scripts/worktree.sh remove <type/name>
```

It removes the worktree, deletes the branch and closes the space. It
stops if the worktree has uncommitted changes or the branch isn't
merged.
