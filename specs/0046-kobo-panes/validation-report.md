# Validation: kobo Finds Its Herdr Panes, and a Pane Each for Status and Watch

## Requirements Check

- [x] 1. `herdr.Terminal` runs `hc ls --json` with both `--label`
  filters, reads `terminals[].address` and `state`, returns the first
  live terminal or `""`, and an unreadable output is an error that
  names `hc ls`: verified by `internal/herdr/herdr.go` (`Terminal`),
  `TestTerminal`, `TestTerminalArgs`, `TestTerminalFirstLive` and
  `TestTerminalErrors`
- [x] 2. The tests read `hc ls --json` in the `hc 0.1.23` shape, with
  every field of `notes/hc-ls.md` (`hidden_finished`, `address`,
  `agent`, `cwd`, `state`, `status`, `turn`, `where`), and cover a
  terminal that is not live and an empty `terminals` list: verified by
  `lsOut` and `terminals()` in `internal/herdr/herdr_test.go`
- [x] 3. `Notify` returns `no planner pane for <worktree>` and sends
  nothing; `kobo run` prints `warning: sending the result to the
  planner: no planner pane for <worktree>`, the result and exit code
  stay the same, and outside Herdr nothing is sent or printed: verified
  by `internal/herdr/herdr.go` (`Notify`), `cmd/kobo/run.go`
  (`notifyPlanner`, deferred and print-only), `TestNotifyNoPlanner`
  and the `no planner pane` and `outside Herdr` subtests of
  `TestNotifyPlanner`
- [x] 4. `kobo approve` in Herdr with neither pane prints `warning: no
  kobo watch pane for <worktree>` then `Follow it with: kobo watch`;
  outside Herdr it prints only the second line: verified by
  `cmd/kobo/approve.go` (`follow`), `TestFollowWithoutTerminal` and
  `TestFollowOutsideHerdr`
- [x] 5. `worktree.sh open` makes four named panes: `planner` on the
  right at full height (split right first, from Claude on the brief),
  `kobo status` at the top left with `<main>/bin/kobo status --watch`
  typed in, `kobo watch` in the middle left and `shell` at the bottom
  left, which is never typed into: verified by `open_space` in
  `scripts/worktree.sh` and `TestWorktreeOpenFourPanes` (3 splits, 4
  names, one `hc send`, to t1); `cmd/kobo/new.go:63` calls `open`
- [x] 6. The terminals get `openkata.pane` = `planner`, `status`,
  `watch`, `shell` and `openkata.worktree` = the worktree folder:
  verified by `open_space` and `TestWorktreeOpenFourPanes`
- [x] 7. The resize sends `pane.resize` with `px`, reads `cols` and
  `rows` from `hc get`, keeps the left column at most 42% of the
  columns, gives each left pane about a third of the rows (status at
  most 34%, watch 30–37%, so the shell keeps at least about 29%), shows
  the space for the resize and shows the user's space again, and warns
  and goes on when it fails: verified by `size_of`, `step`,
  `resize_cols`, `resize_rows` and `open_space` in
  `scripts/worktree.sh`; `kobo new` passes the script's stderr through
  and its exit code stays 0 (`cmd/kobo/new.go:65`); no `amount` in the
  log of `TestWorktreeOpenFourPanes`; `bash -n` passes
- [x] 8. `scripts/worktree.sh new` keeps its two panes: verified by
  `new` calling `open_two`, which is unchanged
- [x] 9. `kobo approve` looks for the `watch` pane, then the
  `kobo-run` pane, interrupts it and types `<main>/bin/kobo watch`:
  verified by `cmd/kobo/approve.go` (`follow`), `TestFollowSwitchesPane`
  and `TestFollowFallsBackToRunPane`
