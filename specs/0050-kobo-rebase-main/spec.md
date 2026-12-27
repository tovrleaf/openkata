---
status: Implementing
depth: Standard
---

# kobo run Rebases the Branch onto origin/main

## Story

As the maintainer, I want `kobo run` to open a pull request that
merges cleanly into `main` as it is on GitHub. PR #68 (spec 0049)
opened with conflicts: PR #67 merged into `main` while the run of
0049 built and verified it. The run never saw that merge.

## Background

Checked on 2026-12-24, on `main` at `978b099`:

- `kobo run` never fetches. The verifier, the reviewer and the evals
  take their diff from `git merge-base main HEAD`
  (`internal/factory/verify.go:55`), and the PR writer does the same
  (`internal/factory/pr.go:120`). That is the local `main` of the main
  checkout, which moves only when the user pulls
- `make ci` runs in a VM from `git bundle create --all`. The VM clones
  the bundle and makes a local `main` from the host's `refs/heads/main`
  (`internal/sandbox/microsandbox.go:187`). So `make ci BASE=main` in
  the VM checks against the same stale `main`
- `CheckApproved` finds the approval commit by its subject, not its
  hash, so it still finds it after a rebase
  (`internal/factory/approve.go:218`)
- The run state's `Verified` holds the hash of the commit that passed
  verification (`cmd/kobo/run.go:267`). A rebase gives every commit of
  the branch a new hash
- Since spec 0047, `kobo number` reserves the number on the
  `specs-index` branch and does not push the work branch. So the push
  of `kobo run` is usually the branch's first. The branch can be on
  `origin` already in two cases. A run pushed it and stopped before
  the pull request opened. Or the work item got its number before
  0047, as this one did
- The app pushes to a URL, not to a remote, so git has no
  remote-tracking ref for the push. A plain `--force-with-lease` has
  nothing to compare against there
- Since spec 0047, `BeforePush` commits `usage.json` to the spec
  folder and records the new `HEAD` as verified, just before the push
  (`cmd/kobo/run.go`)
- `AppPublisher.Push` already runs `git fetch origin` as the user,
  after it pushes (`internal/factory/pr.go:348`). `origin` is the SSH
  URL in the user's checkout

## Requirements

### Sync with origin/main

1. A sync runs `git fetch origin main` as the user, as `kobo run`
   does after a push now, and rebases the work item's branch onto the
   fetched `origin/main`. It runs in the worktree on the host. The
   fetch runs with `GIT_TERMINAL_PROMPT=0`, and with
   `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` when the user set neither
   `GIT_SSH_COMMAND` nor `core.sshCommand`. So it fails, not waits,
   when it would ask for a password or a passphrase
2. `kobo run` syncs before it starts to build, before each
   verification round, and once more before the PR writer runs. A run
   that resumes at stage `verified` builds nothing, so it syncs only
   before the PR writer
3. A sync records the hash of `origin/main` it rebased onto, in the
   run state. That hash, not the name `origin/main`, is the base of
   everything the round or the PR step does after it
4. When `origin/main` is already an ancestor of `HEAD`, the sync
   changes nothing and says `origin/main has not moved.`
5. When the sync rebases, it says `Rebased onto origin/main at
   <hash7>.` and how many commits it moved
6. A worktree with changes that are not committed stops the run before
   the rebase, and names the files. The run does not stash them
7. A failed fetch stops the run, with git's error. The branch is left
   as it was

### A rebase that conflicts

8. kobo rebases with `merge.conflictStyle=diff3`. When the rebase
   stops, kobo looks at each unmerged file. It counts as marked when it
   has stages 2 and 3 and a line that starts with `<<<<<<< `. When all of them
   are marked, kobo commits them as they are, with their markers, and
   continues the rebase. It does so at each commit where the rebase
   stops, until the rebase ends
9. kobo then commits a fix task to `tasks.md`, titled `Resolve the
   conflicts of the rebase onto <hash7>`. Its Boundary is the files
   that conflicted. Its Details list those files. For each file they
   give the `origin/main` commits that changed it since the branch's
   old base, with their diffs. The Details stop at 6000 characters in
   all. They also say
   that markers can stack, when two commits changed the same lines
10. kobo does not commit the fix task's work while one of those files
    still has a line that starts with `<<<<<<< ` or `>>>>>>> `. The
    try fails with feedback that names the lines, as a failed check
    does
11. The run builds the fix task before the round, as it builds any
    pending task. The resolve task builds alone and first: the
    scheduler starts no other task while a resolve task is queued or
    running. No task builds on a tree that holds the markers. A
    conflict at the sync before the PR writer sends the run back to the
    rounds. The run builds the fix task and runs a full round. That
    round counts against `verification_rounds`
12. A stop with an unmerged file that is not marked stops the run.
    A binary file or a file one side deleted is not marked. kobo runs
    `git rebase --abort`. The branch is left as it was before the sync. The run
    stops with stage `failed`, names the files, and says to rebase
    onto `origin/main` by hand and run `kobo run` again

### The base of every diff

13. The verifier's and the reviewer's diffs start at the hash of
    requirement 3. So do the evals' list of changed skills and the log
    the agents read. Nothing in `kobo run` reads the local `main`
14. `make ci` in the VM gets `BASE=<that hash>`. The bundle holds the
    commit, since it is an ancestor of `HEAD`
