---
status: Implementing
depth: Standard
---

# Symbols in kobo run's Log

## Story

As the maintainer, I follow a run in the narrow `kobo watch` pane. Its
lines repeat words, such as `task 5: a check failed; it runs again`,
and the words say less at a glance than a symbol in a color would. So
each line of kobo run's log starts with a symbol, one column wide, and
`kobo watch` colors the line by its symbol.

## Background

Checked on 2026-12-23, on branch `feature/0049-kobo-log-symbols`:

- `kobo approve` starts `kobo run` with its stdout and stderr in
  `run.log` (`startRun` in `cmd/kobo/approve.go`). `kobo watch` prints
  the current run's lines of it (`Watch` in
  `internal/factory/watch.go`)
- The lines come from:
  - the scheduler, `Scheduler.printf` in `internal/factory/schedule.go`:
    `task %s: try %d of %d: %s`, `task %s: committed`, `task %s: failed
    its last try`, `task %s: a check failed; it runs again`, `task %s:
    did not apply to the new HEAD; it runs again on it`, `task %s:
    stopped by the usage limit%s`, `task %s: %v`, `task %s used its %d
    tries in an earlier run, so it starts again from try 1` and `saving
    the run state: %v`
  - the verifier, `Verifier.printf` in `internal/factory/verify.go`:
    `Round %d: make ci.`, `make ci passed.`, `make ci failed. See %s.`,
    `The %s found %d problems. See %s.`, `The %s found no problem.`,
    `Round %d: the eval of %s.` and `The reviewer is turned off in
    openkata.yaml, so it does not run.`
  - the pull request writer, `PullRequest.printf` in
    `internal/factory/pr.go`: `Writing the pull request description,
    try %d.`, `The pull request description failed a check, try %d of
    %d.`, `Committed the changelog fragment.`, `Opened %s. ...` and `%s
    already has a pull request, %s. ...`
  - the VM, `VM.printf` in `internal/factory/vm.go`: `The %s hit a rate
    limit. Trying again in %s.` and `writing the job log: %v`
  - `cmd/kobo/run.go`: `Building %s: ...`, `Waiting for the usage limit
    to reset at %s.`, `Removed %d VMs a stopped run left.`, `%s passed
    verification at this commit, ...`, `%s is built and verified, in
    round %d.`, `warning: ...` lines, and `error: %v` when the run
    stops
  - other packages that also serve other commands: the snapshot lines of
    `internal/sandbox/snapshot.go`, and the output of the evals the
    verifier runs
- `Paint` colors a line by the first of four regexes it matches, on
  words: red for `error:`, `failed`, `stopped` and `found N problems`,
  green, yellow, then bold. So `task 3: a check failed; it runs again`
  is red now, though the task runs again
- `notifyPlanner` in `cmd/kobo/run.go` sends the planner `kobo run of
  <spec> ended: <Result>. Log: <path>`, from `Result` in `watch.go`

## Requirements

### Task lines

1. A task line is `<symbol> <id>  <text>`: the symbol, a space, the
   task's number, two spaces and the text. The number is padded with
   spaces on the right to the widest task number of the plan, so the
   text lines up: `✓ 6   committed` above `✓ 12  committed`. The
   scheduler reads the plan again each round, so a fix task can widen
   it. The `▶` line holds the task's whole title, not cut short. The
   scheduler writes these:

   | Symbol | When | Line |
   |--------|------|------|
   | `▶` | a try starts | `▶ 6  try 1/3  Fix what the reviewer found` |
   | `↻` | a check failed and the task runs again | `↻ 6  a check failed` |
   | `↻` | the work did not apply to the new HEAD | `↻ 6  did not apply to the new HEAD` |
   | `↻` | the task used its tries in an earlier run | `↻ 6  used its 3 tries in an earlier run; starts again from try 1` |
   | `✓` | the task is committed | `✓ 6  committed` |
   | `✗` | the task failed its last try | `✗ 6  failed its last try` |
   | `⏸` | the usage limit stopped the try | `⏸ 6  usage limit until 15:04 Mon`, or `⏸ 6  usage limit` with no time |
   | `!` | the try stopped with an error | `! 6  <error>` |

