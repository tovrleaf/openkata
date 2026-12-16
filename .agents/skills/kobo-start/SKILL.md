---
name: kobo-start
description: >
  Starts a work item for the kobo factory: a branch and a worktree from
  main, with the idea written to a brief. Use when the user wants the
  factory to build something, says "start a work item", "kobo new" or
  "let the factory do it". Runs from the main checkout only, and does
  not plan or build in this session.
---

# Start a Work Item

A work item is one branch from idea to pull request. This skill makes
it. Planning happens next, in the work item's own worktree, with the
`kobo-plan` skill.

## Steps

1. **Get the idea in the user's words.** One or two sentences on what
   they want and why. Do not research or design it here: the planning
   session does that.
2. **Check where you are.** Run
   `git rev-parse --git-dir --git-common-dir`. If the two differ, you
   are in a worktree: stop, and tell the user to start the work item
   from the main checkout.
3. **Make the work item.** From the main checkout, run:

   ```bash
   kobo new "<idea>"
   ```

   Build `bin/kobo` first with `go build -o bin/kobo ./cmd/kobo/` if
   `kobo` is not on the PATH, and run `bin/kobo`. The branch is
   `feature/<slug>`, from the first words of the idea. Pass
   `--slug <slug>` when those words make a poor branch name. The
   slug is lowercase words joined by hyphens.
4. **Hand over.** `kobo new` prints what happened:
   - In the Herdr app, it opened a space whose session starts
     planning. Tell the user the space's name.
   - Elsewhere, it printed a command that starts planning in the
     worktree. Give the user that command as it was printed.

## Boundaries

- Do not plan, write a spec or change code in this session
- Do not make the branch or worktree by hand: `kobo new` writes the
  brief where `kobo-plan` looks for it
- One work item per idea. For a second idea, run `kobo new` again
