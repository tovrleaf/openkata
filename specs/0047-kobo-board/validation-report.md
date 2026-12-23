# Validation: Spec Numbers from a Branch, and a Board That kobo Keeps

Checked against `specs/0047-kobo-board/spec.md`, the diff, the code in
`/work` and `/job/ci.md` (all checks ok). `go test` passed for
`./internal/board/...`, `./internal/factory/...`, `./internal/sandbox/...`,
`./internal/settings/...` and `./cmd/kobo/...`.

## Requirements Check

### Spec numbers

- [x] 1. `specs-index` holds `spec-numbers.txt`, has no shared history
  and has one line per number: verified by `numbersCommit` (a tree with
  one file, and no parent on the first commit) and `numberEntry.String`
  (`%04d %s %s`) in `internal/factory/number.go`, and `TestReserve`.
  Seeded lines differ in format (see Issues)
- [x] 2. Next number is highest plus one, built as a new commit on
  `origin/specs-index` and pushed as the app, with no checkout: verified
  by `ReserveNumber` (`hash-object`/`mktree`/`commit-tree`, push of
  `commit:refs/heads/specs-index`) and `cmd/kobo/number.go` (push via
  `app.Push`)
- [x] 3. A refused push after `specs-index` moved fetches and tries the
  next number, up to 5 times: verified by `ReserveNumber` (`numberTries
  = 5`, compares the remote tip with the parent), `TestReserveRace` and
  `TestReserveNumberRetries`
- [x] 4. A number is never reused, and no line is removed: verified by
  `ReserveNumber` (only appends) and `TestReserveDeletedBranch`
- [x] 5. The branch is renamed after the push, and the work branch is
  not pushed. A numbered branch keeps its number: verified by `Reserve`
  and `TestReserve` (origin has no work branch, and a second call keeps
  0005)
- [x] 6. A missing `specs-index` is created from the scan plus the new
  number: verified by `readNumbers` (calls `scanNumbers` when
  `ls-remote` is empty) and `TestReserve` (seeded 0004, then 0005)
- [x] 7. The branch scan is used only for seeding: verified by grep.
  `scanNumbers` is called only by `readNumbers` and by `NextNumber`,
  which no non-test code calls

### The board

- [x] 8. `factory.board` holds owner and number, and with none set kobo
  leaves boards alone: verified by `internal/settings/settings.go`
  (`Board()` returns `ErrNoBoard`), `boardClient` in
  `cmd/kobo/board_client.go`, `openkata.yaml:16` and
  `TestBoardClientUnset` / `TestSyncBoardWithoutBoardRunsNoGH`
- [x] 9. The board is used through `gh` on the host only: verified by
  `internal/board/gh.go` (`gh api graphql`) and by the callers, which
  are all in `cmd/kobo` (number, approve, run, status, new, board). No
  VM code imports `internal/board`
- [x] 10. One draft card for each work item, titled `NNNN · <title>` or
  `NNNN · <slug>`, found by its Spec field: verified by `WantedCard`,
  `TrySyncCard` (`board.Find`), `GH.Create`
  (`addProjectV2DraftIssue`), `TestSyncCardCreates` and
  `TestSyncCardWithoutSpecFolder`
- [x] 11. Status follows the phase table: verified by `cardStatus` in
  `internal/factory/card.go` and `TestSyncCardEachPhase`, which covers
  all 8 phases on a fake board
- [x] 12. Fields Spec, Branch, Depth, Start date (the day reserved),
  Pull request URL, Merged date, Tokens, Token cost (USD) and Models:
  verified by `WantedCard` and `reservedOn` in
  `internal/factory/card.go`, and `TestWantedCard`
- [x] 13. Only `kobo number` and `kobo board add` create a card.
  Approve, every `Run.Save` and status update it. A sync writes only
  differing fields, and a numbered item with no card gets the hint:
  verified by `syncBoard(…, true)` only in `cmd/kobo/number.go`,
  `TrySyncCard(…, true)` in `cmd/kobo/board.go`, `false` in approve,
  `run.OnSave` and `syncItems`, `board.Sync`, and the tests
  `TestSync`, `TestSyncCardCreates` (second sync writes 0) and
  `TestSyncCardNoCard`
