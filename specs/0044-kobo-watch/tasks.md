# Tasks: kobo watch and the Work Item's Herdr Space

Tasks 1 and 2 lay the ground: the run's state and the `herdr` package.
Tasks 3–8 build one command each and can run side by side once their
ground is done. Task 9 updates the planning skill, and task 10 the
docs.

## Tasks

### 1. The run's log offset and pull request
- **Status**: Done
- **Goal**: `run.json` records where the run starts in `run.log` and
  the pull request it opened
- **Boundary**: `internal/factory/state.go` and its test
- **Key files**: `specs/0044-kobo-watch/design.md` (The run's state),
  `cmd/kobo/approve.go` (`startRun`)
- **Depends**: None
- **Done when**:
  - `Run` has `LogOffset int64` (`log_offset`) and `PullRequest string`
    (`pull_request`, omitted when empty)
  - `factory.RunLog` is `"run.log"`
  - `Start` sets `LogOffset` to the size of `run.log` in the state
    folder, and to 0 when there is none. Tests cover both
- **Verify**: `go test ./internal/factory/...`

### 2. The `herdr` package
- **Status**: Done
- **Goal**: One package makes every Herdr call kobo needs, with a
  runner that tests replace
- **Boundary**: `internal/herdr/` (new) and its tests
- **Key files**: `specs/0044-kobo-watch/design.md` (`internal/herdr`),
  `specs/0044-kobo-watch/notes/layout.md`,
  `specs/0044-kobo-watch/notes/result-message.md`,
  `specs/0044-kobo-watch/notes/space-rename.md`, `cmd/kobo/new.go`
  (`herdr`), `scripts/worktree.sh` (`space_of`)
- **Depends**: None
- **Done when**:
  - `Available`, `Terminal`, `Send`, `Interrupt`, `RenameSpace` and
    `Notify` work as the design says, with the label constants there
  - Tests use a fake runner and the JSON shapes in the notes. They
    cover these cases:
    - a terminal found by both labels
    - a terminal with only one of them, which is not found
    - no terminal found
    - a space found by its folder and renamed, and no space found
    - a runner error
    - `Notify` with no planner, which sends nothing
  - The tests run no `hc` or `herdr-app`
- **Verify**: `go test ./internal/herdr/...`

### 3. `kobo watch`
- **Status**: Done
- **Goal**: `kobo watch` follows the current run in color and exits
  with its result
- **Boundary**: `internal/factory/watch.go` (new) and its test,
  `cmd/kobo/watch.go` (new) and its test, `cmd/kobo/main.go`
  (`commands`, `usage`)
- **Key files**: `specs/0044-kobo-watch/design.md` (`kobo watch`),
  `specs/0044-kobo-watch/spec.md` (requirements 1–5),
  `internal/factory/state.go` (`Running`, `LoadRun`),
  `internal/factory/schedule.go`, `internal/factory/verify.go` and
  `internal/factory/pr.go` (the lines a run prints)
- **Depends**: 1
- **Done when**:
  - `Paint` colors the lines of requirement 2, red first, and returns
    the line as it is when color is off. A table test covers each
    color with lines the run prints today
  - `Result` gives the text and code of `done`, `failed` and any other
    stage
  - `Watch` prints only the lines after `LogOffset`, and lines written
    while it runs. It holds a part line until its newline comes, and
    returns once the run's lock is free. A test holds the lock in the test
    process, writes lines, frees it, and checks the output and the code
  - A work item that never ran prints the message and gives 1
  - `kobo watch` is in `commands` and `usage`, and `usage` lists
    `status [--watch]`
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 4. `kobo status --watch`
- **Status**: Done
- **Goal**: `kobo status --watch` redraws the table every 10 seconds
- **Boundary**: `cmd/kobo/status.go`, `cmd/kobo/status_test.go` (new)
- **Key files**: `specs/0044-kobo-watch/design.md`
  (`kobo status --watch`), `internal/factory/status.go`
- **Depends**: None
- **Done when**:
  - `--watch` clears the screen and prints the time line and the table
    each round. A test runs two rounds with a fake reader and no wait
  - Without `--watch` the output is as before, and an unknown argument
    still prints the usage and gives 2
- **Verify**: `go test ./cmd/kobo/...`

### 5. `kobo run` sends its result
- **Status**: Done
- **Goal**: A run that ends sends its result to the planner pane
- **Boundary**: `cmd/kobo/run.go`, `cmd/kobo/run_test.go`
- **Key files**: `specs/0044-kobo-watch/design.md` (`kobo run`),
  `specs/0044-kobo-watch/notes/result-message.md`,
  `internal/herdr/`, `internal/factory/watch.go` (`Result`)
- **Depends**: 1, 2, 3
- **Done when**:
  - `verifyAndOpen` stores the pull request's URL in
    `run.PullRequest` before it saves `done`
  - After `Start`, a deferred `notifyPlanner` sends the one-line text
    of the design. Tests with a fake `herdr.Herdr` check the text for
    `done` and `failed`
  - A failed send writes a warning to the run's output and changes
    neither the error nor the result. Outside Herdr nothing is sent or
    printed. Tests cover both
- **Verify**: `go test ./cmd/kobo/...`

### 6. `kobo approve` builds kobo and switches the pane
- **Status**: Done
- **Goal**: `kobo approve` builds `bin/kobo` in the main checkout,
  starts the run with it, waits for its lock, and points the
  `kobo run` pane at `kobo watch`
- **Boundary**: `cmd/kobo/approve.go`, `cmd/kobo/approve_test.go`
  (new)
- **Key files**: `specs/0044-kobo-watch/design.md` (`kobo approve`),
  `specs/0044-kobo-watch/notes/pane-switch.md`, `internal/herdr/`,
  `cmd/kobo/new.go` (`shellQuote`)
- **Depends**: 1, 2
- **Done when**:
  - A failed build prints Go's output and the message of the design,
    starts no run, and gives 1. A test checks this with a fake build
  - The run starts with `<main checkout>/bin/kobo`. A test checks the
    path given to the start function
  - Approve waits for the run's lock up to 10 seconds, then warns and
    goes on
  - In Herdr with a `kobo-run` terminal, it interrupts it and sends the
    quoted `kobo watch` command. Otherwise it prints `Follow it with:
    kobo watch`. Tests with a fake `herdr.Herdr` cover both. The text
    no longer says `tail -f`
  - `--no-run` builds nothing and starts nothing
- **Verify**: `go test ./cmd/kobo/...`

### 7. `kobo number` renames the space
- **Status**: Done
- **Goal**: `kobo number` renames the work item's Herdr space to the
  numbered branch
- **Boundary**: `cmd/kobo/number.go`, `cmd/kobo/number_test.go` (new)
- **Key files**: `specs/0044-kobo-watch/design.md` (`kobo number`),
  `specs/0044-kobo-watch/notes/space-rename.md`, `internal/herdr/`
- **Depends**: 2
- **Done when**:
  - In Herdr, after `Reserve`, it calls `RenameSpace` with the
    worktree's folder and the new branch
  - A failed rename warns on stderr, and the number is still the last
    line of stdout. A test with a fake `herdr.Herdr` checks this
- **Verify**: `go test ./cmd/kobo/...`

### 8. The work item layout in `scripts/worktree.sh`
- **Status**: Done
- **Goal**: `worktree.sh open` makes the three named, labelled panes at
  about 40/60, and types `kobo status --watch` into the `kobo run`
  pane
- **Boundary**: `scripts/worktree.sh`
- **Key files**: `specs/0044-kobo-watch/design.md`
  (`scripts/worktree.sh open`), `specs/0044-kobo-watch/notes/layout.md`,
  `rules/bash-style/RULE.md`
- **Depends**: None
- **Done when**:
  - `open` follows steps 1–9 of the design. `new` still makes the two
    panes
  - The header comment describes the three panes of `open`
  - The script follows the bash style rule, and `bash -n` and
    `shellcheck` pass
- **Verify**: `bash -n scripts/worktree.sh && shellcheck scripts/worktree.sh`

### 9. The planner learns about the pane and the result
- **Status**: Done
- **Goal**: The `kobo-plan` skill tells the planner what happens after
  `kobo approve`
- **Boundary**: `.agents/skills/kobo-plan/SKILL.md` (`7. Approve`),
  `.agents/skills/kobo-plan/CHANGELOG.md`
- **Key files**: `specs/0044-kobo-watch/spec.md` (requirement 18)
- **Depends**: None
- **Done when**:
  - Step 7 says that the `kobo run` pane follows the run, and that the
    run's result arrives in this session as a message from kobo run.
    When it does, the planner tells the user the result and the next
    step: approve the pull request, or what failed and how to resume
  - The changelog has an entry for it
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py .agents/skills/kobo-plan/SKILL.md`

### 10. Docs
- **Status**: Done
- **Goal**: The docs describe the three panes, `kobo watch`, `kobo
  status --watch`, the result message and the build in `kobo approve`
- **Boundary**: `HERDR.md`, `web/docs/architecture/kobo.md`, `AGENTS.md`
  (`The factory`)
- **Key files**: `specs/0044-kobo-watch/spec.md` (requirement 17),
  `cmd/kobo/main.go` (`usage`)
- **Depends**: 3, 4, 5, 6, 7, 8
- **Done when**:
  - `HERDR.md`, under A new feature, describes the three panes and
    what runs in each
  - The command table of `kobo.md` lists `kobo watch` and `kobo status
    --watch`, and says that `kobo approve` builds `bin/kobo`. The
    section Herdr is optional describes the panes and the result
    message
  - `AGENTS.md` names `kobo watch` in The factory
  - `make ci` passes
- **Verify**: `make ci ONLY=writing`

### 11. Fix what make ci found in round 1
- **Status**: Done
- **Goal**: Fix what make ci found in round 1
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- tests failed:
  # github.com/tovrleaf/openkata/cmd/kobo [github.com/tovrleaf/openkata/cmd/kobo.test]
  cmd/kobo/run_test.go:135:6: fakeHerdr redeclared in this block
  	cmd/kobo/approve_test.go:93:6: other declaration of fakeHerdr
  cmd/kobo/run_test.go:174:35: not enough arguments in call to fakeHerdr
  	have (*[]string, nil)
  	want (string, bool, *[]string)
  cmd/kobo/run_test.go:184:34: not enough arguments in call to fakeHerdr
  	have (*[]string, error)
  	want (string, bool, *[]string)
  cmd/kobo/run_test.go:194:34: not enough arguments in call to fakeHerdr
  	have (*[]string, nil)
  	want (string, bool, *[]string)
  ok  	github.com/tovrleaf/openkata/cmd/changelog	0.089s
  ok  	github.com/tovrleaf/openkata/cmd/docs-dates	0.080s
  ok  	github.com/tovrleaf/openkata/cmd/generate-versions	0.026s
  FAIL	github.com/tovrleaf/openkata/cmd/kobo [build failed]
  ok  	github.com/tovrleaf/openkata/cmd/measure	1.074s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-mcp	0.011s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-web	0.966s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-web/templates	0.004s
  ok  	github.com/tovrleaf/openkata/cmd/release	0.020s
  ok  	github.com/tovrleaf/openkata/cmd/site-version	0.014s
  ok  	github.com/tovrleaf/openkata/cmd/stats-fetch	0.069s
  ok  	github.com/tovrleaf/openkata/internal/analytics	0.001s
  ok  	github.com/tovrleaf/openkata/internal/assets	0.005s
  ok  	github.com/tovrleaf/openkata/internal/changelog	0.507s
  ok  	github.com/tovrleaf/openkata/internal/docsdates	0.117s
  ok  	github.com/tovrleaf/openkata/internal/evalresults	0.001s
  ok  	github.com/tovrleaf/openkata/internal/evals	0.196s
  ok  	github.com/tovrleaf/openkata/internal/exclude	0.001s
  ok  	github.com/tovrleaf/openkata/internal/factory	1.862s
  ok  	github.com/tovrleaf/openkata/internal/ghapp	0.315s
  ok  	github.com/tovrleaf/openkata/internal/gittest	0.004s
  ok  	github.com/tovrleaf/openkata/internal/herdr	0.001s
  ok  	github.com/tovrleaf/openkata/internal/measurements	0.131s
  ok  	github.com/tovrleaf/openkata/internal/sandbox	1.178s
  ok  	github.com/tovrleaf/openkata/internal/settings	0.005s
  ok  	github.com/tovrleaf/openkata/internal/siteversion	0.032s
  ok  	github.com/tovrleaf/openkata/internal/versionindex	0.001s
  ok  	github.com/tovrleaf/openkata/scripts	1.075s
  ?   	github.com/tovrleaf/openkata/web/docs	[no test files]
  ?   	github.com/tovrleaf/openkata/web/static	[no test files]
  FAIL
  
  Failed: tests. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 12. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0044-kobo-watch/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 13. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0044-kobo-watch/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 14. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0044-kobo-watch/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 15. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0044-kobo-watch/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 16. Fix what the verifier found in round 3
- **Status**: Done
- **Goal**: Fix what the verifier found in round 3, in `specs/0044-kobo-watch/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one. That includes:
  - No line of `scripts/worktree.sh` is over 80 characters
  - The resize step of `open_space` uses `if`, not `A && B || C`
  - `shellcheck` is now checked by hand after the merge, so the
    report's shellcheck item needs nothing more
- **Verify**: `bash -n scripts/worktree.sh` and `awk 'length > 80' scripts/worktree.sh` prints nothing

### 17. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0044-kobo-watch/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one. That includes:
  - A test in `internal/factory/state_test.go` covers the lock retry:
    `Start` succeeds when a shared lock is freed within `lockWait`, and
    refuses when it is held longer
  - `kobo approve` meets spec requirement 12. A run can take its lock
    and end between two checks. `kobo approve` then reads the run's
    process ID and stage from `run.json`, and reports its result, not
    that it did not start. A test in `cmd/kobo/approve_test.go` covers it
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

## Progress Log

- 2026-12-21, task 1: feat(factory): record the log offset and pull request in run.json

- 2026-12-21, task 2: feat(kobo): add the herdr package for Herdr calls

- 2026-12-21, task 4: feat(kobo): add --watch to kobo status

- 2026-12-21, task 3: feat(kobo): add kobo watch to follow a run in color

- 2026-12-21, task 5: feat(kobo): send the result of kobo run to the planner pane

- 2026-12-21, task 6: feat(kobo): build kobo and switch the pane in kobo approve

- 2026-12-21, task 7: feat(kobo): rename the Herdr space in kobo number

- 2026-12-21, task 9: docs(kobo-plan): tell the planner about the pane and the result

- 2026-12-21, task 8: feat(scripts): open work items with three named panes

- 2026-12-21, task 10: docs(kobo): describe kobo watch and the Herdr panes

- 2026-12-21, task 11: test(kobo): rename the planner fake in run_test.go

- 2026-12-21, task 12: fix(kobo): fix what the verifier found in round 1

- 2026-12-21, task 13: fix(kobo): fix what the reviewer found in round 1

- 2026-12-21, task 14: fix(kobo): start the run before the settings and plan checks

- 2026-12-21, task 15: fix(kobo): fix what the reviewer found in round 2

- 2026-12-21, task 16: fix(scripts): keep worktree.sh lines under 80 characters

- 2026-12-21, task 17: fix(kobo): report a run that ended before approve saw its lock
