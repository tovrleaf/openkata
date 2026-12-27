# Review

## Findings

None.

## Suggestions

- `internal/factory/resolve.go`: `resolveDetails` puts raw
  `git log -p` output inside a ```` ```diff ```` fence in `tasks.md`.
  When a conflicted file is Markdown, its context lines can hold a
  ```` ``` ```` line. In `tasks.md` that line starts with spaces, which
  both `clear-writing` (`FENCE = ^\s*` followed by backticks) and
  Markdown renderers read as the end of the fence. The rest of the diff
  then reads as prose. I could not make `check.py` flag a sample, since
  the fences tend to pair up again. A longer fence (four backticks, or
  one longer than any run of backticks in the text) would rule this out.
- `internal/factory/sync.go`: when the rebase conflicts in a file under
  the spec folder, the resolve task's Boundary names that file. The
  Applier refuses any change to the spec folder, so the task can never
  commit. If `tasks.md` itself conflicts, `AddResolveTask` fails to
  parse it, and the branch is left rebased with markers committed. This
  is unlikely, since `main` rarely touches a work item's spec folder.
  Still, `Sync` could stop with a clear "rebase by hand" error when a
  conflict falls in the spec folder.
- `cmd/kobo/run.go`: `keepBase` reads `origin/main` without a fetch. In
  a checkout that has never fetched `main`, the run stops with git's
  raw `merge-base` error. A message that says to fetch `origin main`
  would help.
- `cmd/kobo/run.go`: after a late conflict with no round left, the run
  stops with the conflict markers and the resolve task committed on the
  branch. The error message covers this, but the "Syncing with main"
  section of `web/docs/architecture/kobo.md` does not say the branch is
  left in that state until the next run.
- `cmd/kobo/run_test.go`: `TestVerifyAndOpenLateRebase` picks out its
  special case by comparing `tt.name`. A field on the table (for
  example `moveHead bool`) would make the cases easier to read. The
  "make ci fails" case also does not check that `fix` gets `res.Base`,
  or that `run.Late` is set.
- `internal/factory/verify.go`: `Rounds` is now used only by tests.
  The tests could call `RoundsSynced` with a nil sync, and the wrapper
  could go.
- `.agents/skills/kobo-verify/SKILL.md:24`: still describes
  `/job/ci.md` as the summary of `make ci BASE=main`. The summary now
  says `BASE=<hash>`.
- `AGENTS.md`, "The factory": still describes the run as build, then
  `make ci`, verifier, reviewer and pull request, with no rebase onto
  `origin/main`. One sentence that points to the new section in
  `kobo.md` would keep the two in step.

The branch adds the rebase onto `origin/main`, resolve tasks and
lease pushes, with tests that pass. Nothing blocks the pull request.
