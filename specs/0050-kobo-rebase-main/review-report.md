# Review

## Findings

### Bug: an open pull request leaves the run at stage building

- **Where**: `cmd/kobo/run.go:155`
- **What**: `factory.Start` has already saved the run as
  `StageBuilding` with this process's PID. When `checkNoOpenPR` finds
  an open pull request, or `gh pr list` fails, `build` returns the
  error without calling `fail`. Every other error after `Start` calls
  `fail`. So `run.json` keeps `stage: building`, has no `Stopped`
  reason and points to a dead process. Then `kobo status`, the board
  and the planner notice all report a run that is still building,
  and give no reason it stopped.
- **Fix**: Return `fail(err)` from that check, as the steps around it
  do.

### Bug: a late rebase after the last allowed round says verification failed

- **Where**: `cmd/kobo/run.go:351` (with
  `internal/factory/verify.go:521`)
- **What**: Take `verification_rounds: 3`, and a run that passes in
  round 3. Before the PR writer, `origin/main` moves and the rebase
  conflicts, or the late `make ci` fails. `verifyAndOpen` clears
  `run.Verified` and calls `rounds`. `RoundsSynced` keeps
  `run.Round == 3`, so its first check returns "verification failed 3
  rounds, the most openkata.yaml allows" before it builds the resolve
  task or the fix task. No round failed: the run stops with a false
  reason, and the task that was just committed never runs. The same
  happens whenever the passing round was the last one allowed.
- **Fix**: Give the late re-entry at least one round, for example by
  allowing `run.Round + 1` for it. Or report this case with its own
  message, which says that `main` moved after the last allowed round
  and suggests `--verification-rounds`.

### Missing docs: the force-with-lease doc describes a hash kobo does not ask for

- **Where**: `web/docs/architecture/kobo.md:115`
- **What**: The doc says the lease is "the hash of the branch on
  `origin`, which it asks for just before the push". The code in
  `internal/factory/pr.go:357` asks origin for nothing. It reads the
  local ref `refs/remotes/origin/<branch>`, which is what kobo last
  fetched, and leaves the lease empty when that ref is missing. A
  reader who trusts the doc expects every push to succeed when no one
  pushed in the last second. In fact the push is refused whenever the
  local tracking ref is stale or missing and the branch exists on
  origin. The code comment on `Push` gets this right.
- **Fix**: Say that the lease is the hash kobo last fetched of the
  branch, and that a missing ref means the branch must not exist on
  origin.

## Suggestions

- `internal/factory/state.go`: `Start` copies `Round` and `Verified`
  from the old run but not `Base`, so the saved `base` is dropped on
  every resume. Nothing reads it before a sync sets it again, so it is
  only a record. Copy it in `Start`, or drop the field.
- `cmd/kobo/run_test.go`: `TestVerifyAndOpenLateRebase` picks its
  special setup by comparing `tt.name` to a string. A field on the
  test case, such as `newHead bool`, would keep a rename from quietly
  skipping the check.
- `internal/factory/resolve.go`: `leftMarkers` rejects any line in
  the Boundary files that starts with `<<<<<<< `. A file that quotes
  conflict markers on purpose, such as a doc about git, can then never
  pass a resolve task. That is rare, but the feedback could say so.
- `cmd/kobo/run.go`: the late-rebase loop in `verifyAndOpen` has no
  limit of its own. If `main` keeps moving, it stops only through the
  round limit. A comment saying so would help the next reader.

Three findings: a run left at stage building, a false "verification
failed" after a late rebase, and a doc that misstates the push lease.
