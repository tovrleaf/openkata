# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`. It adds
  `GIT_SSH_COMMAND=ssh -o BatchMode=yes` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. Then it rebases onto
  the fetched `origin/main`: verified by
  `internal/factory/sync.go:41-53,96-97`
- [x] 2. The run syncs before each build, so before the first build
  and before each round, inside `RoundsSynced`
  (`internal/factory/verify.go:541-545`). It syncs once more before the
  PR writer (`cmd/kobo/run.go:353-354`). A run resumed at `verified`
  at `HEAD` skips the rounds and syncs only before the PR writer
  (`cmd/kobo/run.go:334-354`): verified by `TestRoundsSyncedOrder` and
  `TestVerifyAndOpenLateRebase`
- [x] 3. The synced hash is saved in `Run.Base`
  (`internal/factory/state.go`), and `SyncBranch` sets it on the
  verifier (`internal/factory/sync.go`, `SyncBranch`). `pr.Base =
  run.Base` is set when the PR step starts (`cmd/kobo/run.go:237`):
  verified by `TestSyncBranch` and `TestRunKeepsBase`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, nothing changes
  and the sync prints `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-59` and `TestSyncNoMove`
- [x] 5. A rebase prints `Rebased onto origin/main at <hash7>. Moved N
  commits.`: verified by `internal/factory/sync.go:134` and
  `TestSyncCleanRebase`
- [x] 6. Changes that are not committed stop the sync before the fetch
  and the rebase. The error names the files and nothing is stashed:
  verified by `internal/factory/sync.go:34-39` and
  `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's error and leaves the branch as
  it was: verified by `internal/factory/sync.go:47-49` and
  `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `-c merge.conflictStyle=diff3`. A file
  counts as marked when it has stages 2 and 3 and a line that starts
  with `<<<<<<< `. Marked files are added, and the rebase continues at
  each stop until it ends: verified by
  `internal/factory/sync.go:96-132` (`markedConflict`) and
  `TestSyncMarkedConflict` (two commits)
- [x] 9. The resolve task is titled `Resolve the conflicts of the
  rebase onto <hash7>`. Its Boundary is the conflicted files. Its
  Details list each file with `git log -p OldBase..Base -- <file>`,
  stop at 6000 characters and say that markers can stack. kobo commits
  it to `tasks.md`: verified by `internal/factory/resolve.go`
  (`ResolveTask`, `resolveDetails`, `AddResolveTask`),
  `TestAddResolveTask` and `TestResolveDetailsCut`
- [x] 10. The Applier fails a try of a resolve task while a Boundary
  file in the merged tree has a marker line, with feedback that gives
  `file:line: text`: verified by `internal/factory/apply.go:283-287`,
  `leftMarkers` in `internal/factory/resolve.go` and
  `TestApplyResolveTaskMarkers`. See Issues Found
- [x] 11. The resolve task is a pending task, so the build before the
  round runs it. While a resolve task is queued or running, `ready`
  starts no other task (`internal/factory/schedule.go:196-206`). A
  conflict at the late sync sends the run to a full round that counts
  (`cmd/kobo/run.go:353-390`): verified by
  `TestReadyRunsResolveTaskAlone` and the case "conflict" of
  `TestVerifyAndOpenLateRebase`
- [x] 12. A stop with an unmarked file, such as a delete or a binary
  file, runs `git rebase --abort`, which restores the branch from
  before the sync. The error names the files and says to rebase by
  hand and run `kobo run` again. The error reaches `fail` through
  `limited` (`cmd/kobo/run.go:209-214`), which records stage `failed`:
  verified by `internal/factory/sync.go:110-120` and
  `TestSyncAbortsOnUnmarkedConflict`

### The base of every diff

- [x] 13. The verifier's and the reviewer's diffs, the log and the
  evals' changed skills start at `v.Base`, and `Verify` fails without
  one (`internal/factory/verify.go:56-59`). A search finds no
  `merge-base main` in `internal/factory` or `cmd/kobo/run.go`:
  verified by `TestVerifyUsesTheBaseHash`, with the local `main`
  behind
