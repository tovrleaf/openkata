# Tasks: Symbols in kobo run's Log

Task 1 adds the symbols and makes `Paint` color by them. Tasks 2, 3
and 4 can then run side by side. Task 2 changes the task lines, task 3
the lines of the verifier, the pull request writer and the VM, and
task 4 the lines of `cmd/kobo/run.go`. Task 5 describes the symbols on
the Kōbō page.

## Tasks

### 1. Add the symbols and color lines by them
- **Status**: Done
- **Goal**: The log's symbols are constants in one place, and `Paint`
  colors a line by its first character
- **Boundary**: `internal/factory/symbols.go` (new),
  `internal/factory/watch.go` (`Paint` and its rules) and
  `internal/factory/watch_test.go` (`TestPaint`)
- **Key files**: `specs/0049-kobo-log-symbols/spec.md`,
  `specs/0049-kobo-log-symbols/notes/width.md`
- **Depends**: None
- **Done when**:
  - `symbols.go` holds one exported constant for each symbol of spec
    requirements 1 and 2: `▶`, `↻`, `✓`, `✗`, `⏸`, `!`, `●`, `★`, `→`
    and `⚠`, each a single rune with no U+FE0F after it, with a comment
    that says when each is used
  - `Paint` colors a line by its first rune, as requirement 5 says:
    red for `✗` and `!`, green for `✓`, `★` and `→`, yellow for `↻`,
    `⏸` and `⚠`, bold for `●`, and plain for `▶`
  - A line with no symbol is red when it starts with `error:`, yellow
    when it starts with `warning:`, and plain otherwise. No other word
    colors a line (requirement 6)
  - `Paint(line, false)` returns line unchanged
  - `TestPaint` covers each symbol, a `▶` line, a plain line with
    `failed` in it, and the `error:` and `warning:` lines. It checks
    that `↻ 3  a check failed` is yellow
- **Verify**: `go test ./internal/factory/ -run 'TestPaint|TestWatch'`

### 2. Write the task lines with symbols
- **Status**: Done
- **Goal**: The scheduler writes the task lines of spec requirement 1,
  with the task number padded to the widest number of the plan
- **Boundary**: `internal/factory/schedule.go` and
  `internal/factory/schedule_test.go`
- **Key files**: `internal/factory/symbols.go`,
  `specs/0049-kobo-log-symbols/spec.md`
- **Depends**: 1
- **Done when**:
  - Each task line is `<symbol> <id>  <text>`, with the lines and
    texts of the table in requirement 1, written with the constants of
    task 1. The `▶` line is `▶ <id>  try <n>/<tries>  <whole title>`
  - The id is padded with spaces on the right to the widest task
    number of `s.Plan`, so with tasks 1 to 12, task 6 is written
    `✓ 6   committed`
  - `⏸ <id>  usage limit until <time>` drops ` until <time>` when the
    limit has no time
  - `saving the run state: <err>` is written as `⚠ saving the run
    state: <err>`
  - The tests compare whole lines. They cover a try that starts, a
    commit, a failed check, a failed last try and a conflict. They also
    cover a usage limit, a stopped try and the tries of an earlier
    run. One test uses
    a plan with a task numbered 10 or more and checks the padding.
    `TestScheduleFreshTriesAfterFailedRun` looks for the new line of
    the tries of an earlier run
  - The error `Schedule` returns, such as `task 1 failed 3 tries`, is
    unchanged
- **Verify**: `go test ./internal/factory/ -run Schedule`

### 3. Write the round lines of the verifier, pull request writer and VM with symbols
- **Status**: Done
- **Goal**: The lines of `verify.go`, `pr.go` and `vm.go` start with
  the symbols of spec requirement 2
- **Boundary**: `internal/factory/verify.go`,
  `internal/factory/verify_test.go`, `internal/factory/pr.go`,
  `internal/factory/pr_test.go`, `internal/factory/vm.go` and
  `internal/factory/vm_test.go`
