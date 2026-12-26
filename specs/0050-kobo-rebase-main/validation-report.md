# Validation: kobo run Rebases the Branch onto origin/main

## Requirements Check

### Sync with origin/main

- [x] 1. The sync runs `git fetch origin main` as the user, in the
  worktree, with `GIT_TERMINAL_PROMPT=0`. It adds
  `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` only when neither
  `GIT_SSH_COMMAND` nor `core.sshCommand` is set, then rebases onto
  the fetched `origin/main`: verified by `internal/factory/sync.go:42-52`
  and `:97`
- [x] 2. The run syncs before the build and before each round:
  verified by `RoundsSynced`, which syncs before each build
  (`internal/factory/verify.go:536-540`). It syncs before the PR
  writer in `verifyAndOpen` (`cmd/kobo/run.go:349`). A run that
  resumes verified at HEAD skips the rounds and syncs only before the
  PR writer. Tests: `TestRoundsSyncedOrder`, `TestVerifyAndOpenResumes`
- [x] 3. The base hash is recorded in the run state and used after
  the sync: verified by `Run.Base` (`internal/factory/state.go`),
  `SyncBranch` (`internal/factory/sync.go`), `TestSyncBranch` and
  `TestRunKeepsBase`
- [x] 4. With no move, the sync changes nothing and says
  `origin/main has not moved.`: verified by
  `internal/factory/sync.go:56-59` and `TestSyncNoMove`
- [x] 5. After a rebase it says `Rebased onto origin/main at <hash7>.`
  and gives the count: verified by `internal/factory/sync.go:135` and
  `TestSyncCleanRebase`
- [x] 6. A dirty worktree stops the sync before the rebase, names the
  files and stashes nothing: verified by
  `internal/factory/sync.go:34-40` and `TestSyncDirtyWorktree`
- [x] 7. A failed fetch stops the run with git's stderr and leaves the
  branch as it was: verified by `internal/factory/sync.go:47-49`,
  `Git.RunIn` (`internal/factory/apply.go:32-33`) and
  `TestSyncFetchFails`

### A rebase that conflicts

- [x] 8. The rebase runs with `merge.conflictStyle=diff3`. Files with
  stages 2 and 3 and a `<<<<<<< ` line are committed with their markers
  at each stop, until the rebase ends: verified by
  `internal/factory/sync.go:97-133`, `markedConflict` and
  `TestSyncMarkedConflict`
- [x] 9. The resolve task has the right title, the conflicted files as
  its Boundary, and Details with the `origin/main` commits and their
  diffs since the old base. The Details stop at 6000 characters and
  say that markers can stack: verified by
  `internal/factory/resolve.go:12-77`, `TestAddResolveTask` and
  `TestResolveDetailsCut`
- [x] 10. A try that leaves a `<<<<<<< ` or `>>>>>>> ` line fails with
  feedback, as a failed check does: verified by
  `internal/factory/apply.go:283-287`, `leftMarkers`
  (`internal/factory/resolve.go`) and `TestApplyResolveTaskMarkers`.
  See Issues: the feedback names only the first marker line of each
  file
- [ ] 11. A conflict at the late sync sends the run back for a full
  round "that counts against `verification_rounds`": FAILED: before
  it calls `rounds`, `verifyAndOpen` runs `run.Round--`
  (`cmd/kobo/run.go:373`). The extra round reuses the number of the
  round that passed and adds nothing to the count. If round 1 of 3
  passes and the late sync conflicts, the extra round runs as round 1
  again. Two rounds have run and the count says 1. The loop has no
  limit of its own (`cmd/kobo/run.go:343-386`, and its comment says
  so). A branch whose late sync conflicts each time can therefore run
  more rounds than `verification_rounds` allows. Commit `9148a46`
  made this change on purpose, and it contradicts the requirement
- [x] 12. An unmarked conflict (binary, or a delete) aborts the
  rebase and leaves the branch as it was. The run stops at `failed`,
  names the files and says to rebase by hand: verified by
  `internal/factory/sync.go:105-121` and
  `TestSyncAbortsOnUnmarkedConflict` (delete and binary cases)

