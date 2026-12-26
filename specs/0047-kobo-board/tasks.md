# Tasks: Spec Numbers from a Branch, and a Board That kobo Keeps

No task writes to the real board or pushes to `origin`. Tests use a
fake board `Client`, a fake `gh` on `PATH` and local bare repositories.

### 1. Reserve numbers on `specs-index`
- **Status**: Done
- **Goal**: `kobo number` reserves a number by pushing a line to
  `spec-numbers.txt` on `specs-index`, and no longer pushes the work
  branch
- **Boundary**: `internal/factory/number.go` and its test,
  `cmd/kobo/number.go` (the usage text only) and its test
- **Key files**: `specs/0047-kobo-board/design.md` (the numbers
  branch), `specs/0047-kobo-board/notes/reserve.md`,
  `specs/0047-kobo-board/notes/reserve.sh`
- **Depends**: None
- **Done when**: `ReserveNumber` builds the commit with
  `hash-object`, `mktree` and `commit-tree`, never touches the
  worktree, and pushes it without force or lease. A rejected push
  whose remote branch moved retries with the next number, up to 5
  times. A missing `specs-index` is seeded from the `NextNumber` scan,
  each number with its branch or else its spec folder, and the date
  `-`. A line that does not parse is an error naming it. `Reserve`
  renames the branch only after the push, and pushes nothing else.
  Tests on local bare repositories cover the first run and two clones
  racing for one number. A deleted branch's number stays taken.
  A failed push leaves the branch name as it was
- **Verify**: `go test ./internal/factory/ -run 'Number|Reserve' ./cmd/kobo/ -run Number`

### 2. Read the cost and the models from `claude -p`
- **Status**: Done
- **Goal**: Each job records its cost at list price and its tokens and
  cost for each model
- **Boundary**: `internal/sandbox/harness.go`,
  `internal/sandbox/harness_claude.go`, `internal/sandbox/harness_test.go`,
  `internal/factory/state.go` (`Job`) and `internal/factory/state_test.go`,
  `internal/factory/vm.go` (where a job is logged) and
  `internal/factory/vm_test.go`
- **Key files**: `specs/0038-kobo/notes/claude-p-result.json`
- **Depends**: None
- **Done when**: `AgentResult` has `Cost` and `Models`, where
  `ModelUsage` holds `Tokens` and `Cost`. `ParseResult` reads
  `total_cost_usd` and `modelUsage` from the result in
  `claude-p-result.json`: cost 0.00130173, and one model,
  `claude-haiku-5-5`, with its four kinds of tokens. `Job` writes
  `cost_usd` and `models`, omitted when empty, and a line without them
  still reads
- **Verify**: `go test ./internal/sandbox/ -run 'Parse|Result' ./internal/factory/ -run 'Job|VM'`

### 3. Compute the usage and write `usage.json`
- **Status**: Done
- **Goal**: The figures of every job of a work item, as a file and as
  the text of the card's fields
- **Boundary**: `internal/factory/usage.go` (new) and its test
- **Key files**: `specs/0047-kobo-board/design.md` (Figures)
- **Depends**: 2
- **Done when**: `Usage` totals jobs, seconds, the four kinds of
  tokens and the cost, and splits them by model and by role. The JSON
  has the shape the design shows, with its three notes. `ModelsText` gives `Opus 5.5 64% · Sonnet 5.5 36%` for a 64 to 36
  split of cost. It drops `claude-` and an 8-digit date suffix. With
  no cost, it splits by tokens. `CommitUsage` writes the file, commits only
  `specs/NNNN-slug/usage.json` with the subject
  `chore(specs): record the usage of NNNN`, and makes no commit when
  the file did not change
- **Verify**: `go test ./internal/factory/ -run Usage && m="$(mktemp)" && printf 'chore(specs): record the usage of 0047\n' > "$m" && make commit-check MSG="$m"`

### 4. The board client
- **Status**: Done
- **Goal**: A package that reads a GitHub Projects board and makes one
  card match what it should hold, with as few calls as it can