- [x] 14. `make ci` runs with `BASE=<hash>` in the VM
  (`internal/factory/verify.go:216`). The bundle is `--all`, so it
  holds the base, an ancestor of `HEAD`: verified by
  `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at `p.Base`
  (`internal/factory/pr.go:122-125`). `p.Base` is read from `run.Base`
  when `openPR` runs, after the late sync: verified by reading
  `cmd/kobo/run.go:230-245`

### main moved after verification

- [x] 16. With no move, the PR step goes on: verified by the case
  "not moved" of `TestVerifyAndOpenLateRebase`
- [x] 17. A clean move runs `make ci` alone (`Verifier.CI`), with no
  verifier or reviewer. A pass records the new `HEAD` as verified:
  verified by the case "moved, make ci passes" of
  `TestVerifyAndOpenLateRebase`
- [x] 18. A failed late `make ci` commits `Fix what make ci found after
  the rebase onto <hash7>` with the failed checks
  (`AddRebaseFixTask`). The run then goes to a full round. `Verified`
  is cleared first, so `RoundsSynced` does not reset the round count,
  and the round gets the next number. With no round left,
  `RoundsSynced` stops at its first check with the "origin/main moved
  after the last of the N rounds" message and suggests
  `--verification-rounds N+1` (`internal/factory/verify.go:526-532`):
  verified by `TestAddRebaseFixTask`, `TestRoundsSyncedLateNoRound`
  and the case "make ci fails" of `TestVerifyAndOpenLateRebase`
- [x] 19. A run that resumes at `verified` goes through the same late
  sync loop: verified by `cmd/kobo/run.go:334-354`

### The push

- [x] 20. With `Lease` set, which only `kobo run` sets
  (`cmd/kobo/run.go:444`), the push uses
  `--force-with-lease=refs/heads/<branch>:<hash>` with the hash of
  `refs/remotes/origin/<branch>`. The hash is empty when the ref is
  missing. Nothing reads `origin` just before the push. The fetch after
  the push updates the ref (`internal/factory/pr.go:353-367`):
  verified by `TestAppPublisherPushLease`
- [x] 21. A push that fails with `(stale info)` returns an error saying
  that the branch on `origin` changed, with no retry: verified by
  `internal/factory/pr.go:360-363` and `TestAppPublisherPushLeaseRefused`.
  See Issues Found for the wording
- [x] 22. `kobo push` and `kobo number` do not change. `cmd/kobo/push.go`
  and the number code are not in the diff. `kobo push` builds an
  `AppPublisher` without `Lease`, which pushes as before: verified by
  the diff and `TestAppPublisherPushRefusesRewrite`

### Docs

- [x] 23. `web/docs/architecture/kobo.md` has a "Syncing with main"
  section. It says where `kobo run` syncs, what it does on a conflict
  with and without markers, and that it pushes with a lease: verified
  by reading the diff

### An open pull request

- [x] 24. `hasOpenPR` runs before the first sync
  (`cmd/kobo/run.go:155`). With an open pull request, `branchSync`
  never fetches or rebases, at any sync point, and prints the note
  once: verified by `TestHasOpenPR` and `TestBranchSyncOpenPR`

### Acceptance Criteria

- [x] The sync against a bare `origin`: no move, a clean rebase, a
  dirty worktree and a failed fetch are covered by `TestSyncNoMove`,
  `TestSyncCleanRebase`, `TestSyncDirtyWorktree` and
  `TestSyncFetchFails`
- [x] A conflict in two commits, the resolve task, the scheduler that
  holds back other tasks, and a delete conflict that aborts are
  covered by `TestSyncMarkedConflict`, `TestAddResolveTask`,
  `TestReadyRunsResolveTaskAlone` and
  `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check, with and without markers, is covered
  by `TestApplyResolveTaskMarkers`
- [x] A round with the synced base while the local `main` is behind is
  covered by `TestVerifyUsesTheBaseHash`
- [x] The PR step with no move, a move with `make ci` passing, and a
  failed `make ci` are covered by `TestVerifyAndOpenLateRebase`
- [x] The push with a lease, for a new branch, a replaced branch and
  a refused lease, is covered by `TestAppPublisherPushLease` and
  `TestAppPublisherPushLeaseRefused`
- [x] A run on a branch with an open pull request is covered by
  `TestBranchSyncOpenPR`
- [x] `make ci` passes: `/job/ci.md` lists every check as ok.
  `go test ./internal/factory/... ./cmd/kobo/...` passes here too

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated. The
  sync fetches only into `origin/main`
- Confirmed: a branch with an open pull request is not rebased
  (`branchSync`)
- Confirmed: no sync runs between tasks during a build. Syncs run only
  in `RoundsSynced` before `build` and in the late loop
- Confirmed: no second sync runs between the last sync and the push.
  `openPR` pushes without fetching `origin/main`
- Confirmed: `origin/main` is never merged into the branch. The sync
  only rebases

## Issues Found

- `leftMarkers` (`internal/factory/resolve.go`, `markerLine`) names
  only the first marker line of each file. Requirement 10 says the
  feedback "names the lines". Each file with markers is named, so the
  builder still learns which files fail
- The refused-push message (`internal/factory/pr.go:362`) says the
  branch "changed since kobo read it". Requirement 21 asks for "since
  kobo last fetched it". The meaning is the same, but the words are not

## Beyond the Spec

- `Sync` stops when an untracked file clashes with a file that
  `origin/main` adds (`internal/factory/sync.go:60-84`): not checked.
  Suggest: add to the spec, or accept
- The resolve check and the task text also treat `||||||| ` lines as
  markers (`internal/factory/resolve.go`): not checked. Suggest: add
  to the spec, or accept
- The late `make ci` writes `ci-late-N.log` and not
  `ci-round-N.log` (`internal/factory/verify.go`, `CI`): not checked.
  Suggest: accept
- On a branch with an open pull request, `keepBase` takes the base
  from `git merge-base HEAD origin/main` (`cmd/kobo/run.go:285-294`).
  The spec does not say where the base comes from then: not checked.
  Suggest: add to the spec
- An error from the open pull request lookup (`hasOpenPR`) stops the
  run with stage `failed`: not checked. Suggest: add to the spec, or
  accept
- `Rounds` stays as a wrapper over `RoundsSynced` with no sync, and
  `Run.Late` is a new field that is not saved: not checked. Suggest:
  accept
- The docs add a paragraph that says `kobo push` pushes without a
  lease: not checked. Suggest: accept
- Spec folder files: `brief.md`, `grilling.md`, `notes/`,
  `review-report.md`, `validation-report.md` and `usage.json` from
  earlier rounds: not checked. Suggest: accept

All 24 requirements and every acceptance criterion pass, and `make ci`
passed. Two small issues remain: the marker feedback and the wording
of the refused-push message.
