# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`, and adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. Then it rebases onto
  the fetched hash: verified by `internal/factory/sync.go:41-97`
- [x] 2. The run syncs before each build and round, through
  `RoundsSynced` (`internal/factory/verify.go:541`), and once more
  before the PR writer (`cmd/kobo/run.go:347`). A resume at `verified`
  skips the rounds and syncs only before the PR writer
  (`cmd/kobo/run.go:328`): verified by `TestRoundsSyncedOrder` and
  `TestVerifyAndOpenLateRebase`
- [x] 3. The synced hash is saved as `Run.Base`
  (`internal/factory/state.go`) and set on the verifier by
  `SyncBranch` (`internal/factory/sync.go:198`). `pr.Base = run.Base`
  is set in `cmd/kobo/run.go`: verified by `TestSyncBranch` and
  `TestRunKeepsBase`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, the branch is
  left alone and the sync prints `origin/main has not moved.`:
  verified by `internal/factory/sync.go:56-58` and `TestSyncNoMove`
- [x] 5. A rebase prints `Rebased onto origin/main at <hash7>. Moved N
  commits.`: verified by `internal/factory/sync.go:134` and
  `TestSyncCleanRebase`
- [x] 6. Changes that are not committed stop the sync before the fetch
  and the rebase. The error names the files and nothing is stashed:
  verified by `internal/factory/sync.go:34-39` and
  `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's stderr (`Git.RunIn`,
  `internal/factory/apply.go:33`) and leaves the branch as it was:
  verified by `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `-c merge.conflictStyle=diff3`. A file
  counts as marked when it has stages 2 and 3 and a `<<<<<<< ` line.
  Marked files are added and the rebase continues at each stop:
  verified by `internal/factory/sync.go:97-132,158-188` and
  `TestSyncMarkedConflict` (two commits)
- [x] 9. The resolve task has the title `Resolve the conflicts of the
  rebase onto <hash7>`, the conflicted files as its Boundary, and
  Details that list each file with `git log -p` of
  `OldBase..Base`. The Details stop at 6000 characters and say that
  markers can stack. kobo commits the task to `tasks.md`: verified by
  `internal/factory/resolve.go:31-102`, `TestAddResolveTask` and
  `TestResolveDetailsCut`
- [x] 10. The Applier fails a try of a resolve task while a Boundary
  file has a marker line, with feedback that gives `file:line: text`:
  verified by `internal/factory/apply.go:283-287`,
  `internal/factory/resolve.go:104-136` and
  `TestApplyResolveTaskMarkers`. See Issues Found: only the first
  marker line of each file is named
- [ ] 11. The resolve task must build alone and first because kobo
  adds its number to the Depends of every other pending task. FAILED:
  `AddResolveTask` (`internal/factory/resolve.go:78-102`) writes only
  the new task, with `Depends: None` (`resolve.go:41`), and leaves the
  Depends of every other pending task unchanged. The build now holds
  back other tasks in the scheduler instead
  (`internal/factory/schedule.go:196-206`), which the spec does not
  ask for. `TestAddResolveTask` (`internal/factory/resolve_test.go:36`)
  does not check the other tasks' Depends. The rest of requirement 11
  holds. The fix task builds before the round. A late conflict sends
  the run back to a counted round (`cmd/kobo/run.go:347-382`, case
  "conflict" of `TestVerifyAndOpenLateRebase`)
- [x] 12. An unmarked conflict, such as a binary file or a delete,
  runs `git rebase --abort` and leaves the branch as it was. The error
  names the files and says to rebase by hand and run `kobo run` again.
  `fail` records stage `failed`: verified by
  `internal/factory/sync.go:110-120` and
  `TestSyncAbortsOnUnmarkedConflict` (delete and binary)

### The base of every diff

- [x] 13. The verifier's and the reviewer's diffs, the log and the
  evals' changed skills all start at `v.Base`
  (`internal/factory/verify.go:56-119,264`). No `merge-base main`
  remains in `internal/factory` or `cmd/kobo/run.go`: verified by
  `TestVerifyUsesTheBaseHash`, with the local `main` behind
