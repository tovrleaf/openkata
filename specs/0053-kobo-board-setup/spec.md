---
status: Implementing
depth: Standard
---

# kobo board setup Makes the Board, and a New Card Is Never Lost

## Story

As the maintainer, I want one command that makes a GitHub Projects
board ready for kobo. Today the board's layout lives in my memory of a
day of clicking. It should be written down in code. The names of the
fields and the Status columns should live in one place in Go, next to
the sync that writes them.

I also want a card that kobo creates to get its fields every time.
Today a new card can be left without its Spec field. kobo then cannot
find it, and the next run makes a second card.

## Background

Checked on 2026-12-27, on branch `feature/0053-kobo-board-setup`.

### The board

The board was set up by hand on 2026-12-23:
<https://github.com/users/tovrleaf/projects/1>, made from GitHub's
Kanban template, linked to `tovrleaf/openkata`, private. Read with
the GraphQL API on 2026-12-27, it holds:

- Status (single select) has these options, in this order:

  | Option       | Color  | Description                               |
  |--------------|--------|-------------------------------------------|
  | Backlog      | GRAY   | Not started yet                           |
  | Planning     | BLUE   | kobo new ran; the spec is being written   |
  | Building     | YELLOW | Plan approved; apprentices are building   |
  | Verifying    | ORANGE | make ci, the verifier and the reviewer    |
  | Pull request | PURPLE | Waiting for review and merge              |
  | Done         | GREEN  | Merged                                    |
  | Failed       | RED    | Stopped; needs you                        |

- Depth (single select): Quick (GREEN), Standard (PURPLE), Deep (RED),
  with no descriptions. It is the template's Size, renamed
- Start date (date), Merged (date). Merged is the template's Target
  date, renamed
- Spec (number), Branch (text), Pull request (text), Tokens (number),
  Token cost (USD) (number), Models (text)
- The template's Priority and Estimate fields were deleted
- The views, in order:
  - Board: board layout, columns by Status, fields Title, Status,
    Depth, Spec, Tokens
  - Specs: table, grouped by Status, fields Title, Status, Depth,
    Start date, Merged, Spec, Branch, Pull request, Tokens, Token cost
    (USD), Models. It has no sort
  - Roadmap: roadmap layout
- The template's "Priority board" and "My items" views were deleted

### What the API can do

Read from the GraphQL schema on 2026-12-27:

- `createProjectV2Field` makes a field of type TEXT, NUMBER, DATE,
  SINGLE_SELECT, MULTI_SELECT or ITERATION. `updateProjectV2Field`
  renames a field and sets a single select's options.
  `deleteProjectV2Field` deletes one
- Setting a single select's options replaces the whole list. Each
  option in the input has a name, a color, a description and an
  optional `id`. Spec 0047 saw options get new IDs, which takes the
  Status off every card. That was before the input had `id`
- `createProjectV2View` and `updateProjectV2View` set a view's name,
  layout, filter and visible fields, nothing more. "Roadmap views do
  not support visible fields." `deleteProjectV2View` deletes a view
- A view's sort, grouping and column field can be read
  (`sortByFields`, `groupByFields`, `verticalGroupByFields`) but not
  set. A roadmap's date fields can be neither read nor set. A
  project's visibility (`public`) and its linked repositories can be
  read
- The `gh` login that syncs the cards already has the `project` scope

### The lost card

`kobo board add 0051` and `kobo board add 0049` each failed on
2026-12-27 with `kobo board: board: no item: PVTI_...`. `kobo number`
for this spec warned `board: no item: PVTI_lAHOAAKZgc4Bw520zhVfZl0`
and left two cards:

| Created  | Item ID            | Spec | Title                  |
|----------|--------------------|------|------------------------|
| 09:40:31 | `...zhVfZjw`       | none | 0053 · kobo-board-setup |
| 09:40:33 | `...zhVfZl0`       | 53   | 0053 · kobo-board-setup |

The code does this:

1. `TrySyncCard` (`internal/factory/card.go`) creates card A and saves
   its ID in the state folder's `card` file
