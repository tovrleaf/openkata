# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user in the
  worktree, with `GIT_TERMINAL_PROMPT=0`. It adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set. Then it rebases onto
  `origin/main`: verified by `internal/factory/sync.go:41-53,72` and
  `TestSyncCleanRebase`
- [x] 2. A sync runs before each build, and so before each round, in
  `RoundsSynced` (`internal/factory/verify.go:536-540`). It also runs
  before the PR writer, in the loop in `verifyAndOpen`
  (`cmd/kobo/run.go:318-353`). A run verified at `HEAD` skips the
  rounds, so it syncs only before the PR writer: verified by reading
  `cmd/kobo/run.go:300-353` and `TestVerifyAndOpenLateRebase`
- [x] 3. The sync saves `res.Base` to `run.Base`, the new `base` field
  of the run state, and to `verifier.Base`. `pr.Base` takes
  `run.Base`: verified by `cmd/kobo/run.go:217-228,247`,
  `internal/factory/state.go:39` and `TestRunKeepsBase`
- [x] 4. When `origin/main` is an ancestor of `HEAD`, nothing changes
  and kobo prints `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-59` and `TestSyncNoMove`
- [ ] 5. The rebase message: FAILED. The spec asks for
  `Rebased onto origin/main at <hash7>.` and the number of commits
  moved. `internal/factory/sync.go:108` prints
  `Rebased onto origin/main at <hash7>: moved N commits.`, so the
  sentence the spec quotes never appears. `TestSyncCleanRebase` checks
  only the prefix without the period
- [x] 6. A worktree with uncommitted changes stops the run before the
  fetch and the rebase. The message names the files and nothing is
  stashed: verified by `internal/factory/sync.go:34-39` and
  `TestSyncDirtyWorktree`. Untracked files are not counted. See
  Issues Found
- [x] 7. A failed fetch returns git's error, with stderr, before any
  rebase: verified by `internal/factory/sync.go:47-49`,
  `internal/factory/apply.go:33` and `TestSyncFetchFails`, which
  checks that `HEAD` did not move

### A rebase that conflicts

- [x] 8. The rebase runs with `-c merge.conflictStyle=diff3`. A file
  counts as marked only when it has stages 2 and 3 and a line that
  starts with `<<<<<<< `. When every unmerged file is marked, kobo runs
  `git add` and `rebase --continue`, at each stop: verified by
  `internal/factory/sync.go:72-105,119-147` and
  `TestSyncMarkedConflict`, where two branch commits conflict
- [x] 9. The resolve task has the title
  `Resolve the conflicts of the rebase onto <hash7>`. Its Boundary is
  the conflicted files. Its Details list each file with
  `git log -p OldBase..Base -- <file>`, are cut to 6000 characters,
  and say that markers can stack. kobo commits it to `tasks.md`:
  verified by `internal/factory/resolve.go`, `TestAddResolveTask` and
  `TestResolveDetailsCut`
- [x] 10. The Applier fails a try of a resolve task while a Boundary
  file has a line that starts with `<<<<<<< ` or `>>>>>>> `. The
  feedback names `file:line`: verified by
  `internal/factory/apply.go:283-287`,
  `internal/factory/resolve.go:116-136` and
  `TestApplyResolveTaskMarkers`
- [x] 11. A conflict during a sync in the rounds adds the resolve
  task before `build`, which then builds it. A conflict at the late
  sync clears `Verified` and runs `rounds`, so that round counts
  (`RoundsSynced` resets `Round` only when `Verified` is set):
  verified by `cmd/kobo/run.go:221-226,339-341` and the "conflict"
  case of `TestVerifyAndOpenLateRebase`
- [x] 12. An unmerged file that is not marked, such as a delete or a
  binary conflict, makes kobo run `git rebase --abort`. The error names
  the files and says to rebase by hand and run `kobo run` again.
  `failRun` sets stage `failed`: verified by
  `internal/factory/sync.go:89-97`, `cmd/kobo/run.go:500-502` and
  `TestSyncAbortsOnUnmarkedConflict` (delete and binary)

### The base of every diff

- [x] 13. `Verifier.Verify` takes its base from `v.Base` and errors
  when it is empty. The verifier's and reviewer's diffs, the evals and
  the log all use that base. No code that `kobo run` calls uses
  `merge-base main` now: verified by `internal/factory/verify.go:56-59`,
  a grep of `internal/factory` and `cmd/kobo`, and
  `TestVerifyUsesTheBaseHash` with the local `main` behind
