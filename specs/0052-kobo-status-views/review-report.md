# Review

## Findings

None.

## Suggestions

- `cmd/kobo/status.go`: when a `--watch` round fails to read, the
  title falls back to the main checkout's form,
  `StatusTitle("", ...)`, even in a work item's worktree. The pane then
  loses the branch name until the next good round. Keeping the last
  good view's branch would keep the title stable.
- `cmd/kobo/status.go`: `read` calls `factory.MainCheckout` on every
  round, which runs two more `git` commands every 10 seconds. The
  answer cannot change while the command runs, so it could be worked
  out once before the loop.
- `cmd/kobo/status.go`: board warnings used to go to stderr. Now they
  go to stdout, after the table, also without `--watch`. A script that
  reads `kobo status` stdout now gets `warning: board:` lines mixed
  in. The changelog fragment says where the lines go but not that
  they moved from stderr to stdout. Saying so would help.
- `scripts/worktree.sh`: `warn` types the warning into the planner
  with `hc send`, which presses Enter. Claude may still be starting
  with the brief at that point, so the warning arrives as a second
  prompt queued behind the brief. That is the intended effect, but
  nothing checks that the planner is live before sending. If the
  launch fails, the text goes to whatever owns the terminal.
- `HERDR.md`, `web/docs/architecture/kobo.md`: two new lines run past
  the 80-column wrap that the markdown-style rule asks for ("JOBS,
  TIME and TOKENS IN/OUT. In a work item's worktree it has the
  columns…" and "after the table. The phases are planning, …").
- `cmd/kobo/status_test.go`: `TestWatchStatusWorktreeTitle` and
  `TestRunStatusWorktreeView` write the `·` literally, while the other
  tests use `\u00b7`. One form throughout would read more evenly.

The column refactor, the worktree view, the board-line cache and the
resize changes for stuck steps hold up: `go test` passes for
`cmd/kobo`, `internal/factory` and `scripts`. No findings, only
suggestions.