2. `board.Sync` (`internal/board/board.go`) reads every item with
   `Items` and looks for A's ID. The new card is not in the list yet,
   so Sync fails with `ErrNoItem` before it writes any field
3. `TrySyncCard` retries once: it forgets the ID and calls
   `board.Find`, which matches only the Spec field. A has no Spec, so
   it creates card B. B is not in the list either, and the command
   warns
4. Later, `kobo status --watch` read B's ID from the `card` file and
   filled B in. A stayed without fields

`kobo board add` (`boardAdd` in `cmd/kobo/board.go`) calls `Create`
and then `board.Sync`, with no retry. Running it again finds no card
with the Spec and creates another one. That is how 0052 got a
duplicate card, which the user deleted.

## Requirements

### The layout in code

1. The board's layout lives in one Go value. It holds each field with
   its name, type and options, and each option's color and
   description. It holds each view with its name, layout and visible
   fields. The card sync takes
   the names of its fields and Status options from the same place
2. The layout is the board as the Background gives it, with these
   changes:
   - A new number field, Run time (minutes). Its description is
     "kobo's jobs, summed, without planning"
   - The Board view shows Run time (minutes) too, and so does the
     Specs view
   - A view's visible fields are a set. The API shows them in the
     project's field order and ignores the order it is given, so the
     layout holds no order

### kobo board setup

3. `kobo board setup` reads `factory.board` from `openkata.yaml`, as
   the sync does, and makes that project match the layout. It fails
   with a clear message when the setting is missing or the project
   does not exist. It does not create the project
4. It creates each field that is missing. It renames the template's
   Size to Depth and Target date to Merged when the wanted name is
   missing and the old one is there
5. A field that exists with the wrong type is an error that names the
   field and both types. Setup changes nothing else in that field
6. For a single select field, setup adds missing options and fixes the
   color, description and order of the wanted ones. It keeps the ID of
   each option that exists, so no card loses its value
7. It creates each view that is missing, and sets the layout and the
   visible fields of each wanted view that differ. It compares visible
   fields as a set, so the order of a view's fields never counts as a
   difference. A roadmap view gets no visible fields
8. Setup never deletes a field, an option or a view without asking.
   It lists what the layout does not hold, such as the template's
   Priority field or its "My items" view. It asks about each one on
   the terminal, one at a time. Only the answer `y` deletes. With no
   terminal it lists them and deletes nothing
9. `--dry-run` prints what setup would do and writes nothing
10. After the changes, setup prints each step only the web page can
    do, and leaves out a step the API shows is done:
    - sort Specs by Spec
    - group Specs by Status
    - set Board's column field to Status
    - set Roadmap's dates to Start date and Merged (always printed,
      since the API cannot read them)
    - make the project private, link the repository, and make it the
      default repository
11. Run twice in a row on a board it made, setup writes nothing the
    second time and says the board matches

### A new card gets its fields

12. A card kobo creates gets its fields from the ID that `Create`
    returned, without waiting for it to show in `Items`. The Spec
    field is written first, so a later field that fails cannot leave
    the card without it. A field the board does not have stays an
    error, and its message says to run `kobo board setup`
13. When a sync of a saved card ID fails with `ErrNoItem`, kobo looks
    for the card again with `board.Find`. If it finds one, it saves
    that ID and syncs it. Otherwise it looks at the age of the `card`
    file. Under 10 minutes, the card may not show yet: kobo warns,
    keeps the ID and creates nothing. At 10 minutes or more, the card
    was deleted. Then a new card is made, when kobo may create cards.
    The `card` file is written only when the ID changes. So its age is
    the age of the ID. Today every sync writes it
14. `board.Find` also matches a draft card that has no Spec field and
    whose title starts with the spec's number and ` · `. A card left
    without fields is then found and filled in, not duplicated
15. `kobo board add` never makes a second card for a spec, even when
    run again after a failure

### Run time

16. The card sync fills in Run time (minutes) from the work item's
    jobs, as it fills in Tokens. It is the sum of the jobs' seconds
    divided by 60, rounded to a whole number. `seconds` in `usage.json` and the
    TIME column of `kobo status` count the same sum. Jobs that ran at once
    each count, as their tokens do. It counts only kobo's run, not
    the planning session. It is left out when the work item has no job

