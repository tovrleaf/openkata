---
status: Implementing
depth: Standard
---

# kobo status Fits a Work Item's Pane, and the Rows Get Sized

## Story

As the maintainer, I want the `kobo status` pane of a work item's space
to show its whole table. The pane has 5 rows and 81 columns. In the
worktree, the table repeats what the space already says: the branch on
each row and the pull request the planner hears about. I also want
`kobo new` to give the left panes the rows spec 0048 asked for. It did
not, for 0051 or for this space.

## Background

Checked on 2026-12-26, on branch `feature/0052-kobo-status-views`:

- `kobo status --watch` clears the screen each round and prints `kobo
  status at 15:04:05`, then the table (`watchStatus` in
  `cmd/kobo/status.go`). Plain `kobo status` prints the table with no
  title
- The table has the columns BRANCH, PHASE, PULL REQUEST, JOBS, TIME and
  TOKENS IN/OUT (`PrintStatus` in `internal/factory/status.go`). With
  this branch in planning, a row is 86 characters wide. The status pane
  has 81 columns, so the row wraps
- `writeColored` colors cells by their column number: 1 is the phase
  and 2 the pull request
- The phase says `pull request open`, `merged`, or `failed` for a
  closed pull request (`phase`). When a run ends, `kobo run` sends its
  result, with the pull request's link, to the planner pane
- `factory.Status` knows whether it runs in the main checkout
  (`MainCheckout`). In a work item's worktree it lists only that item
- `runStatus` syncs the board before it prints, every round without
  `--watch` and once a minute with it (`syncItems`). The sync writes to
  stderr: `no card for 0051: run kobo board add 0051` for a numbered
  item with no card (`SyncCard` in `internal/factory/card.go`), and
  `warning: board: ...` lines. The user saw these lines above the table
  in a 5-row pane, which pushed the table out of it
- The spaces of 0051 and this branch opened with the left panes at 20,
  19 and 12 rows, and 81 columns. Spec 0048 asked for 5 rows, 30% to
  37% and the rest. `resize_rows` in `scripts/worktree.sh` warned
  `could not size the rows` into the output of `kobo new`, in the main
  checkout's pane, where the user did not see it
- `notes/rows.md` shows why. A row is about 16.8 px, and a step is
  16 px. So now and then a step moves the border but leaves the stepped
  pane's row count the same. `step` fails when the size stays for 1 s,
  so the resize stopped at the eighth step. The next step would have
  worked. The fake Herdr in `scripts/scripts_test.go` moves one row per
  step, so the tests did not see it

## Requirements

### The title

1. `kobo status` prints a title as its first line, and `kobo status
   --watch` as the first line of each round. Its parts are joined by ` · `: a space, U+00B7 and a space
   - In the main checkout: `kobo status · 00:31:41`
   - In a work item's worktree: `kobo status ·
     0051-risk-critical-thinking · 00:31:41`. The branch is the work
     item's, without its type and the slash. A branch with no slash
     shows whole. A worktree with no work item, such as one on a
     detached HEAD, gets the main checkout's title
2. The word `at` goes from the title

### The table in a work item's worktree

3. In a work item's worktree, the table has the columns PHASE, JOBS,
   TIME and TOKENS IN/OUT. BRANCH and PULL REQUEST go. With color, the
   header is bold and the phase has the color of its meaning, as now
4. In the main checkout, the table keeps every column and its colors

### The board lines

5. The lines the board sync writes come after the table and the lines
   under it, in both views. No line comes before the title or the table
6. `kobo status --watch` keeps the lines of the last board sync and
   prints them after the table every round, until the next sync
   replaces them

### The rows a round takes

7. `kobo status --watch` writes no newline after the last line of a
   round, so 5 lines fit a 5-row pane. Plain `kobo status` ends its
   last line with a newline

### The rows of the left column

8. A step that leaves the stepped pane's size the same does not stop
   the resize. Three such steps in a row do, with the warning
9. A step that moves the size the other way stops the resize at once,
   as now
10. The fake Herdr of the tests keeps each border's place in pixels
    and gives a pane its height in pixels divided by 17, rounded down.
    So some 16 px steps change no row count, as `notes/rows.md` shows

### The warnings of `worktree.sh open`

11. Each warning of the resize names the sizes the panes were left at
    and says to drag the borders. An example: `worktree: warning: could
    not size the rows (status 20, watch 19, shell 12): drag the
    borders`. The columns' warning gives the columns of the left
    column and the planner
12. `worktree.sh open` types each warning it prints into the planner
    pane with `hc send`, as well as printing it. A failed `hc send`
    does not stop the script

### Docs

13. `HERDR.md` and the Kōbō page (`web/docs/architecture/kobo.md`)
    give the title and the columns of each view. The comments in
    `scripts/worktree.sh` say that a step can leave a pane's size the
    same, and when the resize stops. `HERDR.md` says the planner
    tells the user a warning that comes into its pane
14. A changelog fragment, `.changes/0052-kobo-status-views.md`,
    describes what changed: the title, the worktree's table and the
    board lines after the table. It also gives the fixed rows and the
    warnings in the planner pane

## Out of Scope

- Spaces that exist now. Their user drags the panes
- Fitting the main checkout's table to the terminal's width
- The colors of the table, which work
- What `kobo watch` shows
- Lines past 5 in a worktree's pane. A failed run's stop reason, a gh
  problem and a board line at once push the title off the top. That is
  rare, and the phase still shows
- Keeping the warnings in a file for later. The retro card on the
  board decides that

## Rejected Approaches

- **A longer wait in `step`.** The size never changes after such a
  step: the probe waited 2.5 s. Waiting longer only makes `kobo new`
  slower
- **A step of 17 px.** The row height depends on the font size and
  the zoom. A step bigger than a row could skip the size wanted
- **Keeping PULL REQUEST in the worktree's table.** The phase says
  whether the pull request is open, merged or closed, and the planner
  gets its link

## Risks

- **Why `resize_rows` stopped** (`rows.md`). It was thought to stop on
  a slow Herdr. **Found**: a 16 px step can leave the stepped pane's
  row count the same, and `step` fails on that. Requirements 8 to 10
  come from it
- **The fixed resize reaches the sizes on real Herdr** (`resize.md`).
  With requirements 8 and 9, the rows went from 27, 12 and 12 to 5, 18
  and 27, with the watch pane at 36%. Two of 39 steps changed nothing,
  never two in a row. **Passed**
- **Five lines fit a 5-row pane with no final newline** (`lines.md`).
  The screen held all five lines, the first included. **Passed**
- **A warning typed into a busy planner waits its turn** (`send.md`).
  Typed into Claude while it wrote a story, the warning waited in its
  queue. Claude told the user after the story ended, and the story was
  not cut. **Passed**

## Acceptance Criteria

- `go test ./internal/factory/...` covers the worktree's table, with
  and without color, and the main checkout's table with every column
- `go test ./cmd/kobo/...` covers the title of `kobo status` and
  `kobo status --watch` in each view, with ` · ` and no `at`. It
  covers board lines after the table, kept from one round to the next,
  and a round of `--watch` that ends with no newline
- `go test ./scripts/...` covers `resize_rows` with the fake Herdr of
  requirement 10. From 27, 12 and 12 rows, the status pane ends with 5
  rows and the watch pane with 30% to 37%, with no warning. A fake
  where steps never move warns after three steps for the rows. The
  warning gives the sizes, and `hc send` types it into the planner's
  terminal
- `bash -n scripts/worktree.sh` passes
- `make ci` passes