### Round and run lines

2. The other lines of kobo run's own code start with a symbol and a
   space. The text after it is the text the line has now, without a
   `warning: ` or `error: ` prefix. Requirement 4 names the
   exceptions:

   | Symbol | Lines |
   |--------|-------|
   | `●` | `Building …`, `Round N: make ci.`, `Round N: the eval of …`, `Writing the pull request description, try N.` |
   | `✓` | `make ci passed.`, `The <role> found no problem.`, `Committed the changelog fragment.` |
   | `✗` | `make ci failed. See …`, `The <role> found N problems. See …`, the error that stops the run |
   | `⏸` | `The <role> hit a rate limit. Trying again in …`, `Waiting for the usage limit to reset at …` |
   | `↻` | `The pull request description failed a check, try N of M.` |
   | `★` | `<spec> is built and verified, in round N.`, `<spec> passed verification at this commit, so the pull request is next.` |
   | `→` | `Opened <url>. …`, `<branch> already has a pull request, <url>. …` |
   | `⚠` | every warning: settings, removing old VMs, sending the result to the planner, saving the run state, writing the job log, the reviewer turned off |

3. The warnings and the error are kobo run's own lines in `run.log`,
   so they lose their words: `⚠ <text>` and `✗ <error>`. A flag error
   that stops kobo run before it starts keeps `error: `, as in the
   other kobo commands
4. `Removed N VMs a stopped run left.` gets no symbol. Lines of other
   packages, the snapshot lines and the eval output, stay as they are

### Colors

5. `Paint` colors a line by its first character, as the tables say:
   - red: `✗`, `!`
   - green: `✓`, `★`, `→`
   - yellow: `↻`, `⏸`, `⚠`
   - bold: `●`
   - plain: `▶` and a line with no symbol
6. A line with no symbol that starts with `error:` is red, and one that
   starts with `warning:` is yellow, for the lines of other packages
7. Without color, `kobo watch` prints each line as `run.log` holds it

### What stays plain

8. The message kobo run sends to the planner pane, and `Result`, stay
   as they are, with no symbol
9. `kobo watch`'s last line, `The run ended: …`, stays as it is

### Docs

10. The Kōbō page (`web/docs/architecture/kobo.md`) gets a section,
    `## The run's log`, with one table of the symbols: each one's color
    and what it means. The `kobo watch` row of its commands table links
    to it
11. A changelog fragment, `.changes/0049-kobo-log-symbols.md`, says
    that kobo run's log uses symbols. The pull request writer adds it,
    as for every run

## Out of Scope

- Symbols in other kobo commands: `kobo status`, `kobo eval`, `kobo
  snapshots`, `kobo approve`
- The job log, `jobs.jsonl`, and the run state
- Reading the lines of runs from before this change in color. `kobo
  watch` prints only the current run's lines

## Rejected Approaches

- **`⏳` for a rate limit.** Terminals draw it as a two-column emoji,
  so the text after it does not line up
- **Matching words and symbols both.** A symbol says what a line means
  in one place. Matching words too keeps the bug where a task that
  runs again is red

## Risks

- **Each symbol is one column wide in a Herdr pane** (`width.md`). A
  script in a Herdr terminal wrote each symbol and read the cursor
  column back. **Passed**: each symbol of the set is one column wide,
  and `⏳`, the control, is two. kobo never writes U+FE0F, the emoji
  variation selector, after a symbol

## Acceptance Criteria

- `go test ./internal/factory/...` compares each task line of
  requirement 1, with a plan whose widest number has two digits. It
  compares the lines of requirement 2 that the verifier, the pull
  request writer and the VM write
- `TestPaint` makes `↻ 3  a check failed` yellow, not red
- `TestPaint` covers each symbol of requirement 5, a plain line, and
  the `error:` and `warning:` lines of requirement 6
- `go test ./cmd/kobo/...` covers the `⚠` warning of a failed send to
  the planner, the `★` lines and the `✗` line of a run that stops. The
  planner message has no symbol
- `make ci` passes
