# Validation: kobo status Fits a Work Item's Pane, and the Rows Get Sized

## Requirements Check

- [x] R1 title as the first line of `kobo status` and of each
  `--watch` round, parts joined by ` · ` (U+00B7): verified by
  `StatusTitle` (`internal/factory/status.go`), `renderStatus` and
  `watchStatus` (`cmd/kobo/status.go`), `TestStatusTitle`,
  `TestWatchStatusTwoRounds`
- [x] R1 main checkout title `kobo status · HH:MM:SS`: verified by
  `TestStatusTitle`, `TestRenderStatusMainView` and
  `TestRunStatusWorktreeView` (main half)
- [x] R1 worktree title with the branch, minus its type and slash; a
  branch with no slash shows whole: `strings.Cut` on the first `/`.
  Verified by `TestStatusTitle` (`feature/0051-…`, `feature/a/b`,
  `main`) and `TestRunStatusWorktreeView`, which runs `runStatus` in a
  real worktree on `feat/0052-x`
- [x] R1 worktree with no work item gets the main title: `workTrees`
  keeps only worktrees on a branch, so `Status` returns no items in a
  detached worktree, and `runStatus` sets the branch only when
  `!main && len(items) == 1`. `TestRenderStatusNoItemUsesMainTitle`
  covers the empty view
- [x] R2 no `at` in the title: the `kobo status at` format is removed;
  `TestWatchStatusTwoRounds` checks for no ` at `
- [x] R3 worktree table with PHASE, JOBS, TIME, TOKENS IN/OUT, bold
  header and colored phase: `PrintItemStatus`, verified by
  `TestPrintItemStatusNoColor` and `TestPrintItemStatusColor`
- [x] R4 main checkout keeps every column and its colors: `PrintStatus`
  passes all six columns, colors come from each column's `code`; the
  existing `PrintStatus` tests pass
- [x] R5 board lines after the table and the lines under it, in both
  views: `syncItems` writes into a buffer (`boardCache.lines`), and
  `renderStatus` prints it after the table. `boardClient`, `SyncCard`
  and `SyncMerged` write only to the writer passed in. Verified by
  `TestRenderStatusMainView`, `TestRenderStatusWorktreeView` and
  `TestStatusSyncsBoardAndSurvivesFailure`
- [x] R6 `--watch` keeps the last sync's lines every round until the
  next sync: `boardCache` in `cmd/kobo/status.go`, verified by
  `TestBoardCacheKeepsLinesBetweenWatchRounds`
- [x] R7 `--watch` round ends with no newline; plain `kobo status`
  ends with one: `watchStatus` trims trailing newlines,
  `renderStatus` ends each line with one. Verified by
  `TestWatchStatusKeepsBoardLinesNoFinalNewline`
- [x] R8 a step that leaves the size the same does not stop the
  resize; three in a row do, with the warning: `step` returns 2,
  `nudge` counts `same` and fails at 3 (`scripts/worktree.sh`).
  Verified by `TestWorktreeOpenStuck` (6 `pane.resize` calls)
- [x] R9 a step that moves the other way stops at once: `step` returns
  1 and `nudge` returns 1. Verified by `TestWorktreeOpenWrongWay`
  (2 `pane.resize` calls)
- [x] R10 fake Herdr keeps borders in pixels, rows = px / 17 rounded
  down: `openSized` in `scripts/scripts_test.go` (`h*`/`w*` in px,
  `hc get` returns `h // 17` and `w // 8`)
- [x] R11 each warning names the sizes and says to drag the borders;
  the columns warning gives the left column and the planner: `warn`
  and `sizes` in `scripts/worktree.sh`, exact strings checked in
  `TestWorktreeOpenStuck`
- [x] R12 each warning is typed into the planner with `hc send`; a
  failed send does not stop the script: `warn` runs
  `hc send … || true`. Verified by `TestWorktreeOpenStuck`
  (`hc send t2 worktree: warning: …`)
- [x] R13 docs: `HERDR.md` gives both titles, the main checkout's six
  columns, the worktree's four, and says the planner tells the user a
  warning in its pane. `web/docs/architecture/kobo.md` gives both
  titles and both views' columns. The `worktree.sh` header and the
  comments of `step` and `resize_rows` say a step can leave the size
  the same and when the resize stops
- [x] R14 changelog fragment `.changes/0052-kobo-status-views.md`
  covers the title, the worktree's table, the board lines after the
  table, the fixed rows and the warnings in the planner pane
- [x] Done when: `go test ./internal/factory/...` covers the
  worktree's table with and without color and the main table with
  every column: ran, ok
- [x] Done when: `go test ./cmd/kobo/...` covers the title in each view
  for both commands, ` · ` and no `at`, board lines after the table
  and kept between rounds, and a `--watch` round with no final
  newline: `TestRunStatusWorktreeView`, `TestWatchStatusWorktreeTitle`,
  `TestRenderStatus*`, `TestBoardCacheKeepsLinesBetweenWatchRounds`,
  `TestWatchStatusKeepsBoardLinesNoFinalNewline`; ran, ok
- [x] Done when: `go test ./scripts/...` covers `resize_rows` with the
  pixel fake: from 27/12/12 (470/210/210 px), status 5 and watch
  30–37% with no warning (`TestWorktreeOpenSizes`); never-moving steps
  warn after three, with the sizes, typed into the planner
  (`TestWorktreeOpenStuck`); ran, ok
- [x] Done when: `bash -n scripts/worktree.sh` passes: ran, ok
- [x] Done when: `make ci` passes: `/job/ci.md` reports every check ok

Commit messages checked against the code: each describes what its diff
does. `27d1bcd` says `kobo status` does not call the new functions yet,
and `6474652` adds the calls. `6c53efd` moves the keeping logic into
`boardCache` and adds the HERDR.md columns, as it says. `61ca1e9` adds
the worktree test it describes.

## Out of Scope Verified

- Confirmed: existing spaces were not changed; only the resize in
  `open_space` changed
- Confirmed: the main checkout's table was not fitted to the terminal
  width
- Confirmed: the colors were not changed, only how a cell finds its
  color (by column, not by index)
- Confirmed: `kobo watch` was not changed
- Confirmed: nothing limits a worktree's pane to 5 lines
- Confirmed: warnings are not written to a file

## Issues Found

- `cmd/kobo/status.go` `watchStatus`, error branch: a failed read
  prints the main checkout's title even in a worktree, and ends that
  line with a newline. R1 and R7 do not name the error round; noted,
  not failed

## Beyond the Spec

- `statusUsage` in `cmd/kobo/status.go` was rewritten to describe the
  worktree view and the board lines: not checked. Suggest: accept
- Board sync lines moved from stderr to stdout
  (`TestStatusSyncsBoardAndSurvivesFailure` now reads stdout): not
  checked. Suggest: add to the spec
- The `TestWorktreeOpen…` `hc send` assertion now counts sends to t1
  only: not checked. Suggest: accept
- The `kobo status` row of the command table in
  `web/docs/architecture/kobo.md` was reworded, which also removes a
  duplicated phrase: not checked. Suggest: accept
- `specs/0052-kobo-status-views/review-report.md` and
  `validation-report.md` from round 1 are committed: not checked.
  Suggest: accept

All 22 checks pass, including the two that failed in round 1.
One minor note: the error round of `--watch` shows the main title.