- **Key files**: `internal/factory/symbols.go`,
  `specs/0049-kobo-log-symbols/spec.md`
- **Depends**: 1
- **Done when**:
  - `verify.go` writes `● Round N: make ci.`, `● Round N: the eval of
    <dir>.`, `✓ make ci passed.`, `✗ make ci failed. See <log>.`, `✓
    The <role> found no problem.`, `✗ The <role> found N problems. See
    <report>.` and `⚠ The reviewer is turned off in openkata.yaml, so
    it does not run.`
  - `pr.go` writes `● Writing the pull request description, try N.`,
    `↻ The pull request description failed a check, try N of M.`, `✓
    Committed the changelog fragment.`, `→ Opened <url>. …` and `→
    <branch> already has a pull request, <url>. …`
  - `vm.go` writes `⏸ The <role> hit a rate limit. Trying again in
    <wait>.` and `⚠ writing the job log: <err>`
  - The text after each symbol is the text the line has now, with no
    `warning: ` or `error: ` prefix
  - The tests of each file capture the output and compare whole
    lines. For the verifier, they cover a passed and a failed `make ci`
    and the problems a report found. For the pull request writer, the opened pull
    request and a failed description check. For the VM, the rate limit
- **Verify**: `go test ./internal/factory/ -run 'Verify|Rounds|PR|VMRun'`

### 4. Write kobo run's own lines with symbols
- **Status**: Done
- **Goal**: `cmd/kobo/run.go` writes its run lines, warnings and the
  error that stops the run with symbols, and the planner message stays
  plain
- **Boundary**: `cmd/kobo/run.go` and `cmd/kobo/run_test.go`
- **Key files**: `internal/factory/symbols.go`,
  `specs/0049-kobo-log-symbols/spec.md`
- **Depends**: 1
- **Done when**:
  - kobo run writes `● Building <spec>: …`, `⏸ Waiting for the usage
    limit to reset at <time>.`, `★ <spec> is built and verified, in
    round N.` and `★ <spec> passed verification at this commit, so the
    pull request is next.`
  - Its warnings are `⚠ <text>`: the settings warnings, `⚠ removing old
    VMs: <err>` and `⚠ sending the result to the planner: <err>`
  - When `build` returns an error, kobo run writes `✗ <err>`. A flag
    error and the `os.Getwd` error keep `error: ` (requirement 3)
  - `Removed N VMs a stopped run left.` has no symbol
  - The message `notifyPlanner` sends is unchanged:
    `kobo run of <spec> ended: <result>. Log: <path>`, with no symbol
  - The tests check the `⚠` warning of a failed send and the `★` line
    of a run that passed verification at HEAD. They check that the
    planner message has no symbol
- **Verify**: `go test ./cmd/kobo/...`

### 5. Describe the symbols on the Kōbō page
- **Status**: Done
- **Goal**: The Kōbō page explains each symbol of the run's log
- **Boundary**: `web/docs/architecture/kobo.md`
- **Key files**: `specs/0049-kobo-log-symbols/spec.md`
- **Depends**: None
- **Done when**:
  - A section `## The run's log` has one table: each symbol, its color
    in `kobo watch` and what it means, for the task lines and the
    round and run lines of spec requirements 1 and 2
  - It says that a task line gives the task's number, and that lines
    from other commands, such as the eval output, have no symbol
  - The `kobo watch` row of the commands table links to the section
  - `python3 .agents/skills/clear-writing/scripts/check.py --changed
    HEAD web/docs/architecture/kobo.md` reports nothing
- **Verify**: `make ci ONLY=writing,tests`

## Progress Log

- 2026-12-23, task 0: planned

- 2026-12-23, task 5: docs(kobo): describe the symbols of the run's log

- 2026-12-23, task 1: feat(kobo): add log symbols and color lines by them

- 2026-12-23, task 2: feat(kobo): write task lines with symbols

- 2026-12-23, task 3: feat(kobo): start verifier, PR writer and VM lines with symbols

- 2026-12-23, task 4: feat(kobo): write kobo run's own lines with symbols
