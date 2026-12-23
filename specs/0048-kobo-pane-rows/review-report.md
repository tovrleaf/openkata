# Review

## Findings

### Bug: the left column can end up wider than half the window

- **Where**: `scripts/worktree.sh:220`
- **What**: `resize_cols` checks `a * 2 < a + b` before a step and
  not after it, and each step adds about 5 columns. If the status
  pane has 74 columns and the planner has 80, the check passes and
  the step leaves 79 left and 75 right. The next pass sees 79, which
  is in the 78 to 83 range, and returns 0. The column now takes more
  than half the window, but the comment above the function and the
  header comment say it never does.
- **Fix**: before growing, check that the column stays at or under
  half after one step, for example `(a + 5) * 2 <= a + b`. Otherwise,
  drop the "never over half" claim from both comments.

## Suggestions

- `scripts/worktree.sh:22`: the header comment line is 86 characters
  long. The bash-style rule allows 80.
- `scripts/worktree.sh` `resize_cols`: on a window under about 156
  columns, the column can never reach 78 without passing half. Each
  `open` then prints "could not size the columns", even though
  nothing failed. A quiet return, or a softer message, would avoid
  teaching users to ignore the warning.
- `scripts/worktree.sh` `resize_rows`: the loop allows 80 one-row
  steps. A window over about 140 rows needs more than that, so it
  stops partway and prints a warning. Each step also waits at least
  0.1 s. Taking bigger steps when far from the target would fix
  both.
- `internal/factory/watch.go` `WatchAll`: one item whose `LoadRun`
  fails ends the whole watch, for every item. `Status` notes such an
  error on that item and goes on. The cross-item watch could print
  the error after the branch and skip that item.
- `internal/factory/watch.go` `WatchAll`: a run that starts and ends
  between two polls is never shown. Also, if a run ends and the next
  run starts between two polls, the old follower carries on with no
  "The run ended" line for the first run. Comparing the run's
  `LogOffset`, or the run's start, with the followed one would catch
  both cases. These are unlikely at 500 ms.
- `internal/factory/watch.go` `WatchAll`: `followed` is keyed by
  branch name. Keying by state folder would survive a branch rename
  and match how `Watch` addresses a run.
- `scripts/scripts_test.go:488`: the comment points to
  `specs/0048-kobo-pane-rows/notes/borders.md`. Make sure that file
  ships with the pull request, or describe the border moves in the
  comment.

One small bug in the column sizing. Otherwise the status filter,
`WatchAll` and the resize logic read well, and the tests pass
(`internal/factory`, `cmd/kobo` and `scripts`, with `-race` on the
new watch tests).

## Round 1 follow-up

The bug and the 86-character comment line are fixed in task 5.
`notes/borders.md` ships in the spec folder.

These suggestions are not problems for now:

- The row step size stays as it is. Windows over 140 rows are rare.
- The quiet column warning stays. The message is accurate.
- Runs that start and end between two polls are rare at 500 ms.
- Keying by state folder gives no gain until branches are renamed.
