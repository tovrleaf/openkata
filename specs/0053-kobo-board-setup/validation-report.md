# Validation: kobo board setup Makes the Board, and a New Card Is Never Lost

## Requirements Check

- [ ] 1. The layout lives in one Go value, and the card sync takes its
  field and Status names from it: FAILED: `BoardLayout` and the name
  constants exist in `internal/factory/layout.go:6-69`, but the card
  sync still writes its own string literals. Examples are
  `cardStatus` (`internal/factory/card.go:44-53`), `"Branch"`,
  `"Spec"`, `"Depth"`, `"Start date"`, `"Pull request"`, `"Merged"`,
  `"Tokens"`, `"Token cost (USD)"` and `"Models"`
  (`internal/factory/card.go:69-97`), and `SyncMerged`
  (`internal/factory/card.go:239-256`). Only `FieldRunTime` comes from
  the layout. Commit 590883c says "card.go still uses string
  literals", and no later commit changes that. `boardAdd` also uses
  literals (`cmd/kobo/board.go:106,146`)
- [x] 2. The layout is the Background's board, with Run time
  (minutes) added to the fields and to the Board and Specs views, and
  visible fields held as a set: verified by
  `internal/factory/layout.go:28-69` and `sameSet` in
  `internal/board/setup.go`
- [x] 3. `kobo board setup` reads `factory.board`, fails clearly when
  the setting is missing or the project does not exist, and does not
  create the project: verified by `cmd/kobo/board_setup.go:46-50`,
  `readProject` (`internal/board/gh_setup.go`, "board: no project N for
  owner"), and no project-creating mutation anywhere
- [x] 4. Creates missing fields and renames Size to Depth and Target
  date to Merged: verified by `PlanSetup`
  (`internal/board/setup.go`, `OldName`) and `TestPlanKanbanTemplate`
- [x] 5. A field with the wrong type is an error that names the field
  and both types, and nothing in it changes: verified by
  `internal/board/setup.go` (the type check returns before any change)
  and `TestPlanWrongType`
- [x] 6. Adds missing options, fixes color, description and order, and
  keeps existing option IDs: verified by `planOptions`, `optionsInput`
  (passes `id`) and `TestPlanAddedOptionKeepsIDs`,
  `TestPlanFixesViewAndOptionOrder`
- [x] 7. Creates missing views, updates layout and visible fields
  compared as a set, and gives a roadmap no visible fields: verified by
  `planViews`, `GH.viewInput` (`internal/board/gh_setup.go`) and
  `TestPlanMatchingProjectWritesNothing`
- [x] 8. Never deletes without a `y` on the terminal, one question at a
  time, and lists the deletes when there is no terminal: verified by
  `cmd/kobo/board_setup.go:111-127` and `TestBoardSetupYes`,
  `TestBoardSetupNo`, `TestBoardSetupNoTerminal`
- [x] 9. `--dry-run` prints the plan and writes nothing: verified by
  `cmd/kobo/board_setup.go:90-101` and `TestBoardSetupDryRun`
- [ ] 10. Setup prints the web-only steps, and always prints the step
  that sets Roadmap's dates to Start date and Merged: FAILED: `planWeb`
  prints the dates step only when `ViewSpec.Dates` is set
  (`internal/board/setup.go:330`). The Roadmap view in `BoardLayout`
  has no `Dates` (`internal/factory/layout.go:67`), so
  `kobo board setup` never prints the step. `TestPlanWebSteps` passes
  only because its own `testLayout` sets `Dates`
  (`internal/board/setup_test.go:30`). The docs promise this step
  too (`web/docs/architecture/kobo.md`, "such as the roadmap's dates")
- [ ] 11. A second run writes nothing and says the board matches:
  FAILED: no write happens on the second run (`TestBoardSetupYes`).
  But "The board matches the layout." is printed only when
  `plan.Web` is empty too (`cmd/kobo/board_setup.go:98,135`). With
  `BoardLayout`, `planWeb` always adds "make <repo> the default
  repository" whenever the repository is known
  (`internal/board/setup.go:345`), so a real board never gets the
  message. `TestBoardSetupMatches` checks the message only with an
  empty `board.Layout{}`
- [x] 12. A new card gets its fields from Create's ID without reading
  `Items`, Spec first, and a missing field's error names
  `kobo board setup`: verified by `board.Fill` and `write`
  (`internal/board/board.go`), `internal/board/gh.go:135`, `TestFill`,
  `TestGHMissingField`, `TestSyncCardNewCardFilledAtOnce`
- [x] 13. On `ErrNoItem`, find again, otherwise warn under 10 minutes,
  and make a new card at 10 minutes or more when allowed. The card file
  is written only when the ID changes: verified by
  `internal/factory/card.go:145-209`, `TestSyncCardGoneID`,
  `TestSyncCardKeepsFileTime`
- [x] 14. `board.Find` matches a draft with no Spec whose title starts
  with `NNNN · `: verified by `internal/board/board.go` `Find`,
  `TestFindByTitle`, `TestSyncCardFindsDraft`
- [x] 15. `kobo board add` never makes a second card: verified by
  `cmd/kobo/board.go:100-169`, `TestBoardAddFindsCardByTitle`,
  `TestBoardAddFillsEveryField`
- [x] 16. Run time (minutes) is round(sum of job seconds / 60), the
  same sum as `usage.json` and the TIME column, and is left out with no
  job: verified by `internal/factory/card.go:90-92`,
  `internal/factory/usage.go:84`, `internal/factory/status.go:177`,
  `TestWantedCardRunTimeAndControl`
- [x] 17. Reads titles and bodies with control characters, and writes
  none but newline and tab: verified by `stripControl`
  (`internal/factory/card.go:33-41`), `TestGHItemsControlChars`,
  `TestWantedCardRunTimeAndControl`
- [x] 18. The Kōbō page documents `kobo board setup`, the steps for a
  new board, and what Run time counts: verified by the diff of
  `web/docs/architecture/kobo.md`. Its claims that setup prints the
  roadmap dates and says when the board matches do not hold (see 10
  and 11)
- [x] 19. `kobo`'s usage lists `board setup`: verified by
  `cmd/kobo/main.go:50-51`
- [x] 20. Changelog fragment `.changes/0053-kobo-board-setup.md` gives
  the new command and the fixed card: verified by the file
- [ ] Done when `make ci` passes: FAILED: `/job/ci.md` shows the tests
  check failing. `TestLayoutHoldsCardSyncNames` fails at
  `internal/factory/layout_test.go:110-111`: it expects 9 fields, but
  `WantedCard` now writes 10, Run time included. Commit 621fd54 says
  so ("Not done ... must count 10"), and no later commit fixes it
- [x] Done when the Acceptance Criteria's test cases exist in
  `internal/board`, `internal/factory` and `cmd/kobo`: verified by the
  tests named above. The setup tests in `internal/board/setup_test.go`
  use a test layout, not `BoardLayout` (see 10)

## Out of Scope Verified

- Confirmed: no code creates a project
- Confirmed: sort, grouping, roadmap dates and visibility are not set
  through the API. They show up only as web steps
- Confirmed: no code sets Run time on merged cards
- Confirmed: no handling of issue or pull request cards was added.
  `Find` skips linked cards when it matches by title
- Confirmed: the planning session's time and tokens are not counted

## Issues Found

- `internal/factory/layout_test.go:110`: `TestLayoutHoldsCardSyncNames`
  fails, so `make ci` fails
- `internal/factory/layout.go:67`: the Roadmap view has no `Dates`, so
  the roadmap dates web step is never printed
- `cmd/kobo/board_setup.go:98,135` together with
  `internal/board/setup.go:345`: "The board matches the layout." never
  prints for a real board, because a web step for the default
  repository is always printed
- `internal/factory/card.go:44-97,239-256`: the card sync still uses its
  own literal field and Status names, not the layout's

## Beyond the Spec

- `kobo board setup` takes the repository to link from the `origin`
  remote (`cmd/kobo/board_setup.go:52-56`, `repoOf`), which overrides
  `BoardLayout.Repo`: not checked. Suggest: accept or add to the spec
- `boardtest.Fake.HideReads` and the new `boardtest.FakeSetup`
  (`internal/board/boardtest/`): test helpers, not checked. Suggest:
  accept
- The view layout holds `Sort`, `Group` and `Column` so it can check
  web steps: not checked. Suggest: accept
- `web/docs/architecture/kobo.md` now says `kobo board add` run again
  finds the card by its title: not checked. Suggest: accept

**Result: 4 failures out of 22 checks.** `make ci` fails on a stale
test, the Roadmap dates step is missing, the "board matches" message
never prints for a real board, and the card sync still has its own copy
of the names.