15. The PR writer's diff and log start at the hash its sync recorded

### main moved after verification

16. When the sync before the PR writer changes nothing, the PR step
    goes on as now
17. When it rebases, `make ci` runs again on the rebased branch, and
    the verifier and reviewer do not. If `make ci` passes, the rebased
    `HEAD` is recorded as verified, and the PR step goes on
18. That `make ci` is not a round. If it fails, kobo commits a fix
    task to `tasks.md`, titled `Fix what make ci found after the rebase
    onto <hash7>`. It holds the failed checks, as a round's fix task
    does. The run then builds and runs a full round, which counts
    against `verification_rounds`. A full round after the late sync,
    from a conflict or a failed `make ci`, counts like any round. The
    round number only goes up, and the late round never gets a free
    round. When no round is left, the run stops before it builds. Its
    message says that `origin/main` moved after the last round
    allowed, and suggests `kobo run --verification-rounds <N+1>`. It
    does not say that verification failed. The check at the top of
    `RoundsSynced` gives this message for a late round, and a test
    covers it
19. A run that resumes at stage `verified` syncs before the PR writer
    too, by requirements 16 to 18

### The push

20. `kobo run` pushes the branch as the GitHub App with
    `--force-with-lease=refs/heads/<branch>:<hash>`. The hash is that
    of `refs/remotes/origin/<branch>`: what kobo last saw of the
    branch on `origin`. The fetch after each push keeps it current.
    When that ref is missing, the lease expects no branch. kobo never
    reads the hash from `origin` just before the push. A lease on that
    hash would refuse nothing
21. git reports a push the lease refuses as `(stale info)`. That stops
    the run, with a message that the branch on `origin` changed since
    kobo last fetched it. kobo does not retry the push
22. `kobo push` and `kobo number` do not change

### Docs

23. `web/docs/architecture/kobo.md` says where `kobo run` syncs, what
    it does on a conflict, and that it pushes with a lease

### An open pull request

24. Before its first sync, `kobo run` asks whether the branch has an
    open pull request. When it has, the run does not sync at all: not
    before the build, the rounds or the PR writer. It says once that
    the branch has an open pull request, so it does not rebase

## Out of Scope

- Updating the local `main` of the main checkout
- Rebasing the branch of a pull request that is already open.
  `kobo run` pushes nothing then, as now, and requirement 24 keeps it
  from syncing
- Syncing during the build, between tasks
- A second sync when `origin/main` moves after the last sync and
  before the push. GitHub shows that conflict on the pull request
- Merging `origin/main` into the branch, in place of a rebase

## Rejected Approaches

- **Stopping the run on every conflict.** The user wants the run to
  go on without them. The markers show the builder both sides, and the
  `origin/main` commits in the task say why the other side changed
- **Merging `origin/main` with the markers in a merge commit.** The
  next sync rebases, which drops the merge commit and meets the same
  conflict again
- **A full round after a rebase before the PR.** The verifier and the
  reviewer judge the branch's own diff, which a clean rebase leaves
  as it was. `make ci` catches what the new `main` breaks, in minutes
  and without an agent
- **Diffing against `origin/main` by name.** A later fetch would move
  it within a round. The round keeps the hash it rebased onto

## Risks

- **The fetch over SSH from a kobo pane** (`fetch.md`). `git fetch
  origin main` as the user works with no prompt, with or without the
  agent. **Passed**. The sync adds `BatchMode=yes`, so a key that would
  ask for a passphrase fails the fetch, not waits
- **Committing the conflict markers in a rebase** (`markers.md`). Two
  stops in one rebase carry their markers to the end, stacked.
  **Passed**, and the plan changed. A binary conflict has all three
  stages and no markers. So a file counts as marked only with a
  `<<<<<<< ` line. kobo sets the diff3 style
- **A lease to a URL** (`lease.md`). An explicit hash refuses a moved
  branch, an empty one refuses a branch that exists, and git reports
  both as `(stale info)`. **Passed**

## Acceptance Criteria

- `go test ./internal/factory/...` covers the sync against a bare
  repository as `origin`: no move, a clean rebase, a dirty worktree,
  and a failed fetch
- `go test ./internal/factory/...` covers a conflict in two commits.
  The rebase ends with the markers committed. `tasks.md` holds the
  resolve task, with the files and the `origin/main` commits. The
  scheduler starts no other task while the resolve task is queued or
  running. It also
  covers a delete conflict that aborts and leaves the branch as it was
- `go test ./internal/factory/...` covers the resolve task's check: a
  try that leaves a marker line fails with feedback, and one without
  markers commits
- `go test ./internal/factory/...` covers a round whose diffs and
  `make ci` base are the synced hash, while the local `main` is behind
- `go test ./cmd/kobo/...` covers the PR step. With no move, it goes
  on. A move runs `make ci` alone and records the new `HEAD` as
  verified. A failed `make ci` adds a fix task and runs a full round
- `go test ./internal/factory/...` covers the push with a lease. It
  covers a branch that is not on `origin`, and a rebased branch that
  replaces one a stopped run pushed. It also covers a refused lease:
  `origin` moved past `refs/remotes/origin/<branch>`, and the push
  fails with the message of requirement 21
- `go test ./cmd/kobo/...` covers a run on a branch with an open pull
  request: it does not sync, and the branch stays as it was
- `make ci` passes
