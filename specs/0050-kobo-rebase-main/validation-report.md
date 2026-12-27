# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`, and adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. It then rebases onto
  the fetched `origin/main`: verified by `internal/factory/sync.go:42-55`
  and `:96`, and by `TestSyncCleanRebase`
- [x] 2. The run syncs before the build and before each round
  (`RoundsSynced`, `internal/factory/verify.go:541-545`), and before
  the PR writer (`cmd/kobo/run.go:353`). A run that resumes at
  `verified` skips the rounds and syncs only before the PR writer
  (`cmd/kobo/run.go:335-337`): verified by `TestRoundsSyncedOrder` and
  `TestVerifyAndOpenResumes`
- [x] 3. The sync saves the `origin/main` hash in `Run.Base` and
  `Verifier.Base` (`internal/factory/sync.go:210-221`). `pr.Base` is
  read from `run.Base` when the PR step starts (`cmd/kobo/run.go:237`):
  verified by `TestSyncBranch` and `TestRunKeepsBase`
- [x] 4. When `origin/main` is already an ancestor of `HEAD`, the sync
  prints `origin/main has not moved.` and changes nothing:
  `internal/factory/sync.go:56-59`, `TestSyncNoMove`
- [x] 5. After a rebase it prints `Rebased onto origin/main at <hash7>.
  Moved N commits.`: `internal/factory/sync.go:132`,
  `TestSyncCleanRebase`
- [x] 6. A worktree with uncommitted changes stops the sync before the
  fetch and the rebase, names the files and does not stash them:
  `internal/factory/sync.go:34-40`, `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's stderr and leaves the branch as
  it was: `internal/factory/sync.go:47-49`,
  `internal/factory/apply.go:33`, `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `-c merge.conflictStyle=diff3`. A file
  counts as marked when it has stages 2 and 3 and a line that starts
  with `<<<<<<< `. kobo commits marked files at each stop and continues
  the rebase: `internal/factory/sync.go:96-130`, `markedConflict` at
  `:156-188`, `TestSyncMarkedConflict` (two commits)
- [x] 9. The resolve task gets the title `Resolve the conflicts of the
  rebase onto <hash7>`. Its Boundary is the conflicted files. Its
  Details hold `git log -p` of `OldBase..Base` for each file, capped at
  6000 characters in all, and say that markers can stack:
  `internal/factory/resolve.go:31-75`, `TestAddResolveTask` and
  `TestResolveDetailsCut`
- [ ] 10. No commit while a marker line is left: FAILED: the try fails
  and the work is not committed (`internal/factory/apply.go:283-287`).
  But the feedback names only the first marker line of each file, not
  "the lines". `markerLine` returns at the first match
  (`internal/factory/resolve.go:109-120`), and `leftMarkers` adds one
  entry per file (`internal/factory/resolve.go:131-133`). A file with
  three conflict hunks gets one line named. Its doc comment
  (`resolve.go:123-124`) claims it "names each marker line it finds".
  Commit `dd1c3fc` lists this as "Not done". `TestApplyResolveTaskMarkers`
  checks only one marker line
- [x] 11. A resolve task builds alone and first: while one is queued
  or running, no other task starts (`internal/factory/schedule.go:197-206`,
  `TestReadyRunsResolveTaskAlone`). A conflict at the late sync sends
  the run back to a full round that counts
  (`cmd/kobo/run.go:362-377`, `TestVerifyAndOpenLateRebase` "conflict")
- [x] 12. An unmerged file that is not marked (deleted on one side, or
  binary) makes kobo run `git rebase --abort` and return an error. The
  error names the files and says to rebase by hand and run `kobo run`
  again. `fail` sets stage `failed`: `internal/factory/sync.go:113-122`,
  `cmd/kobo/run.go:119,247`, `TestSyncAbortsOnUnmarkedConflict`
  (delete and binary)

### The base of every diff

- [x] 13. The verifier's diff, the reviewer's diff, the evals' changed
  skills and the log all start at `v.Base`
  (`internal/factory/verify.go:56-119,264`). A grep finds no
  `merge-base main` or read of the local `main` left in the
  `kobo run` path: `TestVerifyUsesTheBaseHash` (local `main` behind)
- [x] 14. `make ci BASE=<hash>` runs in the VM
  (`internal/factory/verify.go:216`), from a `--all` bundle that holds
  the ancestor: `TestVerifyUsesTheBaseHash`, `TestVerifyPasses`
- [x] 15. The PR writer's diff and log start at `p.Base`
  (`internal/factory/pr.go:122-139`), which is the `run.Base` that the
  late sync set

### main moved after verification

- [x] 16. When the late sync finds no move, the PR step goes on:
  `cmd/kobo/run.go:357-359`, `TestVerifyAndOpenLateRebase` "not moved"
- [x] 17. A clean late rebase runs `make ci` alone (`Verifier.CI`). When
  it passes, kobo records the rebased `HEAD` as verified:
  `cmd/kobo/run.go:360-368`, the test case "moved, make ci passes"
- [x] 18. When the late `make ci` fails, kobo commits the task `Fix what
  make ci found after the rebase onto <hash7>` with the failed checks
  (`internal/factory/verify.go:443-468`, `TestAddRebaseFixTask`) and
  runs a full round. The round number only goes up: `run.Verified` is
  cleared, so `RoundsSynced` does not reset it. When no round is left,
  the check at the top of `RoundsSynced` gives the "origin/main moved"
  message and suggests `--verification-rounds <N+1>`:
  `internal/factory/verify.go:526-535`, `TestRoundsSyncedLateNoRound`
