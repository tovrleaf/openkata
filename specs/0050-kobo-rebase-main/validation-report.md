# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`. It adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. Then it rebases onto
  the fetched hash: verified by `internal/factory/sync.go:41-53,98`
  and `TestSyncCleanRebase`
- [x] 2. `RoundsSynced` syncs before each build, so before the first
  build and before each round (`internal/factory/verify.go:536-541`).
  `verifyAndOpen` syncs once more before the PR writer. A run that
  resumes verified at `HEAD` skips the rounds and syncs only there:
  verified by `cmd/kobo/run.go:290-325`, `TestRoundsSyncedOrder` and
  `TestVerifyAndOpenLateRebase`
- [x] 3. `SyncBranch` saves the fetched hash to `run.Base` and
  `verifier.Base`, and `pr.Base` takes `run.Base`: verified by
  `internal/factory/sync.go` (`SyncBranch`), `cmd/kobo/run.go:214-235`
  and `TestSyncBranch`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, nothing changes
  and kobo prints `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-59` and `TestSyncNoMove`
- [x] 5. The rebase prints `Rebased onto origin/main at <hash7>.
  Moved N commits.`: verified by `internal/factory/sync.go:131` and
  `TestSyncCleanRebase`
- [x] 6. Changes that are not committed stop the sync before the
  fetch and the rebase. The message names the files and nothing is
  stashed. An untracked file that `origin/main` adds is now named too:
  verified by `internal/factory/sync.go:34-39,60-84` and
  `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's error before any rebase:
  verified by `internal/factory/sync.go:47-49` and
  `TestSyncFetchFails`, which checks that `HEAD` did not move

### A rebase that conflicts

- [x] 8. The rebase runs with `-c merge.conflictStyle=diff3`. A file
  counts as marked only with stages 2 and 3 and a `<<<<<<< ` line.
  When every unmerged file is marked, kobo adds them and continues, at
  each stop. Paths are now split on NUL: verified by
  `internal/factory/sync.go:98-129,159-190` and
  `TestSyncMarkedConflict`
- [x] 9. The resolve task has the spec's title, the conflicted files
  as Boundary, and Details with the `origin/main` commits of each file
  since the old base, cut to 6000 characters, with the note that
  markers can stack: verified by `internal/factory/resolve.go`,
  `TestAddResolveTask` and `TestResolveDetailsCut`
- [x] 10. The Applier fails a try of the resolve task while a
  Boundary file has a `<<<<<<< ` or `>>>>>>> ` line, with feedback
  that names the lines: verified by `internal/factory/apply.go` and
  `TestApplyResolveTaskMarkers`
- [x] 11. A conflict at a round's sync adds the resolve task before
  the build. A conflict at the late sync clears `Verified` and runs
  counted rounds: verified by `cmd/kobo/run.go:310-345` and the
  "conflict" case of `TestVerifyAndOpenLateRebase`
- [x] 12. An unmerged file that is not marked makes kobo run
  `git rebase --abort` and stop with the files named and the advice to
  rebase by hand. `failRun` sets stage `failed`: verified by
  `internal/factory/sync.go:110-122` and
  `TestSyncAbortsOnUnmarkedConflict` (delete and binary)

### The base of every diff

- [x] 13. The verifier, the reviewer, the evals and the log use
  `v.Base`. Nothing that `kobo run` calls runs `merge-base main`:
  verified by `internal/factory/verify.go`, a grep of
  `internal/factory` and `cmd/kobo`, and `TestVerifyUsesTheBaseHash`
  with the local `main` behind
- [x] 14. `make ci` runs as `make ci BASE=<hash>` in the VM: verified
  by `internal/factory/verify.go:216` and `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at `p.Base`, set from
  `run.Base` after the late sync: verified by
  `internal/factory/pr.go:122-125` and `cmd/kobo/run.go:235`

### main moved after verification

- [x] 16. With no move, the late loop ends and the PR step goes on:
  verified by `cmd/kobo/run.go:317-319` and the "not moved" case
- [x] 17. A clean rebase runs `verifier.CI` alone. A pass records the
  new `HEAD` as verified. The log now goes to `ci-late-N.log`:
  verified by `cmd/kobo/run.go:320-327`,
  `internal/factory/verify.go:192-198` and the "moved, make ci
  passes" case
- [x] 18. A failed `make ci` commits `Fix what make ci found after the
  rebase onto <hash7>` with the failed checks, then runs counted
  rounds that stop as before when none is left: verified by
  `AddRebaseFixTask` in `internal/factory/verify.go`,
  `cmd/kobo/run.go:329-341` and the "make ci fails" case
- [x] 19. A run that resumes at `verified` goes through the same late
  loop: verified by `cmd/kobo/run.go:290-310`

### The push

- [ ] 20. Push with a lease on the branch's hash on `origin`, fetched
  just before the push: FAILED. `AppPublisher.Push` takes the hash
  from the `refs/remotes/origin/<branch>` tracking ref
  (`internal/factory/pr.go:350-352`) and fetches nothing before the
  push. Nothing in `kobo run` fetches the branch either. `Sync`
  fetches only `main`. The tracking ref holds what the last push or
  fetch left, not the hash on `origin` at push time. A branch that is
  on `origin` with no tracking ref in the checkout gets an empty
  lease, and the push is refused. The spec expects the lease to hold
  the existing hash