### Control characters

17. kobo reads a board whose titles and bodies hold control
    characters (U+0000 to U+001F), as `gh project item-list` shows
    them. It writes none into a card's title or body, except the
    newline and the tab

### Docs

18. "The board" on the Kōbō page (`web/docs/architecture/kobo.md`)
    says the board's layout comes from `kobo board setup`. It gives
    the steps to set up a new board: make a project, set
    `factory.board`, run `kobo board setup` and do the web steps it
    prints. It says what Run time (minutes) counts
19. `kobo`'s usage lists `board setup`
20. A changelog fragment, `.changes/0053-kobo-board-setup.md`, gives
    the new command and the fixed card

## Out of Scope

- Creating the project. The user makes it on the web page and puts
  its number in `openkata.yaml`
- Sort, grouping, roadmap dates and visibility through the API, which
  cannot set them
- Run time on merged cards. Only 0047 (78), 0051 (4) and 0052 (15)
  have a `usage.json` on main. After the merge, once `kobo
  board setup` has made the field, the planner sets these three by
  hand, asking the user before each change. No code does it. The
  planner first runs `kobo board setup` on the real board, with the
  user's yes
- Cards of issues and pull requests. kobo makes only draft cards
- The planning session's time and tokens. Both would come from Claude
  Code's session logs on the host. Since 2026-12-27 the user fills in
  Tokens, Token cost (USD) and Models by hand, as host plus VM. The
  sync still writes the VM's figures over them. A Backlog card,
  "kobo counts the planning session: tokens and time", holds this

## Rejected Approaches

- **A shell script in `scripts/`.** The names would live in two
  places, the script and the Go sync
- **Retry the read with a backoff after `Create`.** It waits on a
  delay nobody has measured, and the writes do not need the read
- **Replace the Status options with new IDs and resync every card.**
  Every card would lose its Status until the sync runs again

## Risks

- **Option IDs survive** (`options.md`). `updateProjectV2Field` with
  each existing option's `id` keeps its ID, so a card keeps its Status
  when setup adds an option. **Passed**: with each `id`, the IDs and
  a card's Done stayed, and color and description changed in place.
  Without `id`s, every option got a new ID and the card lost its
  Status, as spec 0047 saw
- **Writes go through right after Create** (`create.md`).
  `updateProjectV2ItemFieldValue` works on a new item's ID before
  `Items` lists it, and a new item shows in `Items` within 10 minutes.
  **Passed** five times of five. No new card was listed right after
  `Create`, and every write to its ID worked. The list showed it 3 to
  5 s after `Create`. Not proved: the lag on a busy GitHub or a big
  board, which only requirement 13's 10 minutes depends on
- **Views can be set through the API on a user's project**
  (`views.md`). `createProjectV2View` and `updateProjectV2View` set
  the layout and the visible fields. **Passed with a change**: views
  were made, renamed and given a layout and fields, but the order of
  the fields given was ignored. A roadmap refused visible fields.
  Requirements 2 and 7 now treat visible fields as a set
- **A rename keeps the values** (`rename.md`). Renaming a single select
  field with `updateProjectV2Field` keeps each card's option.
  **Passed**: the field kept its ID, its options and the card's value
  under the new name

## Acceptance Criteria

- `go test ./internal/board/...` covers setup against the fake. The
  cases are an empty board, the Kanban template and a board that
  matches, which gets no write. Then a field of the wrong type, a
  missing option added with the other IDs kept, and nothing deleted
  without a yes
- `go test ./internal/factory/...` and `go test ./cmd/kobo/...` cover a
  new card whose ID is not in `Items` yet. It gets every field, with
  Spec first. A second run makes no new card. They cover a
  `0053 · ` draft with no Spec being found and filled in
- `go test ./internal/factory/...` covers Run time (minutes) from the
  jobs, and a title and body with no control character. It covers a
  deleted card made again only after 10 minutes
- `go test ./internal/board/...` reads a title and a body that hold
  control characters
- `go test ./cmd/kobo/...` covers `kobo board setup --dry-run`, the
  questions before a delete, and the printed web steps
- `make ci` passes