- **Boundary**: `internal/board/` (new)
- **Key files**: `specs/0047-kobo-board/design.md` (the board),
  `specs/0047-kobo-board/notes/card.md`,
  `specs/0047-kobo-board/notes/board-access.md`
- **Depends**: None
- **Done when**: `Card`, `Value`, `Item`, the `Client` interface,
  `Sync` and `Find` exist as the design says. `GH` reads the project, field and option IDs by name once. It pages
  through items 100 at a time. Each `gh` call has a 20-second timeout,
  `GH_PROMPT_DISABLED=1` and no stdin. A missing field or option is an
  error naming it. `Sync` writes only what differs, never clears a
  field that `want` leaves out, and leaves the body alone when
  `want.Body` is nil. A fake `Client` for other packages' tests is in
  `internal/board/boardtest`. `GH` is tested against a fake `gh`
  script that checks each query and prints canned JSON shaped like the
  answers in `notes/card.md`
- **Verify**: `go test ./internal/board/...`

### 5. The board setting
- **Status**: Done
- **Goal**: `openkata.yaml` names the board
- **Boundary**: `internal/settings/settings.go` and its test,
  `openkata.yaml`
- **Key files**: `internal/settings/settings.go` (`GitHubApp`)
- **Depends**: None
- **Done when**: `factory.board` has `owner` and `number`. Without it,
  `Factory.Board` reports that no board is set. A number without an
  owner, or an owner without a number, is an error. `openkata.yaml`
  sets owner `tovrleaf` and number 1, with a comment that kobo writes
  the board with the user's `gh` login
- **Verify**: `go test ./internal/settings/...`

### 6. What a work item's card holds
- **Status**: Done
- **Goal**: Turn a work item into the card it should have, and sync it
  under a lock
- **Boundary**: `internal/factory/card.go` (new) and its test,
  `internal/factory/approve.go` (`Spec`, `FindSpec`) and its test,
  `internal/factory/status.go` (`PR`, `GH.PRFor`) and its test,
  `internal/factory/state.go` (`Run.OnSave`, `Run.Save`) and
  `internal/factory/state_test.go`
