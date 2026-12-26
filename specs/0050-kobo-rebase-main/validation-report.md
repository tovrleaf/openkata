# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user, in the
  worktree, with `GIT_TERMINAL_PROMPT=0`, and adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. Then it rebases onto
  the fetched `origin/main`: verified by `internal/factory/sync.go:42-53`,
  `cmd/kobo/run.go:218-220` (`Git{Dir: root}`)
- [x] 2. Syncs before the build, before each round and before the PR
  writer. A resume at `verified` syncs only before the PR writer:
  verified by `internal/factory/verify.go:536-540` (sync before each
  build in `RoundsSynced`), `cmd/kobo/run.go:309-331`,
  `TestRoundsSyncedOrder`, `TestVerifyAndOpenLateRebase`
- [x] 3. The sync records the hash of `origin/main` in the run state, and
  that hash is the base for what follows: verified by `SyncBranch`
  (`internal/factory/sync.go`, `run.Base, v.Base = res.Base, res.Base`),
  `internal/factory/state.go` (`Base` field), `TestSyncBranch`
- [x] 4. No move prints `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-59`, `TestSyncNoMove`
- [x] 5. A rebase prints `Rebased onto origin/main at <hash7>.` and the
  number of commits moved: verified by `internal/factory/sync.go`
  (`Rebased onto origin/main at %s. Moved %d commits.`),
  `TestSyncCleanRebase`
- [x] 6. A worktree with uncommitted changes stops before the rebase and
  names the files, with no stash: verified by
  `internal/factory/sync.go:35-39`, `TestSyncDirtyWorktree`
- [x] 7. A failed fetch stops the run with git's error and leaves the
  branch as it was: verified by `internal/factory/sync.go:47-49`,
  `TestSyncFetchFails`, and the sync-error case of
  `TestVerifyAndOpenLateRebase`

### A rebase that conflicts

- [x] 8. Rebases with `merge.conflictStyle=diff3`. A file counts as
  marked with stages 2 and 3 and a `<<<<<<< ` line. When all are marked,
  kobo adds them and continues, at each stop: verified by
  `internal/factory/sync.go` (rebase loop, `markedConflict`),
  `TestSyncMarkedConflict` (two commits that conflict)
- [x] 9. Commits the resolve task with the title `Resolve the conflicts of
  the rebase onto <hash7>`, Boundary = conflicted files, Details = files
  with the `origin/main` commits and diffs since the old base, cut at
  6000 characters, and the note that markers can stack: verified by
  `internal/factory/resolve.go` (`ResolveTask`, `resolveDetails`,
  `resolveIntro`), `TestAddResolveTask`, `TestResolveDetailsCut`
- [x] 10. A try of the resolve task fails with feedback naming the lines
  while a Boundary file has a `<<<<<<< ` or `>>>>>>> ` line: verified by
  `internal/factory/apply.go:283-287`, `leftMarkers` in
  `internal/factory/resolve.go`, `TestApplyResolveTaskMarkers`
- [x] 11. The fix task is built before the round as a pending task. A
  conflict at the sync before the PR writer sends the run back to a full
  round that counts: verified by `cmd/kobo/run.go:327-360` (conflict
  skips make ci and calls `rounds` with the round count kept), the
  "conflict" case of `TestVerifyAndOpenLateRebase`
- [x] 12. An unmarked conflict (binary, delete) runs `git rebase --abort`,
  leaves the branch as it was, stops at stage `failed`, names the files
  and says to rebase by hand: verified by `internal/factory/sync.go`
  (abort path), `failRun` via `limited` in `cmd/kobo/run.go`,
  `TestSyncAbortsOnUnmarkedConflict` (delete and binary)

### The base of every diff

