# Tasks: A Work Item's Panes Show Its Own Status, at Sizes That Fit

Task 1 fixes the sizes of the left column. Task 2 drops LAST COMMIT and
lists only the worktree's own item. It also adds the check for the
main checkout, which task 3 uses for `kobo watch`. Task 1 runs beside tasks 2
and 3. Task 4 updates the docs.

## Tasks

### 1. Size the left column from the end panes
- **Status**: Done
- **Goal**: The left column gets at least 78 columns. Its panes get 5
  rows, about a third and the rest. Only the status and shell panes
  move borders
- **Boundary**: `scripts/worktree.sh` (the resize functions and the
  top comment), `scripts/scripts_test.go`
- **Key files**: `specs/0048-kobo-pane-rows/notes/borders.md`,
  `specs/0048-kobo-pane-rows/notes/sizes.md`,
  `specs/0046-kobo-panes/notes/layout.md`
- **Depends**: None
- **Done when**:
  - `step` takes the px to send. `resize_rows` steps by 16 px
    (requirement 2)
  - `resize_rows` steps `up` or `down` on the status pane until it has
    5 rows. Then it steps the shell pane until the watch pane has 30%
    to 37% of the column's rows. It never resizes the watch pane
    (requirements 1 and 2)
  - After each step it checks that the stepped pane grew or shrank as
    meant. When a step moved the other way or not at all,
    `resize_rows` fails and sends no more steps. `open_space` then
    warns `could not size the rows` (requirement 3)
  - No step takes the watch or shell pane below 5 rows. When the column
    has too few rows for that, `resize_rows` fails (requirement 4)
  - `resize_cols` steps `left` or `right` on the status pane until the
    left column has at least 78 columns and at most one step more. It
    never gives the left column more than half of the columns, and the
    42% cap goes (requirement 5)
  - The comment at the top and the ones on `resize_rows` and
    `resize_cols` give the sizes and say which pane moves each border
    (requirement 6). The status pane moves the upper one, and the shell
    pane the lower one
  - A test runs `worktree.sh open` with a fake `herdr-app` and `hc`.
    They keep the sizes of the terminals in a file, and move borders
    as `notes/borders.md` shows. An end pane moves its one border. The
    watch pane moves the border on the side the direction names. A
    16 px step moves one row, and a 40 px step 5 columns. The panes
    start with 27, 12 and 12 rows, and 91 and 91 columns. The status
    pane ends with 5 rows and the watch pane with 30% to 37%. The left
    column ends with 78 to 83 columns. No `pane.resize` names the watch pane
  - A second test has a fake whose steps move the wrong way. The
    resize stops after that step, and the script warns and exits 0
  - `TestWorktreeOpenFourPanes` still passes
- **Verify**: `go test ./scripts/...` and `bash -n scripts/worktree.sh`

### 2. kobo status without LAST COMMIT, and only its own item
- **Status**: Done
- **Goal**: The table has no LAST COMMIT column, and in a worktree
  other than the main checkout it lists only that worktree's item
- **Boundary**: `internal/factory/status.go`,
  `internal/factory/status_test.go`, `internal/factory/state_test.go`,
  `internal/factory/workitem.go`, `internal/factory/workitem_test.go`,
  `cmd/kobo/status.go`, `cmd/kobo/status_test.go`
- **Key files**: `internal/factory/watch.go`
- **Depends**: None
- **Done when**:
  - `ItemStatus` has no `LastCommit`, `itemStatus` runs no `git log`,
    and `PrintStatus` prints the table without LAST COMMIT, with and
    without colors. Without colors, the other columns are as now
    (requirement 7)
  - A function in `workitem.go`, such as `MainCheckout(dir string)
    (bool, error)`, says whether dir is in the main checkout: the
    first worktree `git worktree list` gives
  - `Status(dir, gh)` lists every item from the main checkout, and only
    the item whose folder is dir's worktree from any other worktree
    (requirements 8 and 9)
  - `kobo status`'s usage text says what it lists in the main checkout
    and in a work item's worktree. It no longer names the last commit
    (requirement 12)
  - Tests cover `Status` from the main checkout with two work items.
    They also cover it from one of their worktrees, where it lists only
    its own item.
    They cover the table without LAST COMMIT, with and without colors
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 3. kobo watch follows every run from the main checkout
- **Status**: Done
- **Goal**: In the main checkout, `kobo watch` follows the run of
  every work item, until ctrl+c
- **Boundary**: `internal/factory/watch.go`,
  `internal/factory/watch_test.go`, `cmd/kobo/watch.go`,
  `cmd/kobo/watch_test.go`
- **Key files**: `internal/factory/status.go` (`RunningItems`,
  `workTrees`), `internal/factory/state.go` (`Running`, `LoadRun`)
- **Depends**: 2
- **Done when**:
  - In a work item's worktree, `kobo watch` works as now (requirement
    10)
  - In the main checkout, `kobo watch` runs a new function, such as
    `factory.WatchAll(ctx, dir, out, color, poll)`. Each poll it finds
    the running work items and follows each new run from its
    `LogOffset`, including runs that start after it did (requirement
    11)
  - Each line it prints is `<branch>: <line>`, and with color the line
    keeps the color `Paint` gives it
  - When a run it follows ends, it prints `<branch>: The run ended:
    <result>`, green or red as `Watch` does, and stops following it.
    When the item runs again, it follows the new run
  - It prints `Waiting for a work item to run.` at the start when
    nothing runs, and again after a run ends while no other runs
  - When ctx ends, it returns 130
  - `kobo watch`'s usage text says what it does in the main checkout
    and in a work item's worktree (requirement 12)
  - Tests cover two runs followed at once, each line with its branch,
    and a run found after the start. They cover a run that ends and
    runs again, the waiting line, and ctx ending with 130. They hold a run's lock as
    the tests of `Watch` do
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 4. Docs and changelog fragment
- **Status**: Done
- **Goal**: The docs say what `kobo status` and `kobo watch` show in
  the main checkout and in a work item's worktree
- **Boundary**: `HERDR.md`, `web/docs/architecture/kobo.md`,
  `.changes/0048-kobo-pane-rows.md` (new)
- **Key files**: `specs/0048-kobo-pane-rows/spec.md`
- **Depends**: 1, 2, 3
- **Done when**:
  - `HERDR.md` and the Kōbō page say what the two commands show in
    each place (requirement 13). In a work item's worktree, `kobo
    status` lists only that item and `kobo watch` follows its run. In
    the main checkout, `kobo status` lists every item and `kobo watch`
    follows every run until ctrl+c
  - The Kōbō page no longer says `kobo status` lists the last commit
  - `.changes/0048-kobo-pane-rows.md` describes the rows of the left
    column, the table without LAST COMMIT, and the two commands in the
    main checkout (requirement 14)
  - The clear-writing check passes on the changed lines
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed HEAD HERDR.md web/docs/architecture/kobo.md
  .changes/0048-kobo-pane-rows.md`

### 5. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0048-kobo-pane-rows/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0048-kobo-pane-rows/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-23, task 2: feat(kobo): drop LAST COMMIT and list only the worktree's item

- 2026-12-23, task 3: feat(kobo): follow every run with kobo watch in the main checkout

- 2026-12-23, task 1: fix(worktree): size the left column from the end panes

- 2026-12-23, task 4: docs(kobo): describe the pane rows and the two commands per checkout

- 2026-12-23, task 5: fix(kobo): keep the left column under half and fix two lines

- 2026-12-23, task 6: docs(kobo): say why four review suggestions stay open