- [x] 10. With a terminal and empty `NO_COLOR`, `kobo status` and
  `--watch` color the header bold, the phases (failed red,
  building/verifying yellow, verified/pull request open green, merged
  dim, planning/approved plain), the PR state (open green, merged
  magenta, closed red) and the lines under the table red: verified by
  `phaseCode`, `prCode`, `writeColored` and `PrintStatus` in
  `internal/factory/status.go`, `useColor()` passed in
  `cmd/kobo/status.go`, and `TestPrintStatusColors`
- [x] 11. Column widths come from the plain text, so colored columns
  line up: verified by `writeColored` (widths from
  `utf8.RuneCountInString` of the plain cells) and
  `TestPrintStatusColorAligns`
- [x] 12. Without color the table is byte for byte the same: verified
  by the unchanged `tabwriter` settings and the same cell text (`%d`
  and `Duration` `%s` equal `fmt.Sprint` and `.String()`), and
  `TestPrintStatusNoColorUnchanged`
- [ ] 13. Docs describe the four panes, the colors of `kobo status` and
  the warnings: FAILED: `HERDR.md` describes the four panes and the
  warnings (`HERDR.md:52-59`) but says nothing about the colors of
  `kobo status`. The comment at the top of `scripts/worktree.sh`
  (`scripts/worktree.sh:10-18`) describes the four panes but neither
  the colors nor the warnings. The Kōbō page only says "in color on a
  terminal" (`web/docs/architecture/kobo.md:112`), without the colors
  of requirement 10
- [x] 14. The `kobo-plan` skill says the `kobo watch` pane follows the
  run, and its `CHANGELOG.md` says so: verified by
  `.agents/skills/kobo-plan/SKILL.md:122` and
  `.agents/skills/kobo-plan/CHANGELOG.md:7`
- [x] 15. `.changes/0046-kobo-panes.md` describes the fix, the layout
  and the colors, linking the Kōbō page: verified by reading the file
- [x] Done when: `go test ./internal/herdr/... ./cmd/kobo/...
  ./internal/factory/... ./scripts/...` passes (run here), `bash -n
  scripts/worktree.sh` passes (run here), the script sends `px` and
  reads `cols`, and `make ci` passed (`/job/ci.md`)

## Out of Scope Verified

- Confirmed: the panes of spaces made before this change are not
  moved; only the `kobo-run` fallback in `kobo approve` was added
- Confirmed: no code reads older `hc` shapes (`id`, `terminal`,
  `live`, a bare list); `listed` has only `address` and `state`
- Confirmed: `kobo watch` colors and other commands are not changed
- Confirmed: no layout that follows the window's size after the space
  is made; the resize runs once in `open_space`

## Issues Found

- Commit `f3693fb` says that "HERDR.md and the Kobo page ... say that
  kobo status uses colors". `HERDR.md` has no mention of colors (see
  requirement 13)
- `cmd/kobo/approve.go:83`: the comment of `follow` still says it
  "points the kobo run pane at kobo watch"; it now looks for the watch
  pane first
- `internal/herdr/herdr.go:76-86`: an object without a `terminals` key,
  or entries with an `id` and no `address`, give `""` with no error.
  The spec asks only that unreadable output be an error, so this is a
  note and not a failed requirement

## Beyond the Spec

- `internal/herdr/herdr.go:13-22`: exported constants for the label
  keys and the pane names, among them `PaneStatus` and `PaneShell`,
  which no Go code uses: not checked. Suggest: accept
- `web/docs/architecture/kobo.md:341-342`: a paragraph says that work
  items made before this change have a `kobo run` pane that
  `kobo approve` uses: not checked. Suggest: accept
- `HERDR.md:14-16`: the "New branches" intro now says that a branch
  started with `kobo` gets more panes on the left and other work gets
  one shell: not checked. Suggest: accept
- `cmd/kobo/status.go`: `watchStatus` takes a new `color` argument, and
  `internal/factory/state_test.go` was changed to pass `false` to
  `PrintStatus`: not checked. Suggest: accept

Result: 14 of 15 requirements and the acceptance criteria pass.
Requirement 13 fails: HERDR.md and the worktree.sh comment do not describe the colors (and the comment does not describe the warnings).