- [x] 13. The verifier's and reviewer's diffs, the evals' changed skills
  and the agents' log start at the synced hash. Nothing in `kobo run`
  reads the local `main`: verified by `internal/factory/verify.go:56-119,264`,
  `TestVerifyUsesTheBaseHash` (local `main` behind the base); a grep
  for `"main"` in `internal/factory` and `cmd/kobo/run.go` finds only
  the fetch, the branch-name guard and `kobo new`
- [x] 14. `make ci` in the VM gets `BASE=<hash>`: verified by
  `internal/factory/verify.go` (`"make ci BASE=" + v.Base`),
  `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at the hash of its sync:
  verified by `internal/factory/pr.go:122-125`, `cmd/kobo/run.go:238`
  (`pr.Base = run.Base`, set after the late sync)

### main moved after verification

- [x] 16. No move: the PR step goes on: verified by the "not moved" case
  of `TestVerifyAndOpenLateRebase`
- [x] 17. A move runs `make ci` alone, without verifier or reviewer. A
  pass records the rebased `HEAD` as verified: verified by
  `cmd/kobo/run.go:334-344`, `Verifier.CI` in
  `internal/factory/verify.go`, the "moved, make ci passes" case of
  `TestVerifyAndOpenLateRebase`
- [x] 18. A failed late `make ci` commits `Fix what make ci found after the
  rebase onto <hash7>` with the failed checks, then a full round that
  counts. With no round left, the run stops: verified by
  `AddRebaseFixTask` in `internal/factory/verify.go`,
  `cmd/kobo/run.go:346-351`, the round limit check in `RoundsSynced`,
  the "make ci fails" case of `TestVerifyAndOpenLateRebase`
- [x] 19. A run that resumes at `verified` syncs before the PR writer:
  verified by `cmd/kobo/run.go:309-331` (the late sync runs after the
  skip)

### The push

- [x] 20. `kobo run` pushes with
  `--force-with-lease=refs/heads/<branch>:<hash>`, where the hash is
  `refs/remotes/origin/<branch>`, empty when missing, never read from
  `origin` just before the push: verified by
  `internal/factory/pr.go:354-359`, `cmd/kobo/run.go:417`
  (`Lease: true`), `TestAppPublisherPushLease`
- [x] 21. A `(stale info)` refusal stops the run with a message that the
  branch on `origin` changed, with no retry: verified by
  `internal/factory/pr.go:361-363`, `TestAppPublisherPushLeaseRefused`
  (origin moved past the tracking ref)
- [x] 22. `kobo push` and `kobo number` do not change: verified by
  `cmd/kobo/push.go:95` (no `Lease`, plain push as before),
  `TestAppPublisherPushRefusesRewrite`; `cmd/kobo/number.go` is not in
  the diff

### Docs

- [ ] 23. `web/docs/architecture/kobo.md` says where `kobo run` syncs, what
  it does on a conflict, and that it pushes with a lease: FAILED: the
  lease paragraph is wrong. `web/docs/architecture/kobo.md` ("Syncing
  with main", last paragraph) says the lease is "set to the hash of the
  branch on `origin`, which it asks for just before the push". That is
  the behavior requirement 20 forbids, and the code no longer does it:
  since `ae5907d`, `internal/factory/pr.go:357` takes the hash from
  `refs/remotes/origin/<branch>`. The sync points and the conflict
  handling are documented correctly

### An open pull request

- [ ] 24. Before its first sync, `kobo run` checks for an open pull
  request. When there is one, the run does not sync at all, says once
  that it does not rebase, and goes on: FAILED: `checkNoOpenPR`
  (`cmd/kobo/run.go:155-157`, `cmd/kobo/run.go:256-269`) stops the
  whole run with an error ("already has a pull request ... Push new
  commits with kobo push"). The run builds nothing and verifies
  nothing. The spec asks only that the syncs be skipped. Out of Scope
  says `kobo run` "pushes nothing then, as now", which
  `PullRequest.Open` already does (`internal/factory/pr.go:72-76`). The
  message does not say that the run does not rebase. The error is also
  returned without `fail`, so the run state is not set to `failed`.
  The acceptance test ("a run on a branch with an open pull request:
  it does not sync, and the branch stays as it was") is not met:
  `TestCheckNoOpenPR` (`cmd/kobo/run_test.go:393`) only checks that
  the helper returns an error

### Acceptance criteria

- [x] Sync against a bare `origin`: no move, a clean rebase, a dirty
  worktree, a failed fetch: `TestSyncNoMove`, `TestSyncCleanRebase`,
  `TestSyncDirtyWorktree`, `TestSyncFetchFails`
- [x] A conflict in two commits ends with markers committed and the
  resolve task in `tasks.md`, and a delete conflict aborts:
  `TestSyncMarkedConflict`, `TestSyncBranch`, `TestAddResolveTask`,
  `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: `TestApplyResolveTaskMarkers`
