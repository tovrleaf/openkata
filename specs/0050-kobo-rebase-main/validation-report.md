# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync fetches `origin main` on the host, in the worktree,
  with `GIT_TERMINAL_PROMPT=0`, and adds
  `GIT_SSH_COMMAND=ssh -o BatchMode=yes` only when neither the
  variable nor `core.sshCommand` is set. It then rebases onto the
  fetched hash: verified by `internal/factory/sync.go:42-54,98`
- [x] 2. The sync runs before each build, so before the first build
  and each round (`RoundsSynced`, `internal/factory/verify.go:521-545`).
  It runs once more before the PR writer (`cmd/kobo/run.go:304-310`).
  A run verified at `HEAD` skips the rounds and syncs only before the
  PR writer (`cmd/kobo/run.go:287-289`): verified by reading and by
  `TestRoundsSyncedOrder` and `TestVerifyAndOpenResumes`
- [x] 3. The sync records `origin/main`'s hash in `run.Base` and
  `Verifier.Base` (`internal/factory/sync.go:207`). The round and the
  PR writer use that hash (`cmd/kobo/run.go:235`): verified by
  `TestSyncBranch` and `TestVerifyUsesTheBaseHash`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, the sync prints
  `origin/main has not moved.` and changes nothing:
  `internal/factory/sync.go:56-59`, `TestSyncNoMove`
- [x] 5. A rebase prints `Rebased onto origin/main at <hash7>. Moved N
  commits.`: `internal/factory/sync.go:135`, `TestSyncCleanRebase`
- [x] 6. Uncommitted changes stop the sync before the fetch and the
  rebase, and the error names the files, with no stash:
  `internal/factory/sync.go:35-40`, `TestSyncDirtyWorktree`
- [x] 7. A failed fetch returns git's error, which `Git.RunIn` builds
  from stderr (`internal/factory/apply.go:33`), and leaves the branch
  as it was: `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `merge.conflictStyle=diff3`. At each
  stop, every unmerged file needs stages 2 and 3 and a `<<<<<<< ` line
  (`markedConflict`, `internal/factory/sync.go:162-196`). Then kobo
  stages the files and continues: `internal/factory/sync.go:98-133`,
  `TestSyncMarkedConflict` (two commits that conflict)
- [x] 9. `AddResolveTask` commits the task `Resolve the conflicts of
  the rebase onto <hash7>`. Its Boundary is the files that conflicted.
  Its Details give, for each file, `git log -p` of
  `OldBase..Base`, capped at 6000 characters, and say that markers
  can stack: `internal/factory/resolve.go:17-110`, `TestAddResolveTask`,
  `TestResolveDetailsCut`
- [x] 10. The Applier fails a resolve task's try while a Boundary file
  has a `<<<<<<< ` or `>>>>>>> ` line, with feedback that names the
  file, the line number and the line: `internal/factory/apply.go:283-287`,
  `internal/factory/resolve.go:113-146`, `TestApplyResolveTaskMarkers`
- [x] 11. The resolve task is a Pending task that the next build runs.
  A conflict at the late sync clears `Verified` and calls the rounds.
  The round count carries on, so the round counts:
  `cmd/kobo/run.go:314-335`, case "conflict" of
  `TestVerifyAndOpenLateRebase`
- [x] 12. A file that is not marked makes kobo run `git rebase --abort`
  and return an error that names the files and says to rebase by
  hand. `fail` then sets stage `failed` (`cmd/kobo/run.go:487-489`):
  `internal/factory/sync.go:118-123`, `TestSyncAbortsOnUnmarkedConflict`
  (a delete conflict and a binary conflict, branch left as it was)

### The base of every diff

- [x] 13. The verifier's and the reviewer's diffs, the log and the
  evals' list of changed skills all start at `v.Base`
  (`internal/factory/verify.go:56-60,85,105,117,253`). No code that
  `kobo run` calls reads the local `main` (grep for `merge-base` and
  `"main"` in `internal/factory` and `cmd/kobo/run.go`):
  `TestVerifyUsesTheBaseHash`
- [x] 14. `make ci` runs as `make ci BASE=<hash>` from a bundle made
  with `--all`, which holds `HEAD` and so the base:
  `internal/factory/verify.go:221-228`
- [x] 15. The PR writer's diff and log start at `p.Base`, which is set
  from `run.Base` after the late sync: `internal/factory/pr.go:122-139`,
  `cmd/kobo/run.go:235`

### main moved after verification

- [x] 16. No move goes straight to the PR step: case "not moved" of
  `TestVerifyAndOpenLateRebase`
- [x] 17. A clean move runs `Verifier.CI` alone and, when it passes,
  records the new `HEAD` as verified: `cmd/kobo/run.go:314-321`, case
  "moved, make ci passes"
- [x] 18. A failed late `make ci` commits `Fix what make ci found after
  the rebase onto <hash7>` with the failed checks in Details
  (`AddRebaseFixTask`, `internal/factory/verify.go:461-487`). Then it
  runs the rounds, which count and stop when none is left
  (`internal/factory/verify.go:527-531`): case "make ci fails"
- [x] 19. A run that resumes at `verified` goes through the same late
  loop: `cmd/kobo/run.go:287-345`

### The push

- [x] 20. With `Lease` set, `AppPublisher.Push` asks `origin` for the
  branch's hash with `ls-remote` just before the push. It pushes with
  `--force-with-lease=refs/heads/<branch>:<hash>`, with an empty hash
  when the branch is not on `origin`. Only `kobo run` sets `Lease`:
  `internal/factory/pr.go:351-361`, `cmd/kobo/run.go:396`,
  `TestAppPublisherPushLease`
- [x] 21. A refusal that contains `(stale info)` returns an error
  saying the branch on `origin` changed, with no retry:
  `internal/factory/pr.go:362-365`, verified by reading. See the
  acceptance criterion on the push
- [x] 22. `kobo push` builds `AppPublisher` without `Lease`
  (`cmd/kobo/push.go:95`), so it pushes as before, and git refuses a
  rewritten branch. `kobo number` is not in the diff:
  `TestAppPublisherPushRefusesRewrite`

### Docs

- [x] 23. `web/docs/architecture/kobo.md`, section "Syncing with main",
  covers the three sync points, both kinds of conflict, `make ci`
  after a late rebase and the push with a lease. Its text on the lease
  matches the code

### Out of Scope

- [ ] Rebasing the branch of a pull request that is already open is
  out of scope: FAILED. `verifyAndOpen` runs the sync before the PR
  writer, and may add tasks and run rounds
  (`cmd/kobo/run.go:304-336`). `PullRequest.Open` checks for an open
  pull request only after that (`internal/factory/pr.go:72-76`). The
  rounds also sync before each build. `factory.Start` lets a rerun
  start on such a branch (`internal/factory/state.go:184-211`). A
  `kobo run` on a branch whose pull request is open then rebases the
  local branch onto `origin/main` and pushes nothing. The local
  branch no longer matches the pull request's branch. A later
  `kobo push`, a plain push, is refused because it is not a
  fast-forward. Commit `9c85cfa` lists this as "Not done"

### Acceptance criteria

- [x] The sync against a bare `origin`: no move, a clean rebase, a
  dirty worktree, a failed fetch: `TestSyncNoMove`,
  `TestSyncCleanRebase`, `TestSyncDirtyWorktree`, `TestSyncFetchFails`
- [x] A conflict in two commits with the markers committed and the
  resolve task in `tasks.md`, and a delete conflict that aborts:
  `TestSyncMarkedConflict`, `TestSyncBranch`, `TestAddResolveTask`,
  `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: `TestApplyResolveTaskMarkers`
