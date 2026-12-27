# Tasks: kobo board setup Makes the Board, and a New Card Is Never Lost

Task 1 fixes the race in `internal/board`. Task 2 adds the generic
setup to `internal/board`, beside task 1. Task 3 writes kobo's layout,
and task 4 uses it and task 1's fix in the card sync. Task 5 adds
`kobo board setup` and fixes `kobo board add`. Task 6 updates the
docs.

## Tasks

### 1. A new card gets its fields in internal/board
- **Status**: Done
- **Goal**: `internal/board` can fill in a card it just created without
  reading the item list, and finds a card left without its Spec
- **Boundary**: `internal/board/board.go`,
  `internal/board/board_test.go`,
  `internal/board/boardtest/boardtest.go`, `internal/board/gh.go`
  (`field`, `Items`), `internal/board/gh_test.go`
- **Key files**: `specs/0053-kobo-board-setup/spec.md`,
  `specs/0053-kobo-board-setup/notes/create.md`
- **Depends**: None
- **Done when**:
  - A new function writes every field of a wanted card to an item
    that `Create` just returned, without calling `Items`. Its title
    and body are taken as set by `Create` (requirement 12)
  - It and `Sync` write the Spec field before every other field and
    before Status (requirement 12)
  - `Find` also matches a draft card with no Spec value whose title
    starts with the four-digit number and ` · `. A card with a Spec
    value wins over one matched by title. A linked card never matches
    by title (requirement 14)
  - The error for a field the board does not have says to run `kobo
    board setup` (requirement 12)
  - The fake board can hide a new item from `Items` for a set number
    of reads, as GitHub does for 3 to 5 s. With no setting it behaves
    as now
  - A test feeds `Items` a title and a body that hold `\u0001` and
    `\u001f`, escaped as GitHub's JSON sends them, and reads them
    (requirement 17)
- **Verify**: `go test ./internal/board/...`

### 2. Setup in internal/board
- **Status**: Done
- **Goal**: `internal/board` can read a project's fields, views and
  settings, compare them with a wanted layout, and apply the changes
- **Boundary**: `internal/board/setup.go` (new),
  `internal/board/setup_test.go` (new), `internal/board/gh_setup.go`
  (new), `internal/board/gh_setup_test.go` (new),
  `internal/board/boardtest/setup.go` (new)
- **Key files**: `internal/board/gh.go`,
  `specs/0053-kobo-board-setup/notes/options.md`,
  `specs/0053-kobo-board-setup/notes/views.md`,
  `specs/0053-kobo-board-setup/notes/rename.md`
- **Depends**: None
- **Done when**:
  - A layout type holds fields, views and the repository to link. A
    field has a name, a type, options with color and description, and
    an old name to rename from. A view has a name, a layout, visible
    fields, and the sort, grouping and column field to check. The type
    knows nothing of work items
  - An interface, with a `GH` implementation and a fake in
    `boardtest`, reads the project. It reads fields with option IDs,
    views with their visible fields, sort, grouping and column field,
    `public` and the linked repositories. It creates, renames and
    updates fields and
    views, and deletes a field, an option or a view. It never makes a
    project
  - A plan function compares the project with the layout and lists
    the changes. They are fields to create or rename, options to add
    or fix, views to create or update, and what to delete. A
    field of the wrong type is an error that names the field and both
    types (requirements 4 to 7)
  - Options are written with the `id` of each option that exists, so
    IDs stay (requirement 6). Visible fields are compared as a set.
    A roadmap view gets no visible fields (requirement 7)
  - Deletes are kept apart from the other changes, so the caller can
    ask about each one (requirement 8)
  - The plan gives the web steps that are not done. They are a sort,
    grouping or column field that differs, a public project and a
    repository that is not linked. A roadmap's dates and the default
    repository are always given (requirement 10)
  - Applying the plan to the fake makes a second plan empty
    (requirement 11)
  - Tests cover an empty project, the Kanban template and a project
    that matches. They cover a field of the wrong type, and an added
    option with the other IDs kept. The template's Status has Todo, In
    Progress and Done. Its fields are Size, Target date, Priority and
    Estimate. Its views are "Priority board" and "My items"
- **Verify**: `go test ./internal/board/...`

### 3. kobo's layout
- **Status**: Done
- **Goal**: The board's layout and the names the card sync writes live
  in one Go value
- **Boundary**: `internal/factory/layout.go` (new),
  `internal/factory/layout_test.go` (new)
- **Key files**: `internal/factory/card.go`,
  `specs/0053-kobo-board-setup/spec.md` (Background, requirements 1
  and 2)
- **Depends**: 2
- **Done when**:
  - A value of task 2's layout type gives the board as the spec's
    Background holds it. Run time (minutes) is added, as requirement 2 says, and
    shows in the Board and Specs views (requirements 1 and 2)
  - Status's options, their colors and descriptions, in order, and
    Depth's options with their colors and no descriptions, are those
    of the Background. Depth renames from Size and Merged from Target
    date (requirement 4)
  - Specs checks sort by Spec and grouping by Status. Board checks
    its column field, Status. Roadmap is a roadmap view
  - Constants or the layout give each field name and Status option
    name that the card sync writes. A test checks that every name in
    `cardStatus` and every field `WantedCard` can write is in the
    layout
