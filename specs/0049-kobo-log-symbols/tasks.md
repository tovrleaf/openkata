# Tasks: Symbols in kobo run's Log

Task 1 adds the symbols and makes `Paint` color by them. Tasks 2, 3
and 4 can then run side by side. Task 2 changes the task lines. Task 3
changes the lines of the verifier, the pull request writer and the VM.
Task 4 changes the lines of `cmd/kobo/run.go`. Task 5 describes the symbols on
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
    and `⚠`. Each is a single rune with no U+FE0F after it. A comment
    says when each is used
  - `Paint` colors a line by its first rune, as requirement 5 says. `✗`
    and `!` are red. `✓`, `★` and `→` are green. `↻`, `⏸` and `⚠` are
    yellow. `●` is bold, and `▶` is plain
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
    number of `s.Plan`. With tasks 1 to 12, task 6 is written `✓ 6
    committed`, with three spaces after the 6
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
  - kobo run writes these lines:
    - `● Building <spec>: …`
    - `⏸ Waiting for the usage limit to reset at <time>.`
    - `★ <spec> is built and verified, in round N.`
    - `★ <spec> passed verification at this commit, so the pull
      request is next.`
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
  - A section `## The run's log` has one table of the symbols of spec
    requirements 1 and 2. It gives each symbol's color in `kobo watch`
    and what it means
  - It says that a task line gives the task's number, and that lines
    from other commands, such as the eval output, have no symbol
  - The `kobo watch` row of the commands table links to the section
  - `python3 .agents/skills/clear-writing/scripts/check.py --changed
    HEAD web/docs/architecture/kobo.md` reports nothing
- **Verify**: `make ci ONLY=writing,tests`