- [x] 14. `make ci` runs as `make ci BASE=<hash>` in the VM: verified
  by `internal/factory/verify.go:216` and `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer takes its base from `p.Base`, set from
  `run.Base` after the late sync: verified by
  `internal/factory/pr.go:122-125` and `cmd/kobo/run.go:247`

### main moved after verification

- [x] 16. When the late sync changes nothing, the loop ends and the PR
  step goes on: verified by `cmd/kobo/run.go:323-325` and the "not
  moved" case
- [x] 17. A clean rebase runs `verifier.CI` alone, without the
  verifier or reviewer. A pass records the new `HEAD` as verified:
  verified by `cmd/kobo/run.go:326-333` and the "moved, make ci
  passes" case
- [x] 18. A failed `make ci` commits a fix task titled
  `Fix what make ci found after the rebase onto <hash7>`, with the
  failed checks, then runs counted rounds. When no round is left,
  `RoundsSynced` stops the run as before: verified by
  `internal/factory/verify.go:441-467`, `cmd/kobo/run.go:335-341` and
  the "make ci fails" case
- [x] 19. A run that resumes at `verified` goes through the same late
  sync loop: verified by `cmd/kobo/run.go:300-318`

### The push

- [x] 20. `AppPublisher.Push` reads the branch's hash on `origin` with
  `git ls-remote` just before the push. It pushes with
  `--force-with-lease=refs/heads/<branch>:<hash>`, which has an empty
  hash when the branch is not there: verified by
  `internal/factory/pr.go:349-358` and `TestAppPublisherPushLease`
- [x] 21. A push refused with `(stale info)` returns an error saying
  the branch on `origin` changed since kobo fetched it, without a
  retry: verified by `internal/factory/pr.go:359-361` and
  `TestAppPublisherPushLease`
- [ ] 22. `kobo push` and `kobo number` do not change: FAILED.
  `kobo push` calls `factory.AppPublisher.Push`
  (`cmd/kobo/push.go:95-96`), which now pushes with
  `--force-with-lease` (`internal/factory/pr.go:357-358`). A plain
  push refuses a branch that is not a fast-forward. `kobo push` now
  overwrites the branch on `origin` whenever its hash still matches
  `ls-remote`, so it can force push a rewritten branch. AGENTS.md
  says `/finish` pushes with `kobo push` and "never force pushes".
  `kobo number` is unchanged (`cmd/kobo/number.go:49` calls
  `app.Push` directly)

### Docs

- [x] 23. `web/docs/architecture/kobo.md` has a "Syncing with main"
  section. It covers the three sync points, conflicts with and without
  markers, `make ci` after a late rebase and the push with a lease:
  verified by reading the section

### Acceptance criteria

- [x] Sync against a bare `origin`, with no move, a clean rebase, a
  dirty worktree and a failed fetch: `TestSyncNoMove`,
  `TestSyncCleanRebase`, `TestSyncDirtyWorktree` and
  `TestSyncFetchFails`
- [x] A conflict in two commits ends with the markers committed, and
  `tasks.md` gets the resolve task. A delete conflict aborts:
  `TestSyncMarkedConflict`, `TestAddResolveTask` and
  `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: `TestApplyResolveTaskMarkers`
- [x] A round whose diffs and `make ci` base are the synced hash,
  with the local `main` behind: `TestVerifyUsesTheBaseHash`. It
  drives `Verify` with a set base, not a full round with `Sync`
- [x] The PR step with no move, a move and a failed `make ci`:
  `TestVerifyAndOpenLateRebase` in `cmd/kobo`
- [x] The push with a lease, for a new branch, a rebased branch and a
  refused lease: `TestAppPublisherPushLease`
- [x] `make ci` passes: `/job/ci.md`. I also ran
  `go test ./internal/factory/... ./cmd/kobo/...` and it passed

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated.
  `Sync` fetches into `origin/main` and never writes `refs/heads/main`
- Confirmed: no sync runs between tasks during the build. `RoundsSynced`
  syncs only before `build`
- Confirmed: no sync runs between the PR writer and the push
- Confirmed: kobo rebases and never merges `origin/main`
- Not confirmed: rebasing the branch of a pull request that is already
  open. `build` in `cmd/kobo/run.go` does not check for an open pull
  request before the late sync. A rerun of `kobo run` after the PR
  opened has `Verified == HEAD`. It reaches the late sync
  (`cmd/kobo/run.go:318`), which rebases the local branch and can add
  a resolve or fix task and run rounds. Only then does
  `PullRequest.Open` find the open PR and push nothing
  (`internal/factory/pr.go:72-76`). The push is skipped, but the
  branch is rebased

## Issues Found

- `cmd/kobo/push.go:95-96`: `kobo push` now pushes with a lease, a
  form of force push. See requirement 22
- `internal/factory/sync.go:108`: the rebase message does not match the
  spec's text. See requirement 5
- `cmd/kobo/run.go:318-353`: the late sync also runs when the branch
  already has an open pull request, which rebases it locally. See Out
  of Scope Verified
- `internal/factory/sync.go:34`: `git diff --name-only HEAD` ignores
  untracked files. An untracked file that an incoming commit adds makes
  the rebase fail with no unmerged files. kobo then aborts with the
  general "rebase failed" error, not the requirement 6 message that
  names the files
- `internal/factory/sync.go:81` and `internal/factory/sync.go:99`:
  unmerged paths are split with `strings.Fields`, so a path that has a
  space breaks the marker check and `git add`
- `web/docs/architecture/kobo.md:112`: "the limit of 3" fixes in the
  docs a value that `verification_rounds` in `openkata.yaml` sets
- `cmd/kobo/run.go:228-229`: the late `make ci` runs as
  `verifier.CI(ctx, run.Round)`, so it writes over `ci-round-N.log` of
  the round that passed

## Beyond the Spec

- `factory.Rounds` is kept as a wrapper around the new `RoundsSynced`
  (`internal/factory/verify.go:511-514`): not checked. Suggest: accept
- `Verifier.CI`, an exported method that runs `make ci` alone, and
  `fixTaskTitled`, split out of `fixTask`
  (`internal/factory/verify.go`): not checked. Suggest: accept
- `PullRequest.write` and `Verifier.Verify` now fail with "has no base
  hash" when no base is set (`internal/factory/pr.go:123-125`,
  `internal/factory/verify.go:57-59`): not checked. Suggest: accept
- The resolve task's Goal, Done when and Verify fields, and the
  commit messages of the tasks.md commits
  (`internal/factory/resolve.go:35-44,93-94`): not checked. Suggest:
  accept

Result: 21 of 23 requirements pass. Failed: 22 (`kobo push` now pushes with a lease) and 5 (wrong rebase message text).
One out-of-scope item was partly built: a rerun rebases the branch of an open PR locally. Tests and `make ci` pass.
