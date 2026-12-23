---
status: Implementing
depth: Standard
---

# A Work Item's Panes Show Its Own Status, at Sizes That Fit

## Story

As the maintainer, I want to see the `kobo status` table as soon as
`kobo new` opens a work item's space. Spec 0046 meant to give each
left pane about a third of the rows. The space of 0047 opened with the status pane
at about 0 rows, and I dragged it open by hand. At the pane's width, the
table wraps onto a second line. It also lists every work item, not the
one the space is for.

From the main checkout I want the opposite: `kobo status` lists every
work item, as now, and `kobo watch` follows every run. Now `kobo watch`
there says "This work item has not run yet."

## Background

Checked on 2026-12-23, on branch `feature/0048-kobo-pane-rows`, with
`hc 0.1.23`:

- `kobo new` opened this branch's space too. `hc get` gives its left
  panes 1, 41 and 12 rows (status, watch, shell), and 76 columns. The
  planner has 106 columns. The columns are right. The rows are not
- After the splits, the left panes have about 27, 12 and 12 rows
  (`specs/0046-kobo-panes/notes/layout.md`). The shell still has its
  12, so all the status pane lost went to the watch pane
- `resize_rows` in `scripts/worktree.sh` steps `up` on the status pane
  until that pane has at most 34% of the rows. That gives about 17, 22
  and 12. It then steps `up` on the watch pane while that pane has
  over 37%. In 0046's risk test, `up` on the status pane moved its
  bottom border, and `down` on the watch pane moved the watch pane's
  bottom border. `up` on the watch pane was never tried. It moves the
  watch pane's top border (`notes/borders.md`), so the watch pane
  grows and the status pane shrinks. The loop goes on until the status
  pane cannot shrink and the step fails
- In a throwaway space, the user dragged the panes to the sizes they
  want (`notes/sizes.md`). The status pane got 5 rows, the watch pane
  16 and the shell 29. The left column got 78 columns. A step of 16 px moves a border one row
- `herdr-app commands` says `pane.resize` moves "the border of a pane
  ... like dragging the divider". It does not say which border, for a
  pane with one on each side
- `kobo status` prints its table at its natural width
  (`internal/factory/status.go`, `PrintStatus`). With two items in
  planning, the header is 87 characters and a row 144. The columns
  before LAST COMMIT take 74 of them. LAST COMMIT is `git log -1
  --format='%h %s'`, read for each item in `itemStatus`
- `factory.Status` lists each worktree on a branch apart from the main
  checkout (`workTrees`), wherever kobo runs
- `kobo watch` reads the run of the worktree it runs in
  (`factory.StateDir`, `factory.Watch`). It prints the run's lines of
  `run.log` from `Run.LogOffset`, then `The run ended: <result>`, and
  exits 0 when the pull request is open and 1 otherwise. Ctrl+c gives
  130. `factory.RunningItems` lists the worktrees whose run is going

## Requirements

### The rows of the left column

1. `resize_rows` moves each border of the left column from the pane at
   the end of the column that has only that border. The status pane
   moves the border between status and watch. The shell pane moves the
   border between watch and shell. It never resizes the watch pane
2. It steps by 16 px. It sizes the status pane first, to 5 rows. Then
   it steps the shell pane until the watch pane has 30% to 37% of the
   column's rows, and the shell has the rest. With 50 rows, the watch
   pane gets 15 to 18
3. After each step, `resize_rows` checks that the pane it stepped
   changed size the way it meant. After a step that moved the size the
   other way or not at all, the resize stops and warns. No more steps
   are sent
4. No step takes the watch or shell pane below 5 rows. When the column
   has too few rows for that, `resize_rows` stops and warns
5. `resize_cols` gives the left column at least 78 columns, and at most
   one step more, by steps on the status pane. The planner takes the
   rest. The left column never takes more than half of the columns.
   The 42% cap goes
6. The comment at the top of `scripts/worktree.sh` gives the sizes.
   So do the comments on `resize_rows` and `resize_cols`, which also
   say which pane moves each border

### The table of `kobo status`

7. The table has no LAST COMMIT column, and `kobo status` no longer
   reads each item's last commit. The other columns stay as they are