- [x] 21. A push refused with `(stale info)` returns an error that
  the branch on `origin` changed since kobo fetched it, without a
  retry: verified by `internal/factory/pr.go:353-357`,
  `TestAppPublisherPushLease` and
  `TestAppPublisherPushRefusesUnfetchedCommit`
- [ ] 22. `kobo push` and `kobo number` do not change: FAILED.
  `kobo push` calls `factory.AppPublisher.Push`
  (`cmd/kobo/push.go:95-96`). That function now always passes
  `--force-with-lease` (`internal/factory/pr.go:352`). Before this
  branch it pushed without force, so git refused a push that was not
  a fast-forward. Now `kobo push` overwrites a rewritten branch on
  `origin` whenever `origin` still matches the tracking ref. Round 1's
  fix narrowed the lease but kept `kobo push` a force push. AGENTS.md
  says `/finish` pushes with `kobo push` and "never force pushes".
  `kobo number` is unchanged (`cmd/kobo/number.go:49`)

### Docs

- [x] 23. `web/docs/architecture/kobo.md:80-118` covers the three
  sync points, both kinds of conflict, `make ci` after a late rebase
  and the push with a lease: verified by reading the section. See
  Issues Found: its line on the lease does not match the code

### Acceptance criteria

- [x] Sync against a bare `origin`: no move, a clean rebase, a dirty
  worktree, a failed fetch: `TestSyncNoMove`, `TestSyncCleanRebase`,
  `TestSyncDirtyWorktree`, `TestSyncFetchFails`
- [x] A conflict in two commits, with the markers committed and the
  resolve task, and a delete conflict that aborts:
  `TestSyncMarkedConflict`, `TestAddResolveTask`, `TestSyncBranch`,
  `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: `TestApplyResolveTaskMarkers`
- [x] A round on the synced base with the local `main` behind:
  `TestVerifyUsesTheBaseHash`, with the order covered by
  `TestRoundsSyncedOrder`
- [x] The PR step with no move, a move and a failed `make ci`:
  `TestVerifyAndOpenLateRebase`
- [x] The push with a lease: a new branch, a rebased branch that
  replaces a pushed one, a refused lease: `TestAppPublisherPushLease`
- [x] `make ci` passes: `/job/ci.md`. I also ran
  `go test ./internal/factory/... ./cmd/kobo/...`, which passed

## Out of Scope Verified

- Confirmed: the local `main` is not updated. `Sync` fetches into
  `origin/main` and never writes `refs/heads/main`
- Confirmed: no sync runs between tasks. `RoundsSynced` syncs only
  before `build`
- Confirmed: no sync runs between the PR writer and the push
- Confirmed: kobo rebases and never merges `origin/main`
- Not confirmed: rebasing the branch of a pull request that is
  already open. `verifyAndOpen` runs the late sync
  (`cmd/kobo/run.go:310-345`) before `PullRequest.Open` checks for an
  open pull request (`internal/factory/pr.go:72-76`). A rerun after
  the PR opened rebases the local branch and can add tasks and run
  rounds, and only then pushes nothing. Commit `9c85cfa` lists this as
  "Not done"

## Issues Found

- `internal/factory/pr.go:350-352`: the lease reads the tracking ref
  with no fetch before it. See requirement 20
- `cmd/kobo/push.go:95-96`: `kobo push` still pushes with a lease, a
  kind of force push. See requirement 22
- `web/docs/architecture/kobo.md:115-116`: the docs say the lease is
  the hash "fetched just before the push". The code uses the tracking
  ref and fetches nothing before the push
- `cmd/kobo/run.go:310-345`: the late sync runs on a branch whose pull
  request is open. See Out of Scope Verified
- `internal/factory/apppublisher_test.go:109-132`: the last case of
  `TestAppPublisherPushLease` points `origin` at a second repository.
  `Push` no longer reads `origin`, so that setup does nothing. The
  case passes because of the tracking ref alone

## Beyond the Spec

- `factory.Rounds` stays as a wrapper around `RoundsSynced`
  (`internal/factory/verify.go:511-514`): not checked. Suggest: accept
- `Verifier.CI` and `fixTaskTitled` (`internal/factory/verify.go`):
  not checked. Suggest: accept
- `PullRequest.write`, `Verifier.Verify` and `Verifier.CI` fail with
  "has no base hash" when no base is set: not checked. Suggest: accept
- `SyncBranch` in the factory package, taken out of `cmd/kobo/run.go`:
  not checked. Suggest: accept
- The resolve task's Goal, Done when and Verify fields
  (`internal/factory/resolve.go`): not checked. Suggest: accept
- The error for an untracked file that `origin/main` adds
  (`internal/factory/sync.go:60-84`): not checked. Suggest: add to the
  spec

Result: 21 of 23 requirements pass. Failed: 20 (the lease is not
fetched before the push) and 22 (`kobo push` still force pushes).
One out-of-scope item is partly built: a rerun rebases the branch of
an open pull request. Tests and `make ci` pass.