- **Key files**: `specs/0047-kobo-board/design.md` (what a work
  item's card holds)
- **Depends**: 2, 3, 4
- **Done when**: `Spec` has `Title`, the first `# ` line of `spec.md`.
  `PR` has `MergedAt`. `WantedCard` gives the title, the Status of
  every row of requirement 11, the archive of a withdrawn spec, Quick
  for `Shallow`, and the usage fields. `SyncCard` holds an flock on `card.lock`. It keeps the item ID in
  `card`, and finds the item by Spec when the file is missing. It
  creates a card only when its caller allows it. Otherwise it prints
  `no card for NNNN: run kobo board add NNNN`. Every error is one
  `warning: board:` line. `SyncMerged` moves a merged Pull request
  card to Done with its Merged date. A closed one goes to Failed. `Run.Save` calls `OnSave` after it renames the file.
  Tests use `boardtest`
- **Verify**: `go test ./internal/factory/...`

### 7. Sync the card from `number`, `approve` and `status`
- **Status**: Done
- **Goal**: The commands that run on the host keep the card up to date
- **Boundary**: `cmd/kobo/board_client.go` (new) and its test,
  `cmd/kobo/number.go` and its test, `cmd/kobo/approve.go` and its
  test, `cmd/kobo/status.go` and its test
- **Key files**: `cmd/kobo/push.go` (`loadApp`)
- **Depends**: 1, 5, 6
- **Done when**: `boardClient` returns a `board.GH` when
  `factory.board` is set, and nil otherwise. `kobo number` syncs with
  create allowed after the rename. `kobo approve` syncs after its
  commit. `kobo status` syncs each numbered item and then runs
  `SyncMerged`. With `--watch`, it does so at most once a minute.
  With `gh` missing, each command finishes and prints a warning. Tests
  use a fake `gh` and never reach GitHub
- **Verify**: `go test ./cmd/kobo/ -run 'Number|Approve|Status|Board'`

### 8. Sync and record the figures in `kobo run`
- **Status**: Done
- **Goal**: The card follows each stage of a run, and the run commits
  `usage.json` before its push and when it fails
- **Boundary**: `cmd/kobo/run.go` and its test,
  `internal/factory/pr.go` (`PullRequest.BeforePush`) and
  `internal/factory/pr_test.go`
- **Key files**: `specs/0047-kobo-board/design.md` (Figures)
- **Depends**: 3, 6, 7
- **Done when**: `build` sets `run.OnSave` to a sync without create.
  `PullRequest` calls `BeforePush` after the writer's job and before
  the push, and `build` uses it to run `CommitUsage` and record the new
  HEAD as `run.Verified`. `fail` runs `CommitUsage` too. A test shows
  a run that opens a pull request and one that fails both commit
  `usage.json` with every job, the PR writer's included
- **Verify**: `go test ./cmd/kobo/ -run Run ./internal/factory/ -run PullRequest`

### 9. `kobo board add`
- **Status**: Done
- **Goal**: Put one spec on the board, old or open, after a dry run
- **Boundary**: `cmd/kobo/board.go` (new) and its test,
  `cmd/kobo/main.go` (the command table)
- **Key files**: `specs/0047-kobo-board/notes/history.md`
- **Depends**: 6, 7
- **Done when**: `kobo board add [--dry-run] [--pr N] NNNN` syncs an
  open work item's card with create allowed. For an old spec it reads `spec.md` from `main`. The Status comes
  from the frontmatter, by the table of requirement 23. The pull
  request is the merged one whose branch matches `^[a-z]+/NNNN-`, or
  the one `--pr` names. The Start date is the day of the commit that
  added `spec.md`. It archives a withdrawn spec's
  card and sets its body to the reason. It refuses a spec with a card
  and a folder without `spec.md`. `--dry-run` prints `Field: value`
  lines and writes nothing. Tests cover 0043 (Done with its merge),
  a Draft (Backlog), a Withdrawn spec, and a refusal
- **Verify**: `go test ./cmd/kobo/ -run Board`

### 10. `kobo new --card`
- **Status**: Done
- **Goal**: Start a work item from a Backlog card and keep that card
- **Boundary**: `cmd/kobo/new.go` and its test,
  `internal/factory/workitem.go` and its test
- **Key files**: `cmd/kobo/board_client.go`
- **Depends**: 6, 7
- **Done when**: `--card "<words>"` finds the Backlog cards whose title
  holds the words, ignoring case. With one, the idea is its title and body. The slug comes from its
  title unless `--slug` is given. Its ID goes to `card` in the new
  work item's state folder. With
  none or several, it lists them and stops with no branch made.
  Without `factory.board`, it stops with an error that says so
- **Verify**: `go test ./cmd/kobo/ -run New ./internal/factory/ -run WorkItem`

### 11. Docs and the changelog fragment
- **Status**: Done
- **Goal**: The docs say how numbers, the board and the figures work
- **Boundary**: `web/docs/architecture/kobo.md`,
  `web/docs/architecture/kobo/path.svg`, `AGENTS.md` (the factory and
  Git sections), `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`,
  `web/docs/contributing/conventions.md` (the push line),
  `.changes/0047-kobo-board.md` (new)
- **Key files**: `specs/0047-kobo-board/spec.md` (req 25)
- **Depends**: 1, 7, 8, 9, 10
- **Done when**: The Kōbō page explains `specs-index` and `spec-numbers.txt`. It explains the board and its Status table,
  `kobo board add`, `kobo new --card` and `factory.board`. It explains
  `usage.json`. Its cost is at API list prices and leaves out planning
  and evals, and the page says so. It says the
  board is written with the user's `gh` login because the app cannot
  reach a user's project. `AGENTS.md`, `kobo-plan` and the conventions
  page say that `kobo number` pushes `specs-index`, not the work
  branch. The fragment names the changes. The clear-writing check
  passes on the changed lines
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py --changed HEAD web/docs/architecture/kobo.md AGENTS.md .agents/skills/kobo-plan/SKILL.md web/docs/contributing/conventions.md .changes/0047-kobo-board.md`

### 12. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0047-kobo-board/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 13. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 14. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0047-kobo-board/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 15. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 16. Fix what the verifier found in round 3
- **Status**: Done
- **Goal**: Fix what the verifier found in round 3, in `specs/0047-kobo-board/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 17. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 18. Write non-whole numbers to the board, and no cost when none is known
- **Status**: Done
- **Goal**: The card's Token cost reaches the board, and stays empty
  when no job recorded a cost
- **Boundary**: `internal/board/gh.go` and its test,
  `internal/factory/card.go` and its test
- **Key files**: `specs/0047-kobo-board/notes/card.md`
- **Depends**: 16, 17
- **Done when**: `GH.SetField` sends a number so that GitHub reads it as
  a `Float`. `gh -F` turns only whole numbers into JSON numbers, so a
  value such as `0.42` went as a string and GitHub refused it. Put the
  number in the query as a literal, or send the variables as JSON with
  `--input`. A test with the fake `gh` writes 0.42 and checks that the
  request holds a number. `WantedCard` leaves out Token cost and Models
  when no job recorded a cost, so the card does not show 0
- **Verify**: `go test ./internal/board/... ./internal/factory/ -run 'Card|Wanted'`

### 19. Fix what the reviewer found in round 4
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 4, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 20. Fix what the reviewer found in round 5
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 5, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 21. Fix what the verifier found in round 6
- **Status**: Done
- **Goal**: Fix what the verifier found in round 6, in `specs/0047-kobo-board/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 22. Fix what the reviewer found in round 6
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 6, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 23. Fix what the verifier found in round 7
- **Status**: Pending
- **Goal**: Fix what the verifier found in round 7, in `specs/0047-kobo-board/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 24. Fix what the reviewer found in round 7
- **Status**: Pending
- **Goal**: Fix what the reviewer found in round 7, in `specs/0047-kobo-board/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-23, task 2: feat(kobo): read the cost and the models from claude -p

- 2026-12-23, task 3: feat(kobo): compute the usage and write usage.json

- 2026-12-23, task 1: feat(kobo): reserve numbers on specs-index

- 2026-12-23, task 5: feat(kobo): add the factory.board setting

- 2026-12-23, task 4: feat(board): add the GitHub Projects board client

- 2026-12-23, task 6: feat(factory): sync a work item's card from its state

- 2026-12-23, task 7: feat(kobo): sync the board card from number, approve and status

- 2026-12-23, task 9: feat(kobo): add kobo board add

- 2026-12-23, task 8: feat(kobo): sync the card and record the usage in kobo run

- 2026-12-23, task 10: feat(kobo): start a work item from a Backlog card

- 2026-12-23, task 11: docs(kobo): explain specs-index, the board and the figures

- 2026-12-23, task 12: fix(kobo): create the card at kobo number and fix the board figures

- 2026-12-23, task 13: fix(kobo): create the card at kobo approve and keep the verified commit

- 2026-12-23, task 14: fix(kobo): create the card in kobo number, not kobo approve

- 2026-12-23, task 15: fix(kobo): fail kobo board add on errors and hush the early card hint

- 2026-12-23, task 16: fix(kobo): hint at kobo board add for a numbered item with no card

- 2026-12-23, task 17: fix(kobo): date seeded spec numbers - and test the status sync

- 2026-12-23, task 18: fix(kobo): write non-whole numbers to the board

- 2026-12-24, task 19: fix(factory): move the card of a closed pull request to Failed

- 2026-12-24, task 20: fix(kobo): fix the two bugs the reviewer found in round 5

- 2026-12-24, task 21: fix(kobo): accept flags after the number in kobo board add

- 2026-12-24, task 22: fix(kobo): drop a card ID whose card is gone and test Verified