- [x] A round whose diffs and `make ci` base are the synced hash while
  the local `main` is behind: `TestVerifyUsesTheBaseHash`
- [x] The PR step with no move, a move and a failed `make ci`:
  `TestVerifyAndOpenLateRebase`
- [ ] The push with a lease covers a new branch, a rebased branch that
  replaces a pushed one, and a refused lease: FAILED.
  `TestAppPublisherPushLease` (`internal/factory/apppublisher_test.go:91-120`)
  covers the first two cases only. No test pushes with `Lease` and
  gets a refusal or checks the `(stale info)` message. Commit
  `5b22bb3` removed the test that did, and
  `TestAppPublisherPushRefusesRewrite` covers a plain push without
  `Lease`. A grep for `stale info` in the `_test.go` files finds
  nothing in `internal/factory`
- [x] `make ci` passes: `/job/ci.md`. I also ran
  `go test ./internal/factory/... ./cmd/kobo/...`, which passed

## Out of Scope Verified

- Confirmed: the local `main` is not updated. `Sync` fetches into
  `origin/main` and never writes `refs/heads/main`
- Confirmed: no sync runs between tasks. `RoundsSynced` syncs only
  before `build`
- Confirmed: no second sync runs between the PR writer and the push
- Confirmed: kobo rebases and never merges `origin/main`
- Not confirmed: rebasing the branch of an open pull request. See the
  failed item under "Out of Scope" above

## Issues Found

- `cmd/kobo/run.go:304-336`: the sync before the PR writer, and the
  rounds' syncs, rebase the branch of a pull request that is already
  open, before `internal/factory/pr.go:72-76` finds the pull request
- `internal/factory/apppublisher_test.go:91-133`: no test covers a
  push that the lease refuses, or the `(stale info)` error of
  `internal/factory/pr.go:362-365`
- `cmd/kobo/run_test.go:112-160`: the "moved, make ci passes" case
  checks the calls but not that `run.Verified` is the new `HEAD`. Its
  fake sync does not move `HEAD`, so the test cannot tell the old
  `HEAD` from the new one. The code is right
  (`cmd/kobo/run.go:318-320`)

## Beyond the Spec

- Sync stops when an untracked file clashes with a file that
  `origin/main` adds (`internal/factory/sync.go:60-84`): not checked.
  Suggest: add to the spec
- The resolve task and its marker check also treat `||||||| ` lines as
  markers, beyond the `<<<<<<< ` and `>>>>>>> ` of requirement 10
  (`internal/factory/resolve.go:113-123`): not checked. Suggest:
  add to the spec
- The resolve task's Goal, Done when and Verify fields, and the intro
  of its Details (`internal/factory/resolve.go:17-48`): not checked.
  Suggest: accept
- `AppPublisher.Lease`, an option that only `kobo run` sets
  (`internal/factory/pr.go:332-338`): not checked. Suggest: accept
- `Verifier.CI` writes `ci-late-N.log`, and `fixTaskTitled` is shared
  by both fix tasks (`internal/factory/verify.go`): not checked.
  Suggest: accept
- `factory.Rounds` stays as a wrapper around `RoundsSynced`
  (`internal/factory/verify.go:508-513`): not checked. Suggest: accept
- `PullRequest.write`, `Verifier.Verify` and `Verifier.CI` fail with
  "has no base hash" when no base is set: not checked. Suggest: accept
- `SyncBranch` in the factory package (`internal/factory/sync.go:198-214`):
  not checked. Suggest: accept

Result: all 23 requirements pass, and `make ci` and the tests pass.
Two items fail: a rerun rebases the branch of an open pull request,
which is out of scope, and no test covers a refused lease.