- **Verify**: `go test ./internal/factory/...`

### 4. The card sync fills in a new card, and the run time
- **Status**: Done
- **Goal**: The card sync never leaves a new card without its fields,
  never makes a duplicate, and writes Run time (minutes)
- **Boundary**: `internal/factory/card.go`,
  `internal/factory/card_test.go`
- **Key files**: `internal/board/board.go`,
  `internal/factory/usage.go`, `internal/factory/layout.go`
- **Depends**: 1, 3
- **Done when**:
  - After `Create`, `TrySyncCard` fills in the card with task 1's
    function and never reads the list for it (requirement 12)
  - When a saved ID gets `ErrNoItem`, it looks again with `Find`. A
    match is saved and synced. With no match it creates a card only
    when the `card` file is 10 minutes old or more and it may create.
    Otherwise it warns and keeps the ID (requirement 13)
  - The `card` file is written only when the ID changes
    (requirement 13)
  - `WantedCard` sets Run time (minutes) to the sum of the jobs'
    seconds divided by 60, rounded to a whole number. With no job it
    leaves the field out
    (requirement 16)
  - `WantedCard` writes no control character into a title or a body
    but the newline and the tab (requirement 17)
  - Tests run with the fake hiding new items. A new card gets every
    field with Spec first and one `Create`. A second sync makes no
    card. A `0053 · ` draft with no Spec is found and filled in. A
    saved ID that is gone makes no card when the file is new, and one
    card when it is 10 minutes old. A sync that keeps the ID leaves the
    file's time alone
- **Verify**: `go test ./internal/factory/...`

### 5. kobo board setup, and kobo board add without duplicates
- **Status**: Done
- **Goal**: `kobo board setup` sets up the board from the layout, and
  `kobo board add` fills in the card it creates
- **Boundary**: `cmd/kobo/board.go`, `cmd/kobo/board_test.go`,
  `cmd/kobo/board_setup.go` (new), `cmd/kobo/board_setup_test.go`
  (new), `cmd/kobo/board_client.go`, `cmd/kobo/main.go` (usage)
- **Key files**: `internal/board/setup.go`,
  `internal/factory/layout.go`, `internal/settings/`
- **Depends**: 1, 2, 3, 4
- **Done when**:
  - `kobo board setup [--dry-run]` reads `factory.board` as the sync
    does, and fails with a clear message when it is missing or the
    project does not exist (requirement 3)
  - It applies the plan of task 2 for task 3's layout and the
    repository of the `origin` remote. It prints each change it makes
    (requirements 4 to 7)
  - It asks about each delete on the terminal, one at a time, and
    deletes only on `y`. With no terminal it lists them and deletes
    nothing (requirement 8)
  - `--dry-run` prints the plan and writes nothing (requirement 9)
  - After the changes, it prints the web steps that are not done.
    With nothing to do, it says the board matches (requirements 10
    and 11)
  - `kobo board add` fills in the card it creates with task 1's
    function. Run again after a failed fill, it finds the card by its
    title and does not create a second one (requirement 15)
  - `kobo`'s usage lists `board setup [--dry-run]` (requirement 19)
  - Tests use the fake board. Setup runs on the Kanban template with a
    "y", with an "n" and with no terminal. `--dry-run` writes nothing,
    and neither does a second run. `kobo board add` with the fake
    hiding new items
    gets every field, and a second run creates no card
- **Verify**: `go test ./cmd/kobo/...`

### 6. Docs
- **Status**: Done
- **Goal**: The Kōbō page says where the board's layout comes from and
  what Run time (minutes) counts, and a changelog fragment records the change
- **Boundary**: `web/docs/architecture/kobo.md` ("The board"),
  `.changes/0053-kobo-board-setup.md` (new)
- **Key files**: `cmd/kobo/board_setup.go`,
  `internal/factory/layout.go`
- **Depends**: 5
- **Done when**:
  - "The board" says the layout comes from `kobo board setup`. It
    gives the steps for a new board: make a project, set
    `factory.board`, run `kobo board setup` and do the web steps it
    prints (requirement 18)
  - It lists Run time (minutes) among the card's fields. It says the
    field sums the jobs' time, as TIME in `kobo status`, without
    planning (requirement 18)
  - The changelog fragment gives the new command, the Run time
    (minutes) field and the fixed card (requirement 20)
- **Verify**: `make ci ONLY=writing` or the `clear-writing` check on
  the changed files

## Progress Log

- 2026-12-27, task 1: feat(board): fill in a new card without reading the item list

- 2026-12-27, task 2: feat(board): plan and apply a project's layout

- 2026-12-27, task 3: feat(kobo): add the board layout as one Go value

- 2026-12-27, task 4: feat(kobo): fill in new cards and write run time

- 2026-12-27, task 5: feat(kobo): add board setup and fill cards from board add

- 2026-12-27, task 6: docs(kobo): document board setup and Run time