### 6. Fix what make ci found in round 1
- **Status**: Done
- **Goal**: Fix what make ci found in round 1
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  …rate-versions	0.014s
  ok  	github.com/tovrleaf/openkata/cmd/kobo	0.090s
  ok  	github.com/tovrleaf/openkata/cmd/measure	1.092s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-mcp	0.014s
  # github.com/tovrleaf/openkata/internal/factory [github.com/tovrleaf/openkata/internal/factory.test]
  internal/factory/verify_test.go:452:6: wantLines redeclared in this block
  	internal/factory/schedule_test.go:302:6: other declaration of wantLines
  internal/factory/verify_test.go:473:53: too many arguments in call to wantLines
  	have (*testing.T, []string, string, string, string, string)
  	want (*testing.T, []string, []string)
  internal/factory/verify_test.go:487:45: too many arguments in call to wantLines
  	have (*testing.T, []string, string, string, string)
  	want (*testing.T, []string, []string)
  internal/factory/verify_test.go:508:28: cannot use "⚠ The reviewer is turned off in openkata.yaml, so it does not run." (untyped string constant) as []string value in argument to wantLines
  internal/factory/pr_test.go:376:3: too many arguments in call to wantLines
  	have (*testing.T, []string, string, string, string, string, string)
  	want (*testing.T, []string, []string)
  internal/factory/pr_test.go:393:3: cannot use "→ " + branch + " already has a pull request, https://github.com/o/r/pull/3. Push new commits with kobo push." (value of type string) as []string value in argument to wantLines
  internal/factory/vm_test.go:114:50: cannot use "⏸ The builder hit a rate limit. Trying again in 1ms." (untyped string constant) as []string value in argument to wantLines
  ok  	github.com/tovrleaf/openkata/cmd/openkata-web	0.986s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-web/templates	0.004s
  ok  	github.com/tovrleaf/openkata/cmd/release	0.020s
  ok  	github.com/tovrleaf/openkata/cmd/site-version	0.016s
  ok  	github.com/tovrleaf/openkata/cmd/stats-fetch	0.062s
  ok  	github.com/tovrleaf/openkata/internal/analytics	0.001s
  ok  	github.com/tovrleaf/openkata/internal/assets	0.003s
  ok  	github.com/tovrleaf/openkata/internal/changelog	0.499s
  ok  	github.com/tovrleaf/openkata/internal/docsdates	0.183s
  ok  	github.com/tovrleaf/openkata/internal/evalresults	0.001s
  ok  	github.com/tovrleaf/openkata/internal/evals	0.188s
  ok  	github.com/tovrleaf/openkata/internal/exclude	0.001s
  FAIL	github.com/tovrleaf/openkata/internal/factory [build failed]
  ok  	github.com/tovrleaf/openkata/internal/ghapp	0.343s
  ok  	github.com/tovrleaf/openkata/internal/gittest	0.001s
  ok  	github.com/tovrleaf/openkata/internal/herdr	0.003s
  ok  	github.com/tovrleaf/openkata/internal/measurements	0.137s
  ok  	github.com/tovrleaf/openkata/internal/sandbox	1.178s
  ok  	github.com/tovrleaf/openkata/internal/settings	0.002s
  ok  	github.com/tovrleaf/openkata/internal/siteversion	0.021s
  ok  	github.com/tovrleaf/openkata/internal/versionindex	0.001s
  ok  	github.com/tovrleaf/openkata/scripts	2.335s
  ?   	github.com/tovrleaf/openkata/web/docs	[no test files]
  ?   	github.com/tovrleaf/openkata/web/static	[no test files]
  FAIL
  
  --- writing failed:
  specs/0049-kobo-log-symbols/spec.md:25: long (74 words), semicolon (weak) | the scheduler, ‹code› in ‹code›: ‹code›, ‹code›, `task %s: failed its last try‹code›task %s: a check failed; it runs again‹code›task %s: did not apply to the new HEAD; it runs again on it‹code›task %s: stopped by the usage limit%s‹code›task %s: %v‹code›task %s used its %d tries in an earlier run, so it starts again from try 1‹code›saving the run state: %v`
  specs/0049-kobo-log-symbols/spec.md:37: long (42 words) | the pull request writer, ‹code› in ‹code›: `Writing the pull request description, try %d.‹code›The pull request description failed a check, try %d of %d.‹code›Committed the changelog fragment.‹code›Opened %s. ...‹code›%s already has a pull request, %s. ...`
  specs/0049-kobo-log-symbols/spec.md:44: long (44 words) | ‹code›: ‹code›, `Waiting for the usage limit to reset at %s.‹code›Removed %d VMs a stopped run left.‹code›%s passed verification at this commit, ...‹code›%s is built and verified, in round %d.‹code›warning: ...‹code›error: %v` when the run stops
  specs/0049-kobo-log-symbols/spec.md:155: long (28 words) | Passed: each symbol of the set is one column wide, and ‹code›, the control, is two. kobo never writes U+FE0F, the emoji variation selector, after a symbol
  specs/0049-kobo-log-symbols/tasks.md:4: long (27 words) | Task 2 changes the task lines, task 3 the lines of the verifier, the pull request writer and the VM, and task 4 the lines of ‹code›.
  specs/0049-kobo-log-symbols/tasks.md:22: long (44 words) | ‹code› holds one exported constant for each symbol of spec requirements 1 and 2: ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code› and ‹code›, each a single rune with no U+FE0F after it, with a comment that says when each is used
  specs/0049-kobo-log-symbols/tasks.md:26: long (36 words) | ‹code› colors a line by its first rune, as requirement 5 says: red for ‹code› and ‹code›, green for ‹code›, ‹code› and ‹code›, yellow for ‹code›, ‹code› and ‹code›, bold for ‹code›, and plain for ‹code›
  specs/0049-kobo-log-symbols/tasks.md:51: long (27 words) | The id is padded with spaces on the right to the widest task number of ‹code›, so with tasks 1 to 12, task 6 is written ‹code›
  specs/0049-kobo-log-symbols/tasks.md:110: long (32 words) | kobo run writes ‹code›, `⏸ Waiting for the usage limit to reset at .‹code›★  is built and verified, in round N.‹code›★  passed verification at this commit, so the pull request is next.`
  specs/0049-kobo-log-symbols/tasks.md:133: long (32 words) | A section ‹code› has one table: each symbol, its color in ‹code› and what it means, for the task lines and the round and run lines of spec requirements 1 and 2
  
  Failed: tests writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 7. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0049-kobo-log-symbols/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 8. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0049-kobo-log-symbols/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 9. Fix what make ci found in round 2