### The base of every diff

- [x] 13. The verifier's and reviewer's diffs, the evals' list of
  changed skills and the log all start at `v.Base`
  (`internal/factory/verify.go:56-119`, `:264`). Nothing in `kobo
  run` reads the local `main`: a grep of `cmd/kobo` and
  `internal/factory` finds local `main` reads only in `kobo board`,
  `kobo push` and `kobo new` code. Test: `TestVerifyUsesTheBaseHash`
- [x] 14. `make ci` gets `BASE=<hash>`: verified by
  `internal/factory/verify.go:216` and `TestVerifyUsesTheBaseHash`
- [x] 15. The PR writer's diff and log start at `p.Base`, which is set
  from `run.Base` after the late sync: verified by
  `internal/factory/pr.go:122-125` and `cmd/kobo/run.go` (`pr.Base =
  run.Base`)

### main moved after verification

- [x] 16. With no move, the PR step goes on: verified by
  `cmd/kobo/run.go:353-355` and `TestVerifyAndOpenLateRebase`
  ("not moved")
- [x] 17. After a move, `make ci` runs alone, and a pass records the
  rebased HEAD as verified: verified by `cmd/kobo/run.go:356-363` and
  `TestVerifyAndOpenLateRebase` ("moved, make ci passes")
- [ ] 18. A failed `make ci` adds the fix task titled `Fix what make
  ci found after the rebase onto <hash7>`, then a full round runs
  "which counts against `verification_rounds`. When no round is
  left, the run stops as it does now": FAILED: the title and contents
  are right (`internal/factory/verify.go:443-467`). The `run.Round--`
  at `cmd/kobo/run.go:373` breaks the counting, as in requirement 11.
  It always leaves a round free, so the "no round is left" stop never
  happens on this path
- [x] 19. A run that resumes at stage `verified` also runs the late
  sync: verified by `cmd/kobo/run.go:328-349` and
  `TestVerifyAndOpenResumes`

### The push

- [x] 20. `kobo run` pushes with
  `--force-with-lease=refs/heads/<branch>:<hash of
  refs/remotes/origin/<branch>>`. The hash is empty when that ref is
  missing, and it is never read from `origin`: verified by
  `internal/factory/pr.go:353-359`, `Lease: true` in
  `cmd/kobo/run.go:440`, and `TestAppPublisherPushLease`
- [x] 21. A `(stale info)` refusal stops the run and says the branch
  on origin changed since kobo last saw it. There is no retry:
  verified by `internal/factory/pr.go:360-363` and
  `TestAppPublisherPushLeaseRefused`
- [x] 22. `kobo push` and `kobo number` do not change: `Lease`
  defaults to false, so the push args stay `[branch]`. `push.go` and
  the number code are not in the diff. Test:
  `TestAppPublisherPushRefusesRewrite`

### Docs

- [x] 23. `web/docs/architecture/kobo.md` says where the syncs run,
  what a conflict does, and that the push uses a lease: verified by
  the new "Syncing with main" section. See Issues: the doc says the
  late fix counts against the limit, and the code does not count it

### An open pull request

- [x] 24. Before the first sync, `kobo run` checks for an open pull
  request. If there is one, no sync fetches or rebases, and the run
  says so once: verified by `hasOpenPR` (`cmd/kobo/run.go:155-158`),
  the `sync` closure with `noted`, `keepBase`, `TestHasOpenPR` and
  `TestKeepBase`

### Acceptance criteria

- [x] Sync against a bare origin: no move, a clean rebase, a dirty
  worktree and a failed fetch: `internal/factory/sync_test.go`
- [x] A conflict in two commits ends with the markers committed, the
  resolve task holds the files and commits, and a delete conflict
  aborts: `TestSyncMarkedConflict`, `TestSyncBranch`,
  `TestAddResolveTask` and `TestSyncAbortsOnUnmarkedConflict`
- [x] The resolve task's check: `TestApplyResolveTaskMarkers`
- [x] A round's diffs and `make ci` base are the synced hash while the
  local `main` is behind: `TestVerifyUsesTheBaseHash`
