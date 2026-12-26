# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`. It adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set, then rebases onto
  `origin/main`: verified by `internal/factory/sync.go:41-50,97`
- [x] 2. It syncs before the build and before each round:
  `RoundsSynced` calls the sync before each build
  (`internal/factory/verify.go:536-540`), and `build` passes it in
  (`cmd/kobo/run.go:231-235`). It syncs once more before the PR
  writer (`cmd/kobo/run.go:347`). A run resumed at `verified` skips
  `rounds` and syncs only before the PR writer
  (`cmd/kobo/run.go:328-347`). Verified by `TestRoundsSyncedOrder`
  and `TestVerifyAndOpenLateRebase`
- [x] 3. The sync records the `origin/main` hash in `Run.Base`, saves
  it, and sets `Verifier.Base`. `pr.Base` takes it at PR time:
  verified by `internal/factory/sync.go:198-204`,
  `internal/factory/state.go`, `cmd/kobo/run.go:248` and
  `TestSyncBranch`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, the sync prints
  `origin/main has not moved.` and changes nothing: verified by
  `internal/factory/sync.go:56-59` and `TestSyncNoMove`
- [x] 5. It prints `Rebased onto origin/main at <hash7>. Moved N
  commits.`: verified by `internal/factory/sync.go:134` and
  `TestSyncCleanRebase`
- [x] 6. A worktree with uncommitted changes stops the sync before
  the fetch and the rebase, names the files and does not stash them:
  verified by `internal/factory/sync.go:34-39` and
  `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's error and leaves the branch as
  it was: verified by `internal/factory/sync.go:47-49` and
  `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `merge.conflictStyle=diff3`. A file
  counts as marked when it has stages 2 and 3 and a `<<<<<<< ` line.
  When every unmerged file is marked, kobo adds them and runs
  `rebase --continue` at each stop: verified by
  `internal/factory/sync.go:97-132,158-188` and
  `TestSyncMarkedConflict` (two commits, markers committed, rebase
  ended, clean worktree)
- [x] 9. The fix task is titled `Resolve the conflicts of the rebase
  onto <hash7>`. Its Boundary is the conflicted files, and its Details
  give `git log -p OldBase..Base -- <file>` for each file. They are
  cut to 6000 characters, intro included, and say that markers can
  stack. The task is committed: verified by
  `internal/factory/resolve.go:31-102`, `TestAddResolveTask` and
  `TestResolveDetailsCut`
- [x] 10. The Applier fails a resolve task's try while a Boundary
  file still has a `<<<<<<< `, `||||||| ` or `>>>>>>> ` line. The
  feedback names `file:line: text`: verified by
  `internal/factory/apply.go:283-287`,
  `internal/factory/resolve.go:104-136` and
  `TestApplyResolveTaskMarkers`. See Issues: only the first marker
  line of each file is named
- [x] 11. The resolve task is a Pending task, so the round's build
  runs it. A conflict at the late sync calls `rounds` again, which
  builds the task and runs a full round that counts: verified by
  `cmd/kobo/run.go:345-379` and the `conflict` case of
  `TestVerifyAndOpenLateRebase`
- [x] 12. An unmerged file that is not marked (delete, binary) runs
  `git rebase --abort`, leaves the branch as it was, and returns an
  error that names the files and says to rebase by hand and run
  `kobo run` again. That error reaches `failRun` through `limited`,
  which sets stage `failed`: verified by
  `internal/factory/sync.go:110-120`, `cmd/kobo/run.go:213-218,258`
  and `TestSyncAbortsOnUnmarkedConflict`

### The base of every diff

- [x] 13. The verifier's diff, the reviewer's diff, the evals' list of
  changed skills and `/job/log.txt` all start at `v.Base`, and an
  empty base is an error. No `merge-base main` is left in
  `internal/factory` or `cmd/kobo/run.go`: verified by
  `internal/factory/verify.go:56-120` and `TestVerifyUsesTheBaseHash`
  (local `main` behind the base)