- [x] A round whose diffs and `make ci` base are the synced hash while
  the local `main` is behind: `TestVerifyUsesTheBaseHash`
- [x] The PR step: no move, a move with `make ci` alone, a failed
  `make ci`: `TestVerifyAndOpenLateRebase`
- [x] The push with a lease: a branch not on `origin`, a rebased branch
  replacing one already pushed, a refused lease:
  `TestAppPublisherPushLease`, `TestAppPublisherPushLeaseRefused`
- [ ] A run on a branch with an open pull request does not sync and the
  branch stays as it was: FAILED: see requirement 24; no test runs
  `kobo run` on such a branch
- [x] `make ci` passes: `/job/ci.md` reports every check ok; I also ran
  `go test ./internal/factory/... ./cmd/kobo/...`, which passed

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated. The
  sync fetches only `origin main` into `origin/main`
- Confirmed: the branch of an open pull request is not rebased. The
  run stops before any sync, which goes too far (requirement 24)
- Confirmed: no sync runs between tasks during the build. The sync runs
  only in `RoundsSynced` before `build` and in `verifyAndOpen`
- Confirmed: no second sync runs between the last sync and the push
- Confirmed: no merge of `origin/main`. Sync uses `git rebase`

## Issues Found

- `web/docs/architecture/kobo.md`, "Syncing with main", last paragraph:
  describes the old lease taken from `origin` just before the push
  (requirement 23)
- `cmd/kobo/run.go:155-157`: an open pull request stops the run instead
  of skipping the syncs. The error also skips `fail`, so `run.json`
  keeps its old stage (requirement 24)
- `internal/factory/sync.go:35`: the dirty check uses
  `git diff --name-only HEAD`, which ignores untracked files. Only
  untracked files that `origin/main` adds stop the sync. This reading
  of "changes that are not committed" is plausible, but the spec does
  not say so

## Beyond the Spec

- Sync stops when an untracked file clashes with a file `origin/main`
  adds (`internal/factory/sync.go:60-83`): not checked. Suggest: add to
  the spec, or accept
- The resolve task's marker check and text also cover `||||||| ` lines
  (`internal/factory/resolve.go`): not checked. Suggest: add to the
  spec, or accept
- The late `make ci` writes `ci-late-N.log` rather than
  `ci-round-N.log` (`internal/factory/verify.go`): not checked.
  Suggest: accept
- `AppPublisher.Lease` option, so only `kobo run` leases
  (`internal/factory/pr.go:337`): not checked. Suggest: accept
- `Rounds` is now a wrapper over `RoundsSynced`
  (`internal/factory/verify.go:511-514`): not checked. Suggest: accept
- Spec folder artifacts: `brief.md`, `notes/*.md`, `review-report.md`,
  `validation-report.md`, `usage.json`, and the spec edits of
  `9497266`: not checked. Suggest: accept

Result: 22 of 24 requirements pass; `make ci` and the package tests pass.
Failed: 23 (stale lease paragraph in the docs) and 24 (an open pull request stops the run rather than skipping the syncs).