- [x] The PR step: no move, a move with `make ci` alone, and a failed
  `make ci`: `TestVerifyAndOpenLateRebase`
- [x] The push with a lease: no branch on origin, a rebased branch,
  and a refused lease: `TestAppPublisherPushLease` and
  `TestAppPublisherPushLeaseRefused`
- [x] A run with an open pull request does not sync and leaves the
  branch as it was: `TestHasOpenPR` and `TestKeepBase`. See Issues
- [x] `make ci` passes: `/job/ci.md`

## Out of Scope Verified

- Confirmed: the local `main` of the main checkout is not updated. No
  `update-ref`, `pull` or `branch -f main` was added
- Confirmed: the branch of an open pull request is not rebased. The
  `sync` closure returns `keepBase`, which runs no fetch and no rebase
- Confirmed: there is no sync during the build, between tasks. Syncs
  run only in `RoundsSynced` before `build`, and in the late loop
- Confirmed: there is no second sync after the last one and before the
  push. `BeforePush` only commits `usage.json`
- Confirmed: `origin/main` is never merged into the branch. Only
  `git rebase` is used

## Issues Found

- The late re-entry runs `run.Round--` (`cmd/kobo/run.go:373`), so
  the extra round does not count, and the loop at
  `cmd/kobo/run.go:343-386` has no bound. A re-entry round also
  reuses an earlier round's number, so it overwrites that round's
  `ci-round-N.log` and reports. This is the cause of the failures of
  requirements 11 and 18
- `web/docs/architecture/kobo.md` says the fix after a late rebase
  "counts against the limit in `verification_rounds`", and the code
  does not count it
- `web/docs/architecture/kobo.md`: the lease paragraph and the
  open-pull-request paragraph have no blank line between them, so
  they render as one paragraph ("kobo does not retry it. When the
  branch has an open pull request…")
- `leftMarkers` (`internal/factory/resolve.go`) reports only the first
  marker line of each file. Requirement 10 asks for feedback that
  names "the lines". Commit `9148a46` lists "the resolve marker
  feedback" as not done
- The open-pull-request test covers `hasOpenPR` and `keepBase`
  separately. No test drives the `sync` closure in `build`
  (`cmd/kobo/run.go:219-229`), the part that skips every sync
- `Sync` treats only tracked changes as "changes that are not
  committed" (`git diff --name-only HEAD`, `internal/factory/sync.go:34`).
  It refuses an untracked file only when `origin/main` adds a file
  at the same path. Requirement 6 does not say whether untracked
  files count

## Beyond the Spec

- `Sync` refuses untracked files that `origin/main` adds
  (`internal/factory/sync.go:60-84`): not checked. Suggest: add to the
  spec, or accept
- `keepBase` takes the base from `git merge-base HEAD origin/main`
  when the branch has an open pull request (`cmd/kobo/run.go:279-288`):
  not checked. Suggest: add to the spec, since requirement 24 does not
  say what the base is then
- The late `make ci` writes `ci-late-N.log`
  (`internal/factory/verify.go:196`): not checked. Suggest: accept
- `Verifier.CI` is exported, and `Rounds` is now a wrapper around
  `RoundsSynced`: not checked. Suggest: accept
- The resolve check also rejects `||||||| ` lines, and the task text
  names `|||||||` and `=======`: not checked. Suggest: add to the spec
- `TestAppPublisherPushRefusesRewrite` tests that a plain push refuses
  a rewritten branch: not checked. Suggest: accept
- The run's error when the push lease is refused says "fetch it and
  run again": not checked. Suggest: accept
- Spec folder files: `brief.md`, `notes/*.md`, `review-report.md`,
  `validation-report.md`, `usage.json`, and changes to `spec.md` in
  the approval commits: not checked. Suggest: accept

Result: 30 of 32 checks pass. Requirements 11 and 18 fail.
The late re-entry round does not count against
`verification_rounds`, because of `run.Round--` at
`cmd/kobo/run.go:373`.