- [x] 14. `make ci` runs with `BASE=<hash>` in the VM
  (`internal/factory/verify.go:216`). The bundle is `--all`, so it
  holds the base, an ancestor of `HEAD`: verified by
  `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at `p.Base`
  (`internal/factory/pr.go:122`), which is set from `run.Base` after
  the late sync: verified by reading `cmd/kobo/run.go`

### main moved after verification

- [x] 16. With no move, the PR step goes on: verified by the case
  "not moved" of `TestVerifyAndOpenLateRebase`
- [x] 17. A clean move runs `late.ci` alone, with no verifier or
  reviewer. A pass records the new `HEAD` as verified: verified by the
  case "moved, make ci passes" of `TestVerifyAndOpenLateRebase`
- [x] 18. A failed late `make ci` adds `Fix what make ci found after
  the rebase onto <hash7>` with the failed checks
  (`AddRebaseFixTask`, `internal/factory/verify.go:443`). Then a full
  round runs and counts: `run.Round` is not reset, since `Verified`
  is cleared. With no round left, `RoundsSynced` gives the
  "origin/main moved" message and suggests `--verification-rounds
  N+1` (`internal/factory/verify.go:528-532`): verified by
  `TestAddRebaseFixTask`, `TestRoundsSyncedLateNoRound` and the case
  "make ci fails" of `TestVerifyAndOpenLateRebase`
- [x] 19. A run that resumes at `verified` goes through the same late
  sync loop: verified by `cmd/kobo/run.go:328-347`

### The push

- [x] 20. With `Lease` set, which only `kobo run` sets
  (`cmd/kobo/run.go:438`), the push uses
  `--force-with-lease=refs/heads/<branch>:<hash>` with the hash of
  `refs/remotes/origin/<branch>`. The hash is empty when the ref is
  missing, and nothing reads `origin` before the push
  (`internal/factory/pr.go:353-358`): verified by
  `TestAppPublisherPushLease` (a new branch, and a rebased branch that
  replaces a pushed one)
- [x] 21. `(stale info)` returns an error that the branch on `origin`
  changed since kobo read it, and the push is not retried
  (`internal/factory/pr.go:360-362`): verified by
  `TestAppPublisherPushLeaseRefused`
- [x] 22. `kobo push` and `kobo number` do not change.
  `cmd/kobo/push.go` and the number code are not in the diff.
  `kobo push` builds `AppPublisher` without `Lease`, so it still makes
  a plain push: verified by `TestAppPublisherPushRefusesRewrite`

### Docs

- [x] 23. The "Syncing with main" section of
  `web/docs/architecture/kobo.md` covers the three sync points, the
  conflict handling and the push with a lease

### An open pull request

- [x] 24. `hasOpenPR` runs once before the VMs start
  (`cmd/kobo/run.go:155`). On an open pull request, the sync closure
  prints its message once and calls `keepBase`, which neither fetches
  nor rebases (`cmd/kobo/run.go:220-230,279-287`): verified by reading
  the code, `TestHasOpenPR` and `TestKeepBase`

### Acceptance criteria

- [x] Sync against a bare `origin`: no move, a clean rebase, a dirty
  worktree and a failed fetch: `internal/factory/sync_test.go`
- [ ] A conflict in two commits, with the resolve task in `tasks.md`
  and every other pending task depending on it. FAILED: no test
  checks the Depends of the other pending tasks, and the code does not
  add them (see requirement 11). The rest is covered by
  `TestSyncMarkedConflict`, `TestAddResolveTask` and the delete case
  of `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check, a try with a marker and a try
  without: `TestApplyResolveTaskMarkers`
- [x] A round whose diffs and `make ci` base are the synced hash,
  with the local `main` behind: `TestVerifyUsesTheBaseHash`
- [x] The PR step: no move, a move with `make ci` alone and the new
  `HEAD` verified, and a failed `make ci` that adds a fix task and
  runs a round: `TestVerifyAndOpenLateRebase`
- [x] The push with a lease: a new branch, a rebased branch over a
  pushed one, and a refused lease: `TestAppPublisherPushLease` and
  `TestAppPublisherPushLeaseRefused`
- [ ] `go test ./cmd/kobo/...` covers a run on a branch with an open
  pull request that does not sync and keeps the branch. FAILED: the
  tests cover only the parts. `TestHasOpenPR` tests the detection and
  `TestKeepBase` tests the stand-in. No test drives the `sync` closure
  in `build` (`cmd/kobo/run.go:220-230`), so a change that called
  `SyncBranch` on an open pull request would still pass. Commit
  `dd1c3fc` says this is not done
- [x] `make ci` passes: `/job/ci.md` lists every check as `ok`

`go test ./internal/factory/... ./cmd/kobo/...` passes.

## Out of Scope Verified

- Confirmed: nothing updates the local `main` of the main checkout.
  The sync fetches only `origin main`
- Confirmed: a branch with an open pull request is not rebased
  (`keepBase`)
- Confirmed: there is no sync during the build, between tasks. The
  sync runs only before `build` in `RoundsSynced`
- Confirmed: no second sync runs between the PR writer and the push.
  `openPR` does not sync
- Confirmed: `origin/main` is rebased onto, never merged

## Issues Found

- The resolve task gets no Depends edges. Only the scheduler holds
  back other tasks (`internal/factory/schedule.go:196-206`), and
  `tasks.md` does not record the order (requirement 11)
- `leftMarkers` names only the first marker line of each file
  (`internal/factory/resolve.go:104-116,127`), though its comment says
  it "names each marker line it finds". Requirement 10 asks for
  feedback that "names the lines". Commit `dd1c3fc` says this is not
  done
- The refused-lease message says the branch changed "since kobo read
  it" (`internal/factory/pr.go:361`). The spec says "since kobo last
  fetched it". The meaning is the same

## Beyond the Spec

- `Sync` stops early with its own error when an untracked file
  clashes with a file that `origin/main` adds
  (`internal/factory/sync.go:60-84`): not checked. Suggest: accept
- The marker check and the resolve task text also cover `||||||| `
  lines (`internal/factory/resolve.go:42,109,134`): not checked.
  Suggest: accept, or add to the spec
- The scheduler starts no other task while a resolve task is queued
  or running (`internal/factory/schedule.go:196-206`,
  `TestReadyRunsResolveTaskAlone`): not checked. Suggest: add to the
  spec in place of the Depends edges, or split out
- The late `make ci` writes `ci-late-N.log`
  (`internal/factory/verify.go:197`): not checked. Suggest: accept
- `AppPublisher.Lease`, an option so that only `kobo run` pushes with
  a lease (`internal/factory/pr.go:336`): not checked. Suggest: accept
- On an open pull request, `keepBase` takes the base from `git
  merge-base HEAD origin/main` (`cmd/kobo/run.go:279-287`): not
  checked. Suggest: add to the spec
- `Run.Late`, a field that is not saved, chooses the message of
  requirement 18 (`internal/factory/state.go`): not checked. Suggest:
  accept
- The late sync loops: after a late round, it syncs again before the
  PR writer (`cmd/kobo/run.go:347-382`): not checked. Suggest: add to
  the spec

Result: 23 of 24 requirements pass. Requirement 11 and two acceptance
criteria fail: no Depends edges, and no test of a run with an open PR.
`make ci` passed, and the factory and kobo tests pass.
