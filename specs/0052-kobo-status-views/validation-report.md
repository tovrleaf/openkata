# Validation: kobo status Fits a Work Item's Pane, and the Rows Get Sized

## Requirements Check

- [x] R1 title as the first line of `kobo status` and of each `--watch`
  round, parts joined by ` · ` (U+00B7): verified by `StatusTitle` in
  `internal/factory/status.go:279`, `renderStatus` in
  `cmd/kobo/status.go`, `watchStatus` and `TestStatusTitle`
- [x] R1 main checkout title `kobo status · HH:MM:SS`: verified by
  `TestStatusTitle` and `TestRenderStatusMainView`
- [x] R1 worktree title with the branch, minus its type and slash; a
  branch with no slash shows whole: verified by `StatusTitle`
  (`strings.Cut` on the first `/`) and `TestStatusTitle` cases
  `feature/0051-…`, `feature/a/b` and `main`
- [x] R1 worktree with no work item gets the main title: `workTrees`
  skips worktrees with no branch, so `Status` returns no items, and
  `runStatus` sets a branch only when `!main && len(items) == 1`.
  `TestRenderStatusNoItemUsesMainTitle` covers the empty view
- [x] R2 no `at` in the title: verified by `TestWatchStatusTwoRounds`
  and the removed `kobo status at` format string
- [x] R3 worktree table with PHASE, JOBS, TIME, TOKENS IN/OUT; bold
  header and colored phase: verified by `PrintItemStatus`,
  `TestPrintItemStatusNoColor` and `TestPrintItemStatusColor`
- [x] R4 main checkout keeps every column and its colors: `PrintStatus`
  passes all six columns; colors now come from `column.code`, and the
  existing `PrintStatus` tests still pass (`go test
  ./internal/factory/...` ok)
- [x] R5 board lines after the table and the lines under it, in both
  views: `syncItems` writes into a buffer, and `renderStatus` prints it
  after `PrintStatus`/`PrintItemStatus`. Verified by
  `TestRenderStatusMainView`, `TestRenderStatusWorktreeView` and the
  changed `TestStatusSyncsBoardAndSurvivesFailure`
- [x] R6 `--watch` keeps the last sync's lines every round until the
  next sync: `boardLines` lives in the `read` closure of `runStatus`
  and is replaced only when a sync runs (`cmd/kobo/status.go`)
- [x] R7 `--watch` round ends with no newline; plain `kobo status` ends
  with one: `watchStatus` trims trailing newlines; `renderStatus` ends
  each line with one. Verified by
  `TestWatchStatusKeepsBoardLinesNoFinalNewline`
- [x] R8 a step that leaves the size the same does not stop the resize;
  three in a row do, with the warning: `step` returns 2 and `nudge`
  counts `same` (`scripts/worktree.sh:191-228`). Verified by
  `TestWorktreeOpenStuck` (6 `pane.resize` calls: 3 for the columns,
  3 for the rows)
- [x] R9 a step that moves the other way stops at once: `step` returns
  1, `nudge` returns 1. Verified by `TestWorktreeOpenWrongWay`
  (2 `pane.resize` calls)
- [x] R10 fake Herdr keeps borders in pixels, rows = px / 17 rounded
  down: verified in `openSized` (`h1`, `h3`, `h4` in px, `hc get`
  returns `h // 17`) in `scripts/scripts_test.go`
- [x] R11 each warning names the sizes and says to drag the borders;
  the columns warning gives the left column and the planner: verified
  by `warn`/`sizes` in `scripts/worktree.sh` and the exact strings in
  `TestWorktreeOpenStuck`
- [x] R12 each warning is typed into the planner with `hc send`, and a
  failed send does not stop the script: `warn` runs `hc send … || true`.
  Verified by `TestWorktreeOpenStuck` (`hc send t2 worktree: warning:`)
- [ ] R13 docs: FAILED: `HERDR.md` does not give the columns of the
  main checkout's view. `HERDR.md:67-71` gives both titles but only the
  worktree's columns; the requirement asks for the title and the
  columns of each view. The Kōbō page (`web/docs/architecture/kobo.md`)
  gives both, and the `worktree.sh` comments and the HERDR.md planner
  instruction are present
- [x] R14 changelog fragment `.changes/0052-kobo-status-views.md`
  covers the title, the worktree's table, the board lines after the
  table, the fixed rows and the warnings in the planner pane
- [x] Done when: `go test ./internal/factory/...` covers the worktree's
  table with and without color, and the main table with every column:
  `TestPrintItemStatusNoColor`, `TestPrintItemStatusColor`,
  `TestRenderStatusMainView` and the existing `PrintStatus` tests; ran ok
- [ ] Done when: `go test ./cmd/kobo/...` covers the title in each
  view for both commands, board lines kept from one round to the next:
  FAILED: no test checks that board lines are kept between rounds.
  `TestWatchStatusKeepsBoardLinesNoFinalNewline`
  (`cmd/kobo/status_test.go:126`) has a fake `read` that returns the
  board lines every round, so it skips the keeping logic in the `read`
  closure of `runStatus`. No test of `watchStatus` uses a worktree
  view, so the `--watch` title in a worktree is not covered either.
  The no-`at` check, board-after-table and no-final-newline cases are
  covered
- [x] Done when: `go test ./scripts/...` covers `resize_rows` with the
  pixel fake: from 27/12/12, status 5 and watch 30–37% with no warning
  (`TestWorktreeOpenSizes`); never-moving steps warn after three, with
  the sizes, typed into the planner (`TestWorktreeOpenStuck`); ran ok
- [x] Done when: `bash -n scripts/worktree.sh` passes: ran, ok
- [x] Done when: `make ci` passes: `/job/ci.md` reports every check ok

Commit messages checked against the code: the four build commits
describe what the diff does. `27d1bcd` says `kobo status` does not call
the new functions yet, and `6474652` adds those calls.

## Out of Scope Verified

- Confirmed: existing spaces were not changed. Only the resize in
  `open_space` changed
- Confirmed: the main checkout's table was not fitted to the terminal
  width
- Confirmed: the color scheme was not changed. Only how cells pick it
  (by column, not by index)
- Confirmed: `kobo watch` was not changed
- Confirmed: nothing limits a worktree's pane to 5 lines
- Confirmed: warnings are not written to a file

## Issues Found

- `HERDR.md:67-71`: main checkout columns missing (R13, above)
- `cmd/kobo/status_test.go`: board-line keeping and the worktree
  `--watch` title are not tested (acceptance criterion, above)
- `cmd/kobo/status.go` `watchStatus`, error branch: a failed read
  prints the main checkout's title even in a worktree, and ends the
  stdout line with a newline. The error goes to stderr with its own
  newline. R1 and R7 do not name the error round; noted, not failed

## Beyond the Spec

- `statusUsage` in `cmd/kobo/status.go` was rewritten to describe the
  worktree view and the board lines: not checked. Suggest: accept
- `TestStatusSyncsBoardAndSurvivesFailure` in
  `cmd/kobo/board_client_test.go` now reads the board warning from
  stdout, not stderr, so board lines moved from stderr to stdout: not
  checked. Suggest: add to the spec
- `TestWorktreeOpen…` hc send assertion changed to count sends to t1
  only: not checked. Suggest: accept
- The `kobo status` row of the command table in
  `web/docs/architecture/kobo.md` was reworded, which also removes a
  duplicated phrase: not checked. Suggest: accept

20 of 22 checks pass. Two fail: HERDR.md omits the main view's columns
(R13), and the cmd/kobo tests do not cover board lines kept across rounds.
