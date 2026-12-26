# Tasks: kobo status Fits a Work Item's Pane, and the Rows Get Sized

Task 1 adds the worktree's table and the title to `internal/factory`.
Task 2 uses them in `kobo status` and moves the board lines after the
table. Task 3 fixes the resize and its warnings, beside tasks 1 and 2.
Task 4 updates the docs.

## Tasks

### 1. The worktree's table and the title
- **Status**: Done
- **Goal**: `internal/factory` can print one work item's table without
  BRANCH and PULL REQUEST, and gives the title of each view
- **Boundary**: `internal/factory/status.go`,
  `internal/factory/status_test.go`
- **Key files**: `specs/0052-kobo-status-views/spec.md`
- **Depends**: None
- **Done when**:
  - A new function prints one item's table with the columns PHASE,
    JOBS, TIME and TOKENS IN/OUT. Its stopped and problem lines follow,
    as in `PrintStatus` (requirement 3)
  - With color, its header is bold and its phase has `phaseCode`'s
    color. Each column keeps its color when columns are left out: no
    color depends on a column's number alone (requirements 3 and 4)
  - `PrintStatus` keeps its signature, every column and its colors
    (requirement 4)
  - A new function gives the title from the view, the branch and the
    time. The main checkout gets `kobo status · 15:04:05`. A work item
    gets `kobo status · <branch> · 15:04:05`. The branch loses
    everything up to and with its first slash, and a branch with no
    slash shows whole. The parts are joined by a space, U+00B7 and a
    space (requirements 1 and 2)
  - Tests cover the worktree's table with and without color, and with
    the phase `pull request open`. They cover the title in both views,
    for a branch with a slash and one without
- **Verify**: `go test ./internal/factory/...`

### 2. kobo status prints the title and the view, with board lines last
- **Status**: Done
- **Goal**: `kobo status` and `kobo status --watch` print the title,
  the table of their view, then the board lines, and a round of
  `--watch` fits a 5-row pane
- **Boundary**: `cmd/kobo/status.go`, `cmd/kobo/status_test.go`
- **Key files**: `internal/factory/status.go`, `cmd/kobo/watch.go`
  (how it calls `factory.MainCheckout`),
  `cmd/kobo/board_client.go`, `internal/factory/card.go` (`SyncCard`)
- **Depends**: 1
- **Done when**:
  - Both forms print the title first, from task 1's function. The
    main checkout gets the main title. A work item's worktree with one
    item gets the item's branch. A worktree with no item gets the main
    title (requirement 1)
  - In a work item's worktree, both forms print task 1's table. In the
    main checkout, they print `PrintStatus`'s table (requirements 3
    and 4)
  - The board sync writes into a buffer, not to stderr. Its lines come
    after the table and the lines under it, in both forms and both
    views (requirement 5)
  - `--watch` keeps the last sync's lines and prints them after the
    table every round, until the next sync replaces them. A sync that
    writes nothing clears them (requirement 6)
  - A round of `--watch` ends with no newline after its last line.
    Plain `kobo status` ends its last line with a newline
    (requirement 7)
  - The usage text says that the title gives the branch in a work
    item's worktree, which has no BRANCH or PULL REQUEST column
  - Tests cover the title of each form in each view, with ` · ` and no
    `at`. They cover board lines after the table, kept from one round
    to the next, and a round of `--watch` that ends with no newline
- **Verify**: `go test ./cmd/kobo/...`

### 3. The resize goes on past a step that changes nothing, and warns the planner
- **Status**: Done
- **Goal**: `worktree.sh open` sizes the rows on real Herdr, and a
  warning reaches the planner pane with the sizes
- **Boundary**: `scripts/worktree.sh` (`step`, `resize_cols`,
  `resize_rows`, `open_space` and the top comment),
  `scripts/scripts_test.go`
- **Key files**: `specs/0052-kobo-status-views/notes/rows.md`,
  `specs/0052-kobo-status-views/notes/resize.md`,
  `specs/0052-kobo-status-views/notes/send.md`
- **Depends**: None
- **Done when**:
  - `step` gives three results. The size moved the way it meant. The
    size stayed the same for 1 s. Or the size moved the other way, or
    a call failed (requirements 8 and 9)
  - `resize_rows` and `resize_cols` go on after a step that left the
    size the same. Three such steps in a row stop them, and so does one
    step that moved the size the other way (requirements 8 and 9)
  - Each resize warning gives the sizes the panes were left at and
    says to drag the borders. The rows' warning gives the rows of
    status, watch and shell. The columns' warning gives the columns of
    the left column and the planner (requirement 11)
  - `open_space` types each warning it prints into the planner's
    terminal with `hc send`, and still prints it. A failed `hc send`
    does not stop the script (requirement 12)
  - The fake Herdr of `openSized` keeps each border's place in pixels.
    It gives a pane its height in pixels divided by 17, and its width
    in pixels divided by 8, both rounded down. From 27, 12 and 12 rows,
    some 16 px steps change no row count (requirement 10)
  - `TestWorktreeOpenSizes` passes with that fake, with no warning. The
    status pane ends with 5 rows and the watch pane with 30% to 37%.
    The left column ends with 78 to 83 columns
  - A fake where steps never move warns for the columns and the rows,
    after three steps each. The test checks the sizes in each warning,
    and that `hc send` typed both into the planner's terminal, `t2`
  - A fake where steps move the wrong way still stops after one step
    for the columns and one for the rows
  - The comments at the top and on `step` and `resize_rows` say that a
    step can leave a pane's size the same. They say when the resize
    stops (requirement 13)
- **Verify**: `bash -n scripts/worktree.sh && go test ./scripts/...`

### 4. The docs and the changelog fragment
- **Status**: Done
- **Goal**: The docs give the title and the columns of each view, and
  where a resize warning goes
- **Boundary**: `HERDR.md`, `web/docs/architecture/kobo.md`,
  `.changes/0052-kobo-status-views.md` (new)
- **Key files**: `cmd/kobo/status.go`, `scripts/worktree.sh`
- **Depends**: 1, 2, 3
- **Done when**:
  - `HERDR.md` and the Kōbō page give the title of each view, with
    ` · `. They say that in a work item's worktree the table has PHASE,
    JOBS, TIME and TOKENS IN/OUT. Board lines come after the table
    (requirement 13)
  - The Kōbō page's table of commands no longer says that `kobo
    status` shows the pull request in a work item's worktree
  - `HERDR.md` says that `worktree.sh` types a resize warning into the
    planner pane, and that the planner tells the user (requirement 13)
  - The fragment describes the title, the worktree's table and the
    board lines after the table. It also describes the fixed rows and
    the warnings in the planner pane (requirement 14)
- **Verify**: `make ci ONLY=writing,fragments`

### 5. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0052-kobo-status-views/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 6. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0052-kobo-status-views/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-26, task 1: feat(factory): add the worktree's status table and the title

- 2026-12-26, task 3: fix(scripts): resize past a step that changes nothing

- 2026-12-26, task 2: feat(kobo): print the title and the view in kobo status

- 2026-12-26, task 4: docs(kobo): describe the status views and the resize warnings

- 2026-12-26, task 5: fix(kobo): test kept board lines and list main columns in HERDR.md

- 2026-12-26, task 6: test(kobo): cover the worktree view of kobo status
