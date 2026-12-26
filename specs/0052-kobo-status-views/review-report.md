# Review

## Findings

### Weak test: the choice of the worktree view in `runStatus` has no test

- **Where**: `cmd/kobo/status.go:107`
- **What**: `read` picks the worktree view (branch in the title, four
  columns) when `factory.MainCheckout` returns false and there is one
  item. No test runs `runStatus` from a work item's worktree. The only
  test that reaches `read`, `TestStatusSyncsBoardAndSurvivesFailure`,
  runs in the main checkout with no items, so `len(items) == 1` is
  false whatever the checkout test says. The `renderStatus` tests build
  a `statusView` by hand and never reach this code. If `!main` became
  `main`, or the condition were dropped, a worktree would still print
  the full table with the main title, and every test would pass.
- **Fix**: Add a `runStatus` test that adds a worktree on a
  `feat/NNNN-x` branch, runs from inside it, and checks for the
  `kobo status · NNNN-x · ` title and a header with no BRANCH column.
  Add a second case for the main checkout with that worktree, which
  should print the full table.

## Suggestions

- `cmd/kobo/status.go`: board sync warnings (`warning: board: ...`)
  now go to stdout, not stderr, including in one-shot
  `kobo status`. A script that reads stdout will now get them
  mixed into the table. If that's intended, say in the changelog
  fragment that the warnings moved from stderr to stdout.
- `cmd/kobo/status.go:172`: a failed read in `--watch` prints the main
  checkout title even in a worktree, so the branch disappears from the
  title for that round. Keep the last branch, or work it out without
  `factory.Status`, so the title doesn't change.
- `cmd/kobo/status.go:107`: in `--watch`, each round runs
  `git worktree list` and `git rev-parse` again through
  `MainCheckout`, though `factory.Status` has just done the same
  work. Working it out once before the loop would cost less.
- `cmd/kobo/status.go`: in the 5-row status pane, the title, header and
  row leave room for two board lines. If a sync prints more, the table
  scrolls off. Consider printing only the last board line in the
  worktree view.
- `scripts/worktree.sh:294`: `hc send` pastes the warning and presses
  Enter in the planner pane, where Claude has just started on the
  brief. The warning arrives as a user message, possibly while the
  first turn is still running. That matches HERDR.md, but it is worth
  checking once in the real app that the message doesn't break into
  the brief's first turn.
- `web/docs/architecture/kobo.md:824`: the edited line runs past 80
  characters. Rewrap the paragraph.

One finding: the worktree view of `kobo status` works as written but
has no test that would catch it breaking.