- [x] 19. A run that resumes at `verified` goes through the same late
  loop: `cmd/kobo/run.go:335-353`

### The push

- [x] 20. With `Lease` set, which only `kobo run` does
  (`cmd/kobo/run.go:444`), the push uses
  `--force-with-lease=refs/heads/<branch>:<hash>`. The hash comes from
  `refs/remotes/origin/<branch>` and is empty when that ref is missing.
  kobo does not ask `origin` for it: `internal/factory/pr.go:353-359`,
  `TestAppPublisherPushLease` (new branch, and a rebased branch over
  one already pushed)
- [x] 21. A `(stale info)` refusal returns an error that says the branch
  on `origin` changed since kobo read it, with no retry:
  `internal/factory/pr.go:360-363`, `TestAppPublisherPushLeaseRefused`
- [x] 22. `kobo push` builds `AppPublisher` without `Lease`
  (`cmd/kobo/push.go:95`), so it pushes `[branch]` as before. The diff
  does not change `kobo number`

### Docs

- [x] 23. `web/docs/architecture/kobo.md` has a "Syncing with main"
  section. It covers the three sync points, conflicts with and without
  markers, `make ci` after a late rebase, and the push lease

### An open pull request

- [x] 24. `hasOpenPR` runs before the VMs and before any sync
  (`cmd/kobo/run.go:155`). On an open pull request `branchSync` never
  fetches or rebases, and prints the note once:
  `cmd/kobo/run.go:255-268`, `TestBranchSyncOpenPR`, `TestHasOpenPR`

### Acceptance criteria

- [x] Sync against a bare `origin`, for no move, a clean rebase, a
  dirty worktree and a failed fetch: `internal/factory/sync_test.go`
- [x] A conflict in two commits with the markers committed, the resolve
  task with its files and commits, the scheduler rule, and a delete
  conflict that aborts: `TestSyncMarkedConflict`, `TestAddResolveTask`,
  `TestReadyRunsResolveTaskAlone` and `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: a try that leaves a marker fails, and a
  try without markers commits: `TestApplyResolveTaskMarkers`
- [x] A round whose diffs and `make ci` use the synced hash while the
  local `main` is behind: `TestVerifyUsesTheBaseHash`
- [x] The PR step for no move, a move with `make ci` alone, and a
  failed `make ci`: `TestVerifyAndOpenLateRebase`
- [x] The push with a lease, for a new branch, a rebased branch and a
  refused lease: `TestAppPublisherPushLease` and
  `TestAppPublisherPushLeaseRefused`
- [x] A run on a branch with an open pull request: `TestBranchSyncOpenPR`
- [x] `make ci` passes: `/job/ci.md` shows every check ok. I also ran
  `go test ./internal/factory/... ./cmd/kobo/...`, and both packages
  passed

## Out of Scope Verified

- Confirmed: nothing updates the local `main` of the main checkout.
  The diff adds no `update-ref`, `pull` or `branch -f main`
- Confirmed: on a branch with an open pull request, the run does not
  rebase it (`branchSync`, `keepBase`)
- Confirmed: no sync between tasks. `Scheduler` and `Builder` do not
  call `Sync`
- Confirmed: no second sync between the PR writer and the push.
  `PullRequest.Open` does not call `Sync`. The late loop syncs again
  only after a late round, before the PR writer starts
- Confirmed: no merge of `origin/main`. `Sync` only rebases

## Issues Found

- `internal/factory/resolve.go:109-133`: the marker feedback names only
  the first marker line of each file (requirement 10, above)
- `internal/factory/pr.go:361`: the refusal message says "changed since
  kobo read it", while the spec says "since kobo last fetched it". The
  meaning is the same, so the requirement is checked. Noted for the
  wording only

## Beyond the Spec

- The resolve task's check and its Done-when also reject `||||||| `
  lines (`internal/factory/resolve.go:44,113`). The spec names only
  `<<<<<<< ` and `>>>>>>> `: not checked. Suggest: add to the spec, or
  accept
- `Sync` stops when an untracked file clashes with a file that
  `origin/main` adds (`internal/factory/sync.go:60-84`,
  `TestSyncUntrackedClash`): not checked. Suggest: add to the spec, or
  accept
- On an open pull request, `keepBase` takes the base from
  `git merge-base HEAD origin/main` with no fetch
  (`cmd/kobo/run.go:285-294`). The spec does not say what the base is
  in that case: not checked. Suggest: add to the spec
- The late `make ci` writes `ci-late-N.log`
  (`internal/factory/verify.go:196`): not checked. Suggest: accept
- `Run.Late`, an unsaved flag (`internal/factory/state.go:46-48`), and
  the `Rounds` wrapper that is kept around `RoundsSynced`: not checked.
  Suggest: accept
- The lease error and the docs tell the user to rebase onto or merge
  `origin/<branch>`, and warn that a plain fetch moves the lease
  (`internal/factory/pr.go:361`, `web/docs/architecture/kobo.md`): not
  checked. Suggest: accept
- The docs add a paragraph saying that `kobo push` pushes without a
  lease: not checked. Suggest: accept
- The spec folder has new review and validation reports, notes,
  `grilling.md` and `usage.json` from the factory's process: not
  checked. Suggest: accept

23 of 24 requirements and every acceptance criterion pass.
Requirement 10 fails: the resolve-task feedback names only the first
marker line of each file, not every marker line.
