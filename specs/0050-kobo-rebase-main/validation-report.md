# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

- [x] 1. The sync fetches `origin main` as the user and rebases onto the
  fetched `origin/main` in the worktree, with `GIT_TERMINAL_PROMPT=0`.
  It adds `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set: verified by
  `internal/factory/sync.go:41-49,97`
- [x] 2. The run syncs before the build, before each round and before
  the PR writer. A run resumed at `verified` syncs only before the PR
  writer: verified by `RoundsSynced` (`internal/factory/verify.go:541`),
  `verifyAndOpen` (`cmd/kobo/run.go:340-391`), `TestRoundsSyncedOrder`
  and `TestVerifyAndOpenResumes`
- [x] 3. The sync records the `origin/main` hash in the run state, and
  that hash is the base of what follows: verified by
  `internal/factory/sync.go:50-54,198`, `state.go:39-40` and
  `TestRunKeepsBase`
- [x] 4. No move says `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-58` and `TestSyncNoMove`
- [x] 5. A rebase says `Rebased onto origin/main at <hash7>.` and the
  number of commits it moved: verified by `internal/factory/sync.go:134`
  and `TestSyncCleanRebase`
- [x] 6. A dirty worktree stops the run before the rebase, names the
  files and does not stash them: verified by
  `internal/factory/sync.go:34-39` and `TestSyncDirtyWorktree`
- [x] 7. A failed fetch stops the run with git's error and leaves the
  branch as it was: verified by `internal/factory/sync.go:47-49` and
  `TestSyncFetchFails`
- [x] 8. The rebase uses `merge.conflictStyle=diff3`. A file counts as
  marked when it has stages 2 and 3 and a `<<<<<<< ` line. kobo commits
  marked files and continues at each stop: verified by
  `internal/factory/sync.go:96-132,156-188` and
  `TestSyncMarkedConflict` (two commits, stacked markers, rebase ended)
- [x] 9. The resolve task has the right title, a Boundary with the
  conflicted files, and Details with the `origin/main` commits and
  their diffs. The Details stop at 6000 characters and say that markers
  can stack: verified by `internal/factory/resolve.go:18-74`,
  `TestAddResolveTask` and `TestResolveDetailsCut`
- [x] 10. A resolve-task try that leaves a `<<<<<<< ` or `>>>>>>> `
  line fails, with feedback that names every marker line: verified by
  `internal/factory/resolve.go:104-137`, `apply.go:283-287` and
  `TestApplyResolveTaskMarkers`, which checks lines 2 and 6. Round 9
  failed this because the feedback named only the first line; the fix
  is in `cb21e4a`
- [x] 11. The resolve task builds alone and first. A late conflict sends
  the run back to a full round that counts: verified by
  `internal/factory/schedule.go:185-222`,
  `TestReadyRunsResolveTaskAlone`, and the "conflict" case of
  `TestVerifyAndOpenLateRebase`
- [x] 12. An unmarked conflict (binary, or deleted on one side) aborts
  the rebase, leaves the branch as it was, names the files and says to
  rebase by hand. The run stops through `failRun`: verified by
  `internal/factory/sync.go:110-120`, `cmd/kobo/run.go:119` and
  `TestSyncAbortsOnUnmarkedConflict`
- [x] 13. The verifier's and the reviewer's diffs, the evals' changed
  skills and the agents' log start at the synced hash. Nothing reads
  the local `main`: verified by `internal/factory/verify.go:56,87,108,
  119,264` and `TestVerifyUsesTheBaseHash`. No `merge-base main` is
  left in `verify.go`, `pr.go` or `cmd/kobo/run.go`
- [x] 14. `make ci` in the VM gets `BASE=<hash>`: verified by
  `internal/factory/verify.go:216`
- [x] 15. The PR writer's diff and log start at the recorded hash:
  verified by `internal/factory/pr.go:122-138` and
  `cmd/kobo/run.go:237`
- [x] 16. When nothing moved, the PR step goes on: verified by the "not
  moved" case of `TestVerifyAndOpenLateRebase`
- [x] 17. A move runs only `make ci`. When it passes, the new `HEAD` is
  recorded as verified: verified by `cmd/kobo/run.go:362-370` and the
  "moved, make ci passes" case
- [x] 18. A failed late `make ci` adds the titled fix task and runs a
  full round that counts. The round number only goes up. With no round
  left, the run stops with the `origin/main moved` message and the
  `--verification-rounds <N+1>` hint: verified by
  `cmd/kobo/run.go:371-378`, `verify.go:443-462,521-535`,
  `TestAddRebaseFixTask`, the "make ci fails" case and
  `TestRoundsSyncedLateNoRound`
- [x] 19. A run resumed at `verified` syncs before the PR writer:
  verified by `cmd/kobo/run.go:340-345,355`
- [x] 20. The push uses `--force-with-lease=refs/heads/<branch>:<hash>`
  with the hash of `refs/remotes/origin/<branch>`, or an empty hash when
  that ref is missing, and never reads `origin` first: verified by
  `internal/factory/pr.go:354-359` and `TestAppPublisherPushLease`
- [x] 21. A `(stale info)` refusal stops the run with a message that the
  branch on `origin` changed, and kobo does not retry: verified by
  `internal/factory/pr.go:360-362` and
  `TestAppPublisherPushLeaseRefused`. The message says "changed since
  kobo read it" where the spec says "since kobo last fetched it". The
  meaning is the same
- [x] 22. `kobo push` and `kobo number` do not change. Only `kobo run`
  sets `Lease: true` (`cmd/kobo/run.go:444`), and `TestAppPublisherPush`
  and `TestAppPublisherPushRefusesRewrite` cover the plain push
- [x] 23. The docs say where `kobo run` syncs, what it does on a
  conflict and that it pushes with a lease: verified by
  `web/docs/architecture/kobo.md:82-130`
- [x] 24. With an open pull request the run does not sync at all, and
  says so once: verified by `cmd/kobo/run.go:155,252-294`,
  `TestHasOpenPR` and `TestBranchSyncOpenPR`
- [x] Acceptance criteria: each named test exists, and
  `go test ./internal/factory/... ./cmd/kobo/...` passes, run by the
  verifier. `/job/ci.md` reports that `make ci` passed every check

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated. No
  code fetches into or resets `refs/heads/main`
- Confirmed: an open pull request's branch is not rebased (requirement
  24)
- Confirmed: no sync runs between tasks during the build. The sync
  runs only in `RoundsSynced` before `build`, and in `verifyAndOpen`
- Confirmed: no second sync runs between the last sync and the push
- Confirmed: no code merges `origin/main` into the branch. The sync
  only rebases

## Issues Found

- None. The wording of the lease-refusal message differs a little from
  the spec (`internal/factory/pr.go:361`), as noted under requirement
  21

## Beyond the Spec

- The resolve task's check and its Done-when also reject `||||||| `
  lines (`internal/factory/resolve.go:42,110`): not checked. Suggest:
  add to the spec, or accept
- `Sync` stops when an untracked file clashes with a file that
  `origin/main` adds (`internal/factory/sync.go:60-84`,
  `TestSyncUntrackedClash`): not checked. Suggest: add to the spec, or
  accept
- On an open pull request, `keepBase` takes the base from
  `git merge-base HEAD origin/main` with no fetch
  (`cmd/kobo/run.go:284-294`): not checked. Suggest: add to the spec
- The late `make ci` writes `ci-late-N.log`
  (`internal/factory/verify.go:196`): not checked. Suggest: accept
- `Run.Late`, an unsaved flag, and the `Rounds` wrapper kept around
  `RoundsSynced`: not checked. Suggest: accept
- The lease error and the docs tell the user to rebase onto or merge
  `origin/<branch>`, and warn that a plain fetch moves the lease
  (`internal/factory/pr.go:361`, `web/docs/architecture/kobo.md:120-128`):
  not checked. Suggest: accept
- The docs say that `kobo push` pushes without a lease
  (`web/docs/architecture/kobo.md:129`): not checked. Suggest: accept
- The spec folder has new review and validation reports, notes,
  `brief.md` and `usage.json` from the factory's process: not checked.
  Suggest: accept

All 24 requirements and every acceptance criterion pass.
Round 9's failure, requirement 10, is fixed in `cb21e4a`.
