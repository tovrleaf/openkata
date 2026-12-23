# Validation: kobo Finds Its Herdr Panes, and a Pane Each for Status and Watch

## Requirements Check

- [x] 1. `herdr.Terminal` runs `hc ls --json --label
  openkata.pane=<pane> --label openkata.worktree=<worktree>`, reads
  `terminals[].address` and `state`, returns the first live terminal
  or `""`, and output it cannot read is an error that names `hc ls`:
  verified by `internal/herdr/herdr.go:68-88`, `TestTerminal`,
  `TestTerminalArgs`, `TestTerminalFirstLive` and `TestTerminalErrors`
- [x] 2. The tests use `hc 0.1.23` output with every field of
  `notes/hc-ls.md` (`hidden_finished`, `address`, `agent`, `cwd`,
  `state`, `status`, `turn`, `where`). They cover a terminal that is
  not live and an empty `terminals` list: verified by `lsOut` and
  `terminals()` in `internal/herdr/herdr_test.go`
- [x] 3. `Notify` returns `no planner pane for <worktree>` and sends
  nothing. `kobo run` prints `warning: sending the result to the
  planner: <err>` and changes neither the result nor the exit code.
  Outside Herdr it returns early and prints nothing: verified by
  `internal/herdr/herdr.go` (`Notify`), `cmd/kobo/run.go:118,281-298`,
  `TestNotifyNoPlanner` and `TestNotifyPlanner`
- [x] 4. `kobo approve` in Herdr with neither pane prints `warning: no
  kobo watch pane for <worktree>` and then `Follow it with: kobo
  watch`. Outside Herdr it prints only the second line: verified by
  `cmd/kobo/approve.go` (`follow`), `TestFollowWithoutTerminal` and
  `TestFollowOutsideHerdr`
- [x] 5. `worktree.sh open` makes four named panes. The `planner` is
  split right first, so it has full height and runs Claude on the
  brief. `kobo status` is at the top left with `<root>/bin/kobo status
  --watch` typed in, `kobo watch` is in the middle left and `shell` at
  the bottom left. Only the status pane gets `hc send`: verified by
  `open_space` in `scripts/worktree.sh` and `TestWorktreeOpenFourPanes`
- [x] 6. The terminals get `openkata.pane` set to `status`, `watch`,
  `shell` and `planner`, and `openkata.worktree` set to the worktree
  folder: verified by `open_space` and `TestWorktreeOpenFourPanes`
- [x] 7. The resize sends `pane.resize` with `px`, and `amount` does
  not appear in the script. Sizes come from `cols` and `rows` of `hc
  get` (`size_of`). The left column gets at most 42% of the columns
  (`resize_cols`). In `resize_rows`, status gets at most 34% of the rows
  and watch gets 30–37%. The space is shown for the resize and the
  user's space is shown again afterwards. A failed resize warns, and
  the script goes on: verified by reading `scripts/worktree.sh` and by
  `bash -n`
- [x] 8. `scripts/worktree.sh new` still calls `open_two`, which makes
  two panes and is unchanged: verified by reading `scripts/worktree.sh`
- [x] 9. `kobo approve` looks for the `watch` pane, then the
  `kobo-run` pane, interrupts it and types `<main>/bin/kobo watch`:
  verified by `cmd/kobo/approve.go` (`follow`), `TestFollowSwitchesPane`
  and `TestFollowFallsBackToRunPane`
- [x] 10. With color on, the header is bold. `failed` is red,
  `building` and `verifying` yellow, `verified` and `pull request open`
  green, `merged` dim, and `planning` and `approved` plain. A pull
  request is green when open, magenta when merged and red when
  closed. The lines under the table are red. `useColor()` is passed
  for both `kobo status` and `--watch`: verified by `phaseCode`,
  `prCode`, `writeColored` and `PrintStatus` in
  `internal/factory/status.go`, `cmd/kobo/status.go:44,51`, and
  `TestPrintStatusColors`
- [x] 11. Column widths come from the plain text of each cell:
  verified by `writeColored` (`utf8.RuneCountInString` of the plain
  cells) and `TestPrintStatusColorAligns`
- [x] 12. Without color, the table goes through the same `tabwriter`
  settings `(0, 4, 2, ' ', 0)` with the same cell text: verified by
  the diff of `internal/factory/status.go` and
  `TestPrintStatusNoColorUnchanged`
- [x] 13. `HERDR.md:52-65` describes the four panes, the warnings and
  the colors. The comment at the top of `scripts/worktree.sh:10-22`
  covers the same three. The Kōbō page covers them too: the colors at
  `web/docs/architecture/kobo.md:112` and the panes and warnings at
  `kobo.md:333-353`. Verified by reading the files
- [x] 14. The `kobo-plan` skill says that the `kobo watch` pane follows
  the run, and its changelog says so: verified by
  `.agents/skills/kobo-plan/SKILL.md:122` and
  `.agents/skills/kobo-plan/CHANGELOG.md:7`
- [x] 15. `.changes/0046-kobo-panes.md` describes the fix, the layout
  and the colors, and links to the Kōbō page: verified by reading the
  file
- [x] Acceptance criteria: `go test ./internal/herdr/... ./cmd/kobo/...
  ./internal/factory/... ./scripts/...` passes (run here).
  `bash -n scripts/worktree.sh` passes (run here). The script sends
  `px`, never `amount`, and reads `cols`. `make ci` passed
  (`/job/ci.md`)

## Out of Scope Verified

- Confirmed: the panes of spaces made before this change are not
  moved. The only change for them is the `kobo-run` fallback in
  `kobo approve`
- Confirmed: no code reads older `hc` shapes. `listed` has only
  `address` and `state`
- Confirmed: the colors of `kobo watch` and the output of other kobo
  commands are unchanged
- Confirmed: the layout does not follow the window's size after the
  space is made. The resize runs once, in `open_space`

## Issues Found

- None. The commit messages agree with the code. Commit `f28d44e`
  fixed the round-1 failure of requirement 13 and the stale comment of
  `follow` (`cmd/kobo/approve.go:83-85`)
- Note, not a failed requirement: `internal/herdr/herdr.go:76-87`
  returns `""` with no error for an object that has no `terminals`
  key. The spec makes only output it cannot read an error

## Beyond the Spec

- `internal/herdr/herdr.go:13-22`: exported constants for the label
  keys and the pane names. No Go code uses `PaneStatus` or
  `PaneShell`: not checked. Suggest: accept
- `AGENTS.md:69`: says "four Herdr panes" where it said three: not
  checked. Suggest: accept
- `HERDR.md:14-16`: the "New branches" intro says that a feature
  started with `kobo` gets more left panes: not checked. Suggest: accept
- `web/docs/architecture/kobo.md:341-342`: a paragraph on the
  `kobo run` pane of older work items: not checked. Suggest: accept
- `cmd/kobo/status.go`: `watchStatus` takes a `color` argument, and
  `internal/factory/state_test.go` passes `false` to `PrintStatus`:
  not checked. Suggest: accept
- `specs/0046-kobo-panes/validation-report.md` and `review-report.md`
  from round 1: not checked. Suggest: accept

Result: all 15 requirements and the acceptance criteria pass.
Round 2 fixed requirement 13, and no new issues were found.
