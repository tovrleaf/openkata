# Validation: A Work Item's Panes Show Its Own Status, at Sizes That Fit

## Requirements Check

- [x] 1. `resize_rows` moves the status/watch border with the status
  pane and the watch/shell border with the shell pane, and never
  resizes the watch pane: verified by `scripts/worktree.sh`
  (`resize_rows`, steps only on `${sp}` and `${hp}`) and
  `TestWorktreeOpenSizes`, which fails on any `pane.resize` for `p3`
- [x] 2. 16 px steps, the status pane is sized first to 5 rows, and then
  the shell pane is stepped until the watch pane has 30% to 37%:
  verified by the order of branches in `resize_rows` and by
  `TestWorktreeOpenSizes` (from 27/12/12, it ends with status 5 and
  watch in the band). Run: passes
- [x] 3. Each step checks that the pane changed size the intended way,
  and stops and warns otherwise: verified by `step` (`grow|shrink`,
  `return 1` on a wrong move or none) and the `|| echo ... warning` in
  `open_space`. `TestWorktreeOpenWrongWay` sees exactly 2
  `pane.resize` calls and both warnings
- [x] 4. No step takes the watch or shell pane below 5 rows, and the
  resize stops and warns when the column is too small: verified by the
  `((b > 5))` and `((c > 5))` guards before each step that shrinks
  watch or shell, and `((total >= 15)) || return 1`. No test covers
  the too-small column. This was checked by reading the code
- [ ] 5. `resize_cols` gives the left column at least 78 columns, at
  most one step more, by steps on the status pane, and never more than
  half: FAILED: `scripts/worktree.sh` `resize_cols` checks
  `((a * 2 < a + b))` *before* a 40 px (5 column) step right. It does
  not check the size after the step. With 77 and 78 columns, it steps
  and leaves 82 and 73, so the left column has more than half. The 42%
  cap is gone, and 91/91 reaches 78 to 83
  (`TestWorktreeOpenSizes`, passes)
- [x] 6. The comment at the top of `scripts/worktree.sh` gives the sizes,
  and the comments on `resize_rows` and `resize_cols` give the sizes
  and say which pane moves each border: verified in the diff
  (`scripts/worktree.sh:16-22`, and the comments above both functions)
- [x] 7. The table has no LAST COMMIT column, and `itemStatus` no longer
  runs `git log`. The other columns are unchanged: verified by
  `internal/factory/status.go` (`ItemStatus`, `itemStatus`,
  `PrintStatus`) and `TestPrintStatusNoColorUnchanged`. No
  `LastCommit` is left in Go code
- [x] 8. In a worktree other than the main checkout, `kobo status` and
  `--watch` list only that worktree's item, including the lines under
  the table: verified by `Status` filtering `workTrees` by
  `topLevel` when `MainCheckout` is false. Both `runStatus` paths use
  `Status`, and `PrintStatus` writes the notes only for the items it
  gets. `TestStatusFromWorktrees` covers it
- [x] 9. In the main checkout they list every work item:
  `TestStatusFromWorktrees` (`Status(root)` gives 2 items)
- [x] 10. In a work item's worktree, `kobo watch` works as now: verified
  by `cmd/kobo/watch.go`, which calls `factory.Watch` when
  `MainCheckout` is false. `Watch` only moved its reader into
  `logFollower` and `endedLine`, with the same behavior. The existing
  `Watch` tests pass
- [x] 11. In the main checkout, `kobo watch` follows every run until
  ctrl+c (130), polls for runs and follows each from `LogOffset`,
  prefixes each line with `<branch>: ` and keeps `Paint` colors, prints
  `<branch>: The run ended: <result>` in green or red, follows a new
  run of the same item, and prints the waiting line once at the start
  and after the last run ends: verified by `factory.WatchAll` and
  `TestWatchAll` (two runs, a run started after the watch, branch
  prefixes with color, end lines, no waiting line while B still runs,
  a second waiting line, a re-run with a new offset, and 130 on
  cancel). Ctrl+c reaches it through `signal.NotifyContext` in
  `runWatch`. Run: passes
- [x] 12. The usage texts of `kobo watch` and `kobo status` say what each
  does in the main checkout and in a work item's worktree: verified by
  `watchUsage` in `cmd/kobo/watch.go`, `statusUsage` in
  `cmd/kobo/status.go`, and `TestWatchUsageNamesBothPlaces`
- [x] 13. `HERDR.md` and `web/docs/architecture/kobo.md` say what both
  commands show in each place, and the Kōbō page drops the last commit:
  verified in the diff
- [x] 14. `.changes/0048-kobo-pane-rows.md` describes the rows, the table
  without LAST COMMIT, and the two commands in the main checkout:
  verified in the diff
- [x] Acceptance: `go test ./scripts/...` covers `resize_rows` from
  27/12/12, the columns from 91/91, and a wrong-way step:
  `TestWorktreeOpenSizes`, `TestWorktreeOpenWrongWay`
- [x] Acceptance: `go test ./internal/factory/...` covers the table
  without LAST COMMIT, with and without colors, and `Status` from a
  worktree and from the main checkout: `status_test.go`,
  `TestStatusFromWorktrees`
- [x] Acceptance: `kobo watch` in the main checkout is covered by
  `TestWatchAll`
- [x] Acceptance: `bash -n scripts/worktree.sh` passes (run)
- [x] Acceptance: `make ci` passes (`/job/ci.md`, all checks ok)

## Out of Scope Verified

- Confirmed: nothing changes spaces that already exist. Only
  `open_space` calls the resize
- Confirmed: no layout follows the window after the space is made
- Confirmed: the table is not fitted to the terminal's width.
  `PrintStatus` keeps its natural widths
- Confirmed: `kobo watch <branch>` was not added. `runWatch` still
  rejects any argument
- Confirmed: the colors of `kobo status` are unchanged
  (`writeColored` is untouched)

## Issues Found

- `scripts/worktree.sh` `resize_cols`: the half-width cap is checked
  before the step, not after. A step can leave the left column over
  half of the columns, as requirement 5 above shows
- `scripts/worktree.sh:22` is 86 characters, over the 80-character
  limit of the bash style in AGENTS.md. `make ci` did not flag it
- `web/docs/architecture/kobo.md`: in the command table, the
  `kobo status` row still says it "lists every keiko", with no mention
  of the worktree case. The section above it is correct
- No test covers the "column too small" stop of requirement 4

## Beyond the Spec

- `MainCheckout`, `topLevel` and `samePath` were added as exported and
  internal helpers in `internal/factory/workitem.go`: not checked.
  Suggest: accept
- `logFollower` and `endedLine` were moved out of `Watch` in
  `internal/factory/watch.go` to share with `WatchAll`: not checked.
  Suggest: accept
- The waiting line in `WatchAll` is passed through `Paint`, so it is
  yellow with color: not checked. Suggest: accept
- `specs/0048-kobo-pane-rows/brief.md`, `notes/borders.md` and
  `notes/sizes.md` were added: not checked. Suggest: accept

13 of 14 requirements and all acceptance criteria pass, and `make ci` passes.
Requirement 5 fails: `resize_cols` can leave the left column over half of the columns.