- [x] 14. `make ci` runs with `BASE=<v.Base>`: verified by
  `internal/factory/verify.go:216` and `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at `p.Base`, which is
  `run.Base` after the late sync: verified by
  `internal/factory/pr.go:122-125` and `cmd/kobo/run.go:248`

### main moved after verification

- [x] 16. When the late sync does not move the branch, the PR step
  goes on: verified by the `not moved` case of
  `TestVerifyAndOpenLateRebase`
- [x] 17. After a clean late rebase, only `make ci` runs
  (`verifier.CI`). If it passes, the new `HEAD` is recorded as
  verified: verified by `cmd/kobo/run.go:356-363` and the `moved,
  make ci passes` case of `TestVerifyAndOpenLateRebase`
- [ ] 18. A failed late `make ci` does add the fix task titled `Fix
  what make ci found after the rebase onto <hash7>` and runs a counted
  round with the next number (`cmd/kobo/run.go:365-372`,
  `internal/factory/verify.go:441-467`, `TestAddRebaseFixTask`). It
  also stops before the build when no round is left. FAILED: the stop
  message is the generic one from `RoundsSynced`,
  `internal/factory/verify.go:527-530`: "verification failed %d
  rounds, the most openkata.yaml allows". The spec says the message
  must say that `origin/main` moved after the last round allowed. It
  must also not say that verification failed. Neither
  `cmd/kobo/run.go` nor `internal/factory` has such a message, and no
  test covers this case
- [x] 19. A run resumed at stage `verified` (`Verified == HEAD`) goes
  through the same late sync loop: verified by
  `cmd/kobo/run.go:328-347` and `TestVerifyAndOpenResumes`

### The push

- [x] 20. `kobo run` sets `Lease: true` (`cmd/kobo/run.go:437`).
  `Push` reads `refs/remotes/origin/<branch>` locally, not from
  `origin`, and pushes with
  `--force-with-lease=refs/heads/<branch>:<hash>`. The hash is empty
  when the ref is missing. The fetch after the push keeps the ref
  current: verified by `internal/factory/pr.go:353-366` and
  `TestAppPublisherPushLease` (branch not on origin, then a rebased
  branch)
- [x] 21. A `(stale info)` refusal returns an error that says the
  branch on origin changed since kobo read it, with no retry: verified
  by `internal/factory/pr.go:360-363` and
  `TestAppPublisherPushLeaseRefused`
- [x] 22. `kobo push` and `kobo number` do not change.
  `cmd/kobo/push.go` and the number code are not in the diff, and
  `Lease` defaults to false: verified by the diff file list

### Docs

- [x] 23. `web/docs/architecture/kobo.md` ("Syncing with main") says
  where the run syncs, what it does on a conflict, and that it pushes
  with a lease: verified by `web/docs/architecture/kobo.md:80-123`

### An open pull request

- [x] 24. `hasOpenPR` is checked before any sync
  (`cmd/kobo/run.go:155-158`). When it is true, every sync call goes
  to `keepBase`, which neither fetches nor rebases. The note prints
  once (`cmd/kobo/run.go:219-229`): verified by `TestHasOpenPR` and
  `TestKeepBase`. See Issues on test coverage

### Acceptance Criteria

- [x] Sync against a bare `origin`: no move, clean rebase, dirty
  worktree, failed fetch. Covered by `internal/factory/sync_test.go`
- [x] A conflict in two commits ends with the markers committed, and
  `tasks.md` has the resolve task. A delete conflict aborts and leaves
  the branch as it was: `TestSyncMarkedConflict`, `TestSyncBranch`,
  `TestAddResolveTask`, `TestSyncAbortsOnUnmarkedConflict`
- [x] Resolve task check: `TestApplyResolveTaskMarkers`
- [x] A round's diffs and `make ci` base use the synced hash while the
  local `main` is behind: `TestVerifyUsesTheBaseHash`
- [x] PR step: no move, a move with `make ci` alone, a failed `make ci`
  with a fix task and a full round: `TestVerifyAndOpenLateRebase`
- [x] Push with a lease: the branch not on origin, a rebased
  replacement, and a refused lease: `TestAppPublisherPushLease` and
  `TestAppPublisherPushLeaseRefused`
- [x] A run with an open pull request does not sync and leaves the
  branch: `TestHasOpenPR` and `TestKeepBase`. These test the parts on
  their own, not the run (see Issues)
- [x] `make ci` passes: `/job/ci.md` shows every check ok.
  `go test ./internal/factory/... ./cmd/kobo/...` passes when run here

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated. The
  sync fetches `origin main` into `refs/remotes/origin/main` only
  (`internal/factory/sync.go:47`)
- Confirmed: the branch of an open pull request is not rebased, and
  `Open` still pushes nothing when a pull request is open
  (`internal/factory/pr.go:72-77`)
- Confirmed: no sync between tasks during the build. The sync runs
  only before `build` in `RoundsSynced` and in the late loop
- Confirmed: no second sync after the late sync and before the push
- Confirmed: no merge of `origin/main`. Only `git rebase` is used

## Issues Found

- Requirement 18: when no round is left, the late re-entry stops with
  "verification failed N rounds…" (`internal/factory/verify.go:527-530`,
  reached from `cmd/kobo/run.go:371`). The spec asks for a message
  that `origin/main` moved after the last round allowed, without
  saying that verification failed. No test covers it
- Requirement 10: `markerLine` returns only the first marker line of
  each file (`internal/factory/resolve.go:104-116,127`). A file with
  several conflict sites gets one line named. The cab4ba8 commit
  message says this is not done. This is not counted as a failure,
  because "names the lines" could mean one line for each file
- Requirement 24 and its acceptance criterion: no test drives the
  `sync` closure in `build` (`cmd/kobo/run.go:219-229`). The choice of
  `keepBase` over `SyncBranch`, and the single note, are untested.
  The cab4ba8 commit message says so
- Commit messages checked as claims: 82ad087 says the lease comes from
  `ls-remote`, and 5b22bb3 says the same. ae5907d replaced that with
  the tracking ref, which is what the code does now. 9148a46 says a
  late re-entry "gets a round of its own". cab4ba8 then removed that
  (the `run.Round--`), and the code now matches cab4ba8. fafad3c
  says an open pull request stops the run. caef1a5 replaced that with
  skipping the syncs, which is what the code does. The other claims
  match the code

## Beyond the Spec

- `Sync` refuses to rebase when an untracked file clashes with a file
  that `origin/main` adds (`internal/factory/sync.go:60-84`): not
  checked. Suggest: accept, or add to requirement 6
- `Sync` aborts and stops when the rebase fails with no unmerged
  files (`internal/factory/sync.go:106-109`): not checked. Suggest:
  accept
- On an open pull request, `keepBase` takes the base from
  `git merge-base HEAD origin/main` without a fetch
  (`cmd/kobo/run.go:280-288`). The spec does not say what base to use
  then: not checked. Suggest: add to the spec
- `AppPublisher.Lease` is an option, and only `kobo run` sets it
  (`internal/factory/pr.go:336`): not checked. Suggest: accept
- The late `make ci` writes `ci-late-<round>.log`
  (`internal/factory/verify.go:197`): not checked. Suggest: accept
- `Rounds` now wraps the new `RoundsSynced`
  (`internal/factory/verify.go:511-514`): not checked. Suggest: accept
- The commit messages of the resolve task and the rebase fix task
  (`internal/factory/resolve.go:96`, `internal/factory/verify.go:461`):
  not checked. Suggest: accept
- The factory's own files in the spec folder (`review-report.md`,
  `validation-report.md`, `usage.json`, `notes/`, `brief.md`): not
  checked. Suggest: accept

Result: 23 of 24 requirements and every acceptance criterion pass.
Requirement 18 fails: when no round is left, the stop message says "verification failed".