- [x] 14. Status reads the Pull request cards, including those with no
  worktree, and moves merged cards to Done with the date and closed
  ones to Failed. `--watch` redraws every 10 s and syncs at most once a
  minute: verified by `SyncMerged`, `TestSyncMerged`, and
  `watchInterval` / `boardInterval` in `cmd/kobo/status.go`
- [x] 15. A withdrawn spec's card is archived on the next sync, and
  its fields are kept: verified by `WantedCard` (`Archived`, with Status
  left alone), `board.Sync` (archives and clears nothing) and
  `TestWantedCardStatuses`
- [x] 16. An unreachable board, a missing `gh` or a missing field is a
  warning: verified by `SyncCard` (each error becomes one warning line),
  `boardClient` (warns when `gh` is missing), `meta.field` (error that
  names the field), `TestSyncCardWarns`, `TestBoardClientNoGH`,
  `TestStatusSyncsBoardAndSurvivesFailure` and
  `TestSyncBoardWarnsWhenGHFails`

### Starting from a Backlog card

- [x] 17. `kobo new --card` matches Backlog titles, ignoring case. One
  match gives the idea and the slug, unless `--slug` is set. With none
  or several it lists them and stops: verified by `FindCards` and
  `CardIdea` in `internal/factory/workitem.go`, `pickCard` in
  `cmd/kobo/new.go`, `TestRunNewCard` and `TestRunNewCardNoMatch`
- [x] 18. The card ID is kept in the state folder, and `kobo number`
  fills that card and creates no other: verified by `KeepCard` (writes
  the `card` file) and `TrySyncCard` (uses the ID from the `card` file
  before it looks for or creates one)
- [x] 19. `--card` without `factory.board` stops with an error: verified
  by `pickCard` ("--card needs a board") and `TestRunNewCardNoBoard`

### Figures

- [x] 20. `ParseResult` reads `total_cost_usd` and the tokens and cost
  of each model, and `jobs.jsonl` keeps them: verified by
  `internal/sandbox/harness_claude.go`, `Job` in
  `internal/factory/state.go`, and `TestClaudeCodeParseResult` on
  `testdata/claude-p-result.json`, which is the same file as
  `specs/0038-kobo/notes/claude-p-result.json`
- [x] 21. `usage.json` covers every job and is written after the PR
  writer and before the push, then committed. A failed run commits it
  too. It holds the totals, the split by model and by role, and the two
  notes: verified by `ComputeUsage` / `CommitUsage` in
  `internal/factory/usage.go`, `PullRequest.BeforePush` in
  `internal/factory/pr.go`, `fail` in `cmd/kobo/run.go`,
  `TestPRBeforePush`, `TestCommitUsage` and `TestCommitUsageOnFailure`
- [x] 22. Tokens is the sum of four kinds, cost is rounded to cents,
  and Models gives whole-percent shares, largest first: verified by
  `UsageTokens.Sum`, `WantedCard` (`math.Round(cost*100)/100`),
  `ModelsText`, `TestModelsText` (`Opus 5.5 64% · Sonnet 5.5 36%`) and
  `TestWantedCardRoundsCost`

### History

- [x] 23. `kobo board add <NNNN>` adds one card: a work item's card
  when a worktree has the number, or else an old spec's. An old spec
  gets its Status from the frontmatter (Done/Implementing → Done, Draft
  → Backlog, Withdrawn → archived with the reason as body), its pull
  request from a `<type>/NNNN-*` branch or `--pr`, its Start date from
  the commit that added `spec.md`, and Shallow becomes Quick. It
  refuses a spec that has a card and a folder without `spec.md`:
  verified by `boardAdd` and `gitHistory` in `cmd/kobo/board.go`, and
  `TestBoardAddDone`, `TestBoardAddDraftIsBacklog`,
  `TestBoardAddWithdrawn`, `TestBoardAddRefuses` and
  `TestBoardAddWorktreeAdds`