8. In a worktree other than the main checkout, `kobo status` and `kobo
   status --watch` list only that worktree's work item. The lines under
   the table are for it too. Any worktree on a branch is a work
   item, as `workTrees` counts them now
9. In the main checkout, they list every work item, as now

### `kobo watch` in the main checkout

10. In a work item's worktree, `kobo watch` works as now
11. In the main checkout, `kobo watch` follows the run of every work
    item, until ctrl+c, which exits 130:
    - It looks for running work items every poll, as `kobo watch` reads
      now, and starts to follow each run it finds, from the run's
      `LogOffset`. A run that starts after `kobo watch` did is followed
      too
    - Each line it prints starts with the work item's branch and `: `.
      With color, the rest of the line keeps the color `Paint` gives it
    - When a run it follows ends, it prints `<branch>: The run ended:
      <result>`, in green or red as now, and stops following it. When
      that work item runs again, it follows the new run
    - When nothing runs, it prints `Waiting for a work item to run.`
      once, at the start and again after each run that ends while no
      other runs
12. `kobo watch`'s usage text and `kobo status`'s say what each does in
    the main checkout and in a work item's worktree

### Docs

13. `HERDR.md` and the Kōbō page (`web/docs/architecture/kobo.md`) say
    what `kobo status` and `kobo watch` show in the main checkout and
    in a work item's worktree. The Kōbō page drops the last commit
    from what `kobo status` lists
14. A changelog fragment, `.changes/0048-kobo-pane-rows.md`, describes
    the fixed rows, the table without LAST COMMIT, and the two commands
    in the main checkout

## Out of Scope

- Spaces that exist now. Their user drags the panes, or makes the
  space again
- A layout that follows the window's size after the space is made
- Fitting the table to the terminal's width. Without LAST COMMIT it
  takes 78 columns with this branch, and more with a longer branch or
  the phase `pull request open`
- `kobo watch <branch>`, to follow one work item from the main checkout
- The colors of `kobo status`, which work

## Rejected Approaches

- **Stepping the watch pane, with the direction picked by trial.**
  Which border moves depends on Herdr, and only the end panes have one
  border each. Moving the end panes needs no guess
- **Cutting LAST COMMIT to the terminal's width.** At 76 columns the
  other columns take 74, so not even the hash fits. The user does not
  need the column
- **Each left pane a third of the rows.** In the demo space the user
  dragged the status pane to 5 rows: one item's table needs no more,
  and the shell gets the room
- **`kobo watch` in the main checkout exits when the runs it found
  end.** The user wants one pane that keeps following, and picks up
  runs that start later

## Risks

- **Which border `pane.resize` moves** (`borders.md`). A pane moves
  its border on the side the direction names, and an end pane moves
  its one border either way. `up` on the watch pane grew it and shrank
  the status pane, which is the bug. **Passed**: the status and shell
  panes move the two borders, as requirement 1 says
- **The sizes, and steps small enough to reach them** (`sizes.md`).
  The user dragged the panes to 5, 16 and 29 rows and 78 columns. A
  16 px step moves a border one row. **Passed**, and the plan changed.
  The status pane gets a fixed 5 rows and the watch pane about a
  third. The left column gets at least 78 columns

## Acceptance Criteria

- `go test ./scripts/...` covers `resize_rows` with a fake Herdr that
  moves borders as `notes/borders.md` shows. From 27, 12 and 12 rows,
  the status pane ends with 5 rows and the watch pane with 30% to 37%.
  From 91 and 91 columns, the left column ends with 78 to 83. The test also covers a step
  that moves the wrong way: the resize stops and warns
- `go test ./internal/factory/...` covers the table without LAST
  COMMIT, with and without colors, and `Status` from a work item's
  worktree and from the main checkout
- `go test ./internal/factory/...` or `./cmd/kobo/...` covers `kobo
  watch` in the main checkout. It covers two runs at once, each line
  with its branch, and a run found after the start. It also covers a
  run that ends and runs again, the waiting line, and ctrl+c giving
  130
- `bash -n scripts/worktree.sh` passes
- `make ci` passes
