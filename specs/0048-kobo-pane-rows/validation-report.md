# Validation: A Work Item's Panes Show Its Own Status, at Sizes That Fit

## Requirements Check

- [x] 1. `resize_rows` moves the status/watch border with the status
  pane and the watch/shell border with the shell pane, and never
  resizes the watch pane: verified by `scripts/worktree.sh`
  (`resize_rows` steps only `${sp}` and `${hp}`) and
  `TestWorktreeOpenSizes`, which fails on any `pane.resize` of `p3`
- [x] 2. 16 px steps, the status pane sized first to 5 rows, then the
  shell pane stepped until the watch pane has 30% to 37%: verified by
  the branch order in `resize_rows` and by `TestWorktreeOpenSizes`
  (from 27/12/12, status ends at 5 and watch in the band). Run: passes
- [x] 3. Each step checks that the pane changed size the intended way,
  and the resize stops and warns otherwise: verified by `step`
  (`grow|shrink`, `return 1` on a wrong move or no move), the
  `|| echo ... warning` in `open_space`, and
  `TestWorktreeOpenWrongWay` (exactly 2 `pane.resize` calls, both
  warnings)
- [x] 4. No step takes the watch or shell pane below 5 rows, and the
  resize stops and warns when the column is too small: verified by the
  `((b > 5))` and `((c > 5))` guards before each step that shrinks
  the watch or shell pane, and `((total >= 15)) || return 1`. Checked
  by reading. No test covers this case
- [x] 5. `resize_cols` gives the left column at least 78 columns and at
  most one step more, by steps on the status pane, and never over
  half. The 42% cap is gone: verified by `resize_cols`, which now
  checks `(((a + 5) * 2 <= a + b))` before each grow step, so the size
  after the step is checked (the round 1 failure is fixed). The band is
  78 to 83 with 5-column steps. `TestWorktreeOpenSizes` takes 91/91 to
  78 to 83. Run: passes
- [x] 6. The comment at the top of `scripts/worktree.sh` and the
  comments on `resize_rows` and `resize_cols` give the sizes and say
  which pane moves each border: verified in `scripts/worktree.sh`. No
  line in the script is over 80 characters now
- [x] 7. No LAST COMMIT column, and no `git log` per item. The other
  columns are unchanged: verified by `internal/factory/status.go`
  (`ItemStatus`, `itemStatus`, `PrintStatus`) and
  `TestPrintStatusNoColorUnchanged`. No `LastCommit` is left in Go code
- [x] 8. In a worktree other than the main checkout, `kobo status` and
  `--watch` list only that worktree's item, with the lines under the
  table: verified by `Status`, which filters `workTrees` by `topLevel`
  when `MainCheckout` is false, and by `TestStatusFromWorktrees`
- [x] 9. In the main checkout, they list every work item: verified by
  `TestStatusFromWorktrees` (`Status(root)` gives 2 items)
- [x] 10. In a work item's worktree, `kobo watch` works as now: verified
  by `cmd/kobo/watch.go`, which calls `factory.Watch` when
  `MainCheckout` is false. `Watch` only moved its reader into
  `logFollower` and `endedLine`. The existing `Watch` tests pass
- [x] 11. In the main checkout, `kobo watch` follows every run until
  ctrl+c, which exits 130. It polls, follows each run from
  `LogOffset`, including runs started later, puts `<branch>: ` before
  each line and keeps the `Paint` colors, prints `<branch>: The run
  ended: <result>` in green or red, follows a new run of the same item,
  and prints the waiting line at the start and after the last run
  ends: verified by `factory.WatchAll` and `TestWatchAll`. Run: passes
- [x] 12. The usage texts of `kobo watch` and `kobo status` say what each
  does in both places: verified by `watchUsage` in `cmd/kobo/watch.go`,
  `statusUsage` in `cmd/kobo/status.go`, and
  `TestWatchUsageNamesBothPlaces`
- [x] 13. `HERDR.md` and `web/docs/architecture/kobo.md` say what both
  commands show in each place, and the Kōbō page drops the last commit:
  verified in the diff (`HERDR.md`, and the `kobo status` section and
  command table of the Kōbō page). See Issues Found for a repeated
  phrase
- [x] 14. `.changes/0048-kobo-pane-rows.md` describes the rows, the
  table without LAST COMMIT and the two commands in the main checkout:
  verified in the diff
- [x] Acceptance: `go test ./scripts/...` covers `resize_rows` from
  27/12/12, the columns from 91/91, and a wrong-way step:
  `TestWorktreeOpenSizes`, `TestWorktreeOpenWrongWay`. Run: passes
- [x] Acceptance: `go test ./internal/factory/...` covers the table
  without LAST COMMIT, with and without colors, and `Status` from a
  worktree and from the main checkout: `status_test.go`,
  `TestStatusFromWorktrees`. Run: passes
- [x] Acceptance: `kobo watch` in the main checkout (two runs, branch
  prefixes, a run found later, end and rerun, the waiting line, 130 on
  cancel): `TestWatchAll`. Run: passes
- [x] Acceptance: `bash -n scripts/worktree.sh` passes (run)
- [x] Acceptance: `make ci` passes (`/job/ci.md`, all checks ok)

## Out of Scope Verified

- Confirmed: spaces that exist now are not changed. Only `open_space`
  calls the resize
- Confirmed: no layout follows the window after the space is made
- Confirmed: the table is not fitted to the terminal's width.
  `PrintStatus` keeps its natural widths
- Confirmed: `kobo watch <branch>` was not added. `runWatch` still
  rejects any argument
- Confirmed: the colors of `kobo status` are unchanged
  (`writeColored` is untouched)

## Issues Found

- `web/docs/architecture/kobo.md:115`: the `kobo status` row of the
  command table repeats a phrase: "It shows its phase, pull request
  and totals, with its phase, pull request and totals, in color ...".
  The content the spec asks for is there, but the sentence is garbled
- No test covers the "column too small" stop of requirement 4. The
  code was checked by reading only

## Beyond the Spec

- `MainCheckout` (exported), `topLevel` and `samePath` in
  `internal/factory/workitem.go`: not checked. Suggest: accept
- `logFollower` and `endedLine` moved out of `Watch` in
  `internal/factory/watch.go` to share with `WatchAll`: not checked.
  Suggest: accept
- The waiting line in `WatchAll` goes through `Paint`, so it is yellow
  with color: not checked. Suggest: accept
- `specs/0048-kobo-pane-rows/brief.md`, `grilling.md`,
  `notes/borders.md`, `notes/sizes.md`, and the round 1
  `validation-report.md` and `review-report.md`: not checked.
  Suggest: accept

All 14 requirements and all acceptance criteria pass, and `make ci` passes.
The round 1 failure in `resize_cols` is fixed; one doc row repeats a phrase.