- **Status**: Done
- **Goal**: Fix what make ci found in round 2
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- writing failed:
  specs/0049-kobo-log-symbols/spec.md:25: long (74 words), semicolon (weak) | the scheduler, ‹code› in ‹code›: ‹code›, ‹code›, `task %s: failed its last try‹code›task %s: a check failed; it runs again‹code›task %s: did not apply to the new HEAD; it runs again on it‹code›task %s: stopped by the usage limit%s‹code›task %s: %v‹code›task %s used its %d tries in an earlier run, so it starts again from try 1‹code›saving the run state: %v`
  specs/0049-kobo-log-symbols/spec.md:37: long (42 words) | the pull request writer, ‹code› in ‹code›: `Writing the pull request description, try %d.‹code›The pull request description failed a check, try %d of %d.‹code›Committed the changelog fragment.‹code›Opened %s. ...‹code›%s already has a pull request, %s. ...`
  specs/0049-kobo-log-symbols/spec.md:44: long (44 words) | ‹code›: ‹code›, `Waiting for the usage limit to reset at %s.‹code›Removed %d VMs a stopped run left.‹code›%s passed verification at this commit, ...‹code›%s is built and verified, in round %d.‹code›warning: ...‹code›error: %v` when the run stops
  specs/0049-kobo-log-symbols/spec.md:155: long (28 words) | Passed: each symbol of the set is one column wide, and ‹code›, the control, is two. kobo never writes U+FE0F, the emoji variation selector, after a symbol
  specs/0049-kobo-log-symbols/tasks.md:4: long (27 words) | Task 2 changes the task lines, task 3 the lines of the verifier, the pull request writer and the VM, and task 4 the lines of ‹code›.
  specs/0049-kobo-log-symbols/tasks.md:22: long (44 words) | ‹code› holds one exported constant for each symbol of spec requirements 1 and 2: ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code›, ‹code› and ‹code›, each a single rune with no U+FE0F after it, with a comment that says when each is used
  specs/0049-kobo-log-symbols/tasks.md:26: long (36 words) | ‹code› colors a line by its first rune, as requirement 5 says: red for ‹code› and ‹code›, green for ‹code›, ‹code› and ‹code›, yellow for ‹code›, ‹code› and ‹code›, bold for ‹code›, and plain for ‹code›
  specs/0049-kobo-log-symbols/tasks.md:51: long (27 words) | The id is padded with spaces on the right to the widest task number of ‹code›, so with tasks 1 to 12, task 6 is written ‹code›
  specs/0049-kobo-log-symbols/tasks.md:110: long (32 words) | kobo run writes ‹code›, `⏸ Waiting for the usage limit to reset at .‹code›★  is built and verified, in round N.‹code›★  passed verification at this commit, so the pull request is next.`
  specs/0049-kobo-log-symbols/tasks.md:133: long (32 words) | A section ‹code› has one table: each symbol, its color in ‹code› and what it means, for the task lines and the round and run lines of spec requirements 1 and 2
  
  Failed: writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 10. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0049-kobo-log-symbols/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 11. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0049-kobo-log-symbols/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 12. Fix what the verifier found in round 3
- **Status**: Done
- **Goal**: Fix what the verifier found in round 3, in `specs/0049-kobo-log-symbols/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 13. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0049-kobo-log-symbols/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change
- **Details**: The planner settled the finding: `kobo run` writes
  `⚠ Removed N VMs a stopped run left.` with `factory.SymWarn`, as spec
  requirement 2 now says. Add the line to a test of `cmd/kobo`, and make
  the `⚠` row of the Kōbō page's symbol table name it

## Progress Log

- 2026-12-23, task 0: planned

- 2026-12-23, task 5: docs(kobo): describe the symbols of the run's log

- 2026-12-23, task 1: feat(kobo): add log symbols and color lines by them

- 2026-12-23, task 2: feat(kobo): write task lines with symbols

- 2026-12-23, task 3: feat(kobo): start verifier, PR writer and VM lines with symbols

- 2026-12-23, task 4: feat(kobo): write kobo run's own lines with symbols

- 2026-12-23, task 6: fix(factory): rename the verify test helper to hasLines

- 2026-12-23, task 7: fix(factory): add the missing log warning symbol and tests

- 2026-12-23, task 8: fix(kobo): give the last plain log lines a symbol

- 2026-12-23, task 9: the planner shortened the long lines of spec.md
  and tasks.md that the writing check flagged. The builder may not
  change the approved spec

- 2026-12-23, task 10: fix(kobo): keep the flag error prefix and plain VM cleanup line

- 2026-12-23, task 11: fix(factory): match the arrow comment to the lines that use it

- 2026-12-23, task 12: fix(factory): test more task lines with a two-digit plan

- 2026-12-23, task 13: fix(kobo): start the stale-VM line with the warning symbol
