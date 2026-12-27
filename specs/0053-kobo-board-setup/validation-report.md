# Validation: kobo board setup Makes the Board, and a New Card Is Never Lost

## Requirements Check

- [x] 1. The layout lives in one Go value that holds each field's name,
  type and options, each option's color and description, and each
  view's name, layout and visible fields. The card sync takes its field
  and Status names from it: verified by `BoardLayout` and the name
  constants in `internal/factory/layout.go:6-69`. `cardStatus`,
  `WantedCard` and `SyncMerged` (`internal/factory/card.go:44-243`) and
  `boardAdd` (`cmd/kobo/board.go:106,146,150`) now use the constants,
  as commit 2cc7608 says. `TestLayoutHoldsCardSyncNames` checks that
  every name the sync writes is in the layout. See Issues Found for the
  `"Spec"` and `"Status"` literals that remain in `internal/board`
- [x] 2. The layout is the Background's board, with Run time (minutes)
  added as a number field and shown in the Board and Specs views.
  Visible fields are a set: verified by `internal/factory/layout.go:28-69`,
  `sameSet` (`internal/board/setup.go`) and `TestLayoutViews`
- [x] 3. `kobo board setup` reads `factory.board`, fails with a clear
  message when the setting is missing or the project does not exist,
  and does not create the project: verified by
  `cmd/kobo/board_setup.go:46-50` ("factory.board is not set in
  openkata.yaml"), `readProject` in `internal/board/gh_setup.go`
  ("board: no project N for owner"). No mutation creates a project
- [x] 4. Creates missing fields and renames Size to Depth and Target
  date to Merged: verified by `PlanSetup` and `OldName`
  (`internal/board/setup.go`, `internal/factory/layout.go:41,46`) and
  `TestPlanKanbanTemplate`
- [x] 5. A field of the wrong type is an error that names the field and
  both types, and nothing else in it changes: verified by `PlanSetup`,
  which returns the error before it adds any change, and
  `TestPlanWrongType`
- [x] 6. Adds missing options and fixes color, description and order,
  and keeps each existing option's ID: verified by `planOptions` and
  `optionsInput` (which sends `id`), `TestPlanAddedOptionKeepsIDs` and
  `TestPlanFixesViewAndOptionOrder`
- [x] 7. Creates missing views and updates layout and visible fields,
  comparing the fields as a set. A roadmap gets no visible fields:
  verified by `planViews`, `GH.viewInput` (returns "" for a roadmap)
  and `TestPlanMatchingProjectWritesNothing`
- [x] 8. Never deletes without a `y` on the terminal, asks one at a
  time, and with no terminal lists the deletes and deletes nothing:
  verified by `cmd/kobo/board_setup.go` (the delete loop),
  `TestBoardSetupYes`, `TestBoardSetupNo` and `TestBoardSetupNoTerminal`
- [x] 9. `--dry-run` prints the plan and writes nothing: verified by
  `boardSetup` and `TestBoardSetupDryRun` (0 writes)
- [x] 10. Prints the web-only steps and leaves out the ones the API
  shows are done. The Roadmap dates step is always printed: verified by
  `planWeb` (`internal/board/setup.go`). The Roadmap view now has
  `Dates: []string{FieldStart, FieldMerged}`
  (`internal/factory/layout.go:67`), so the step prints with
  `BoardLayout`. Sort, group, column, visibility and repository link
  each print only when the project read differs
- [x] 11. A second run writes nothing and says the board matches:
  verified by `Plan.Empty`, which now ignores `Web`
  (`internal/board/setup.go`), and the "board matches" message in
  `boardSetup`. The second run in `TestBoardSetupYes` makes no write
  and prints no `Did:`. See Issues Found for the missing test of the
  message
- [x] 12. A new card gets its fields from the ID `Create` returned,
  without reading `Items`, with Spec first. A missing field's error
  says to run `kobo board setup`: verified by `board.Fill` and `write`
  (`internal/board/board.go:110-170`), `internal/board/gh.go:135`,
  `TestFill`, `TestGHMissingField` and
  `TestSyncCardNewCardFilledAtOnce` (`HideReads: 5`, one read)
- [x] 13. On `ErrNoItem`, kobo looks again with `Find`. If that finds
  nothing, it warns and keeps the ID while the card file is under 10
  minutes old. At 10 minutes or more it makes a new card when it may
  create, and otherwise prints the `kobo board add` hint. The card file
  is written only when the ID changes: verified by `TrySyncCard`
  (`internal/factory/card.go:121-212`), `TestSyncCardGoneID` and
  `TestSyncCardKeepsFileTime`
- [x] 14. `board.Find` matches a draft card with no Spec whose title
  starts with `NNNN · `: verified by `Find`
  (`internal/board/board.go:195-214`), `TestFindByTitle` and
  `TestSyncCardFindsDraft`
- [x] 15. `kobo board add` never makes a second card: verified by
  `boardAdd` (`cmd/kobo/board.go:104-175`), which refuses a card that
  has a Spec and syncs a title-matched draft, and by
  `TestBoardAddFindsCardByTitle` and `TestBoardAddFillsEveryField`
- [x] 16. Run time (minutes) is the jobs' seconds summed, divided by 60
  and rounded. It is the same sum as `seconds` in `usage.json` and the
  TIME column, and it is left out when there is no job: verified by
  `internal/factory/card.go:90-93`, `internal/factory/usage.go:84`,
  `internal/factory/status.go:177` and `TestWantedCardRunTimeAndControl`
  (100 s + 80 s gives 3)
- [x] 17. Reads titles and bodies that hold control characters, and
  writes none but the newline and the tab: verified by
  `TestGHItemsControlChars`, `stripControl`
  (`internal/factory/card.go:33-41`) on the title and the reason body,
  and `TestWantedCardRunTimeAndControl`
- [x] 18. The Kōbō page says the layout comes from `kobo board setup`,
  gives the four steps for a new board and says what Run time (minutes)
  counts: verified by the diff of `web/docs/architecture/kobo.md`. Its
  claims about the roadmap dates step and the "matches" message now
  hold
- [x] 19. `kobo`'s usage lists `board setup`: verified by
  `cmd/kobo/main.go:50-51` and the usage line in `runBoard`
- [x] 20. `.changes/0053-kobo-board-setup.md` gives the new command and
  the fixed card: verified by the file
- [x] Done when `make ci` passes: verified by `/job/ci.md`, where every
  check passed
- [x] Done when the Acceptance Criteria's tests exist: verified by the
  tests named above in `internal/board`, `internal/factory` and
  `cmd/kobo`. `go test ./internal/board/... ./internal/factory/...`
  passed here. `cmd/kobo` could not build in this VM because no module
  proxy was reachable, and the tests check of `make ci` covers it

## Out of Scope Verified

- Confirmed: no code creates a project
- Confirmed: sort, grouping, roadmap dates and visibility are not set
  through the API. They appear only as web steps
- Confirmed: no code sets Run time on merged cards
- Confirmed: no code handles issue or pull request cards. `Find` skips
  linked cards when it matches by title
- Confirmed: the planning session's time and tokens are not counted

## Issues Found

- `internal/board/board.go:120-149,197,206` and
  `internal/board/gh.go:215`: the board package still writes the names
  `"Spec"` and `"Status"` as literals, apart from
  `factory.FieldSpec` and `factory.FieldStatus`. The Spec-first write
  and `Find` depend on them. Renaming the field in `BoardLayout` alone
  would break both. Requirement 1 names only the card sync, which now
  uses the layout, so this is not marked failed
- `cmd/kobo/board_setup_test.go:100-109`: `TestBoardSetupMatches`
  checks "The board matches the layout." only with an empty
  `board.Layout{}`. No test checks the message on a second run with
  `BoardLayout`, or that the Roadmap dates step is printed with it.
  The code meets requirements 10 and 11, but no test guards either
  behavior

## Beyond the Spec

- `kobo board setup` takes the repository to link from the `origin`
  remote (`cmd/kobo/board_setup.go:52-56`, `repoOf`). That overrides
  `BoardLayout.Repo`, which stays hard-coded to `tovrleaf/openkata`:
  not checked. Suggest: accept, or add to the spec
- A new card that `TrySyncCard` or `boardAdd` creates now gets the
  withdrawn reason as its body at once (commit e87c7f5): not checked.
  Suggest: accept
- `boardtest.Fake.HideReads` and `boardtest.FakeSetup`
  (`internal/board/boardtest/`): test helpers, not checked. Suggest:
  accept
- The view layout holds `Sort`, `Group`, `Column` and `Dates` so that
  it can work out the web steps: not checked. Suggest: accept
- `Plan.Apply` in `internal/board/setup.go` is used only by tests: not
  checked. Suggest: accept or remove
- The Kōbō page says that `kobo board add`, run again, finds the card
  by its title: not checked. Suggest: accept

**Result: all 22 checks pass.** Round 1's four failures are fixed, and
`make ci` passes. Two issues remain and neither fails a requirement:
`internal/board` still has its own `"Spec"` and `"Status"` names, and
no test checks the "matches" message or the Roadmap dates step with
`BoardLayout`.