- [x] 24. `--dry-run` prints the card and writes nothing: verified by
  `boardAdd` (returns before `Create`), `TestBoardAddDryRun` and
  `TestBoardAddWorktreeDryRun`. The acceptance run against the real
  0043 needs `gh` and the network, and was not run here

### Docs

- [x] 25. The Kōbō page explains the numbers branch, the board and the
  figures, and what they leave out. "The settings" section lists
  `factory.board`. `AGENTS.md` and `kobo-plan` say that `kobo number`
  pushes `specs-index`: verified by `web/docs/architecture/kobo.md:167-259`,
  `AGENTS.md:76,160-164` and `.agents/skills/kobo-plan/SKILL.md:42`

### Constraints

- [x] No new Go dependencies: `go.mod` and `go.sum` are not in the diff
- [x] No test writes to the real board: the tests use
  `boardtest.Fake` or a fake `gh` script on `PATH`
  (`internal/board/gh_test.go`, `cmd/kobo/board_client_test.go`)
- [x] kobo creates no fields, options or views. `GH.load` reads their
  IDs by name, and no mutation creates fields

## Out of Scope Verified

- Confirmed: no /stats page charts of `usage.json` were built (no
  changes under `web/` except docs)
- Confirmed: the planning session's tokens are not counted. Only the
  `jobs.jsonl` jobs are counted, and a note in `usage.json` says so
- Confirmed: no cards for work without a spec. Cards are created only
  for a numbered branch or a spec folder on main. `--card` reuses an
  existing Backlog card

## Issues Found

- Seeded lines of `spec-numbers.txt` do not have the format of req 1.
  They hold `-` for the date, and a spec folder instead of a branch
  when no branch has the number (`internal/factory/number.go:153-156`,
  checked in `TestReserve`: `0004 specs/0004-other -`). The spec gives
  no date or branch for numbers that existed before the file, so this
  is ambiguous rather than failed. `reservedOn` skips `-` and the card
  falls back to the date of `spec.md`
- `kobo status --watch` prints board warnings and the "run kobo board
  add" hint to stderr inside `read()`. `watchStatus` then clears the
  screen (`cmd/kobo/status.go:107`), so on a terminal the warnings of
  req 13 and 16 vanish at once
- `gitHistory.MergedPR` reads only the last 200 merged pull requests
  (`cmd/kobo/board.go:287`). An older spec past that limit gets no Pull
  request or Merged date unless `--pr` is given
- A failure in one field stops the rest of that sync, because
  `board.Sync` returns at the first error (`internal/board/board.go`).
  A board that lacks one field then gets none of the fields that come
  after it in map order. It is still only a warning, as req 16 asks

## Beyond the Spec

- `ModelsText` falls back to shares of tokens when no job has a cost:
  not checked. Suggest: accept
- `usage.json` notes "Eval jobs count in tokens but not in cost_usd",
  and the Kōbō page says the same: not checked. Suggest: add to the spec
- `WantedCard` leaves out Token cost and Models when the cost is 0:
  not checked. Suggest: accept
- `settings.Load` refuses an owner without a number, a number without
  an owner, and a negative number: not checked. Suggest: accept
- `gh` calls have a 20-second timeout and `GH_PROMPT_DISABLED=1`, and
  items are read 100 to a page: not checked. Suggest: accept
- A new card's body is `Spec folder: <dir>`: not checked. Suggest: add
  to the spec
- `TrySyncCard` takes an flock on `card.lock` in the state folder: not
  checked. Suggest: accept
- `kobo run` records the usage commit as the verified commit, on
  failure and before the push: not checked. Suggest: accept
- `Run.OnSave` hook and `PullRequest.BeforePush` hook: not checked.
  Suggest: accept
- `web/docs/architecture/kobo/number.svg`, `kobo/path.svg` and
  `web/docs/contributing/conventions.md` were updated, and a changelog
  fragment `.changes/0047-kobo-board.md` was added: not checked.
  Suggest: accept
- `specs/0047-kobo-board/usage.json`, `review-report.md` and
  `validation-report.md` from earlier rounds are committed: not
  checked. Suggest: accept

Result: all 25 requirements and the constraints pass, and `make ci` is
green. Four issues are noted, none of which breaks a requirement.
