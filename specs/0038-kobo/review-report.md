# Review

## Findings

### Bug: A failed eval stops counting after one round

- **Where**: `internal/factory/verify.go:276`
- **What**: `evals` skips a skill when `EvalCurrent` says its newest
  report matches the files, but it never checks the report's `pass`
  field. In round 1 an eval that scores below the threshold writes a
  current report with `"pass": false`. That becomes a failure, and the
  plan gets a fix task. Suppose the fix task changes no hashed skill
  file. It might edit only the skill's `CHANGELOG.md`, edit code
  outside the skill, or only explain itself in a report. In round 2
  the report is still current, so the eval is skipped and adds no
  failure. The round passes, and the pull request opens with a
  failing eval report committed. A temporary test confirmed this. It
  used `verifyRepo` and an `Eval` that writes a current report with
  `pass: false`: round 1 returned the eval failure, and round 2
  returned no failures and did not run the eval.
- **Fix**: When the report is current, read its `pass` field and
  return a `Failure` if it is false, without running the eval again.
  Add a test for two rounds with an unchanged, failing report.

### Bug: kobo approve ignores an uncommitted change to an approved spec.md

- **Where**: `internal/factory/approve.go:88` and
  `internal/factory/approve.go:210`
- **What**: For an Implementing spec, `Approve` calls
  `CheckApproved`, which diffs the approval commit against `HEAD`
  only. The user edits `spec.md` and runs `kobo approve` without
  committing. Approve then says "its plan is approved already" and
  exits 1, and the edit stays uncommitted and unapproved. A temporary
  test confirmed this: after `Approve` and an uncommitted append to
  `spec.md`, the second `Approve` returned that error, and the status
  showed ` M specs/0007-demo/spec.md`. The Draft path commits the
  spec folder's working-tree changes, so the two paths do different
  things. The usage text says "Run it again after you change an
  approved spec.md, to approve the change", and this case contradicts
  it. Uncommitted `tasks.md` edits on this path are also checked but
  not committed. The run then reads `tasks.md` from the worktree, and
  the first task's `read-tree -m -u` stops with `ErrHandEdit`.
- **Fix**: On the Implementing path, compare the working tree with the
  approval, or commit the spec folder's changes with the approval
  commit as the Draft path does. Add a test for an uncommitted edit.

### Regression: The old token file is no longer read, and nothing says so

- **Where**: `internal/sandbox/harness_claude.go:35`
- **What**: On `main`, `openkata-eval` read the token from
  `~/.config/openkata-eval/claude-token`, and the evals page told
  users to save it there. The branch reads only
  `~/.config/openkata/claude-token`. A user who followed the old
  instructions and has no `CLAUDE_CODE_OAUTH_TOKEN` now gets "no token
  found" from `kobo eval` and `kobo run`. The message names only the
  new path. `settings.Load` warns about the old `.openkata-eval.yaml`
  and the `OPENKATA_EVAL_*` variables, but the old token file gets no
  warning. The old file is also no longer checked by
  `guardIgnored`.
- **Fix**: When the new file is missing and the old one exists, name
  the old path in the error, or warn and tell the user to move it, as
  is done for the old settings. Mention the move on the evals page.

### Weak test: The resume-to-pull-request path of kobo run has no test

- **Where**: `cmd/kobo/run.go:215` and `cmd/kobo/run.go:236`
- **What**: `build` skips verification when `run.Verified == HEAD`.
  `pr.Committed` moves `run.Verified` to the commit of the changelog
  fragment, so a run that failed at push or `gh pr create` resumes
  straight at the pull request. No test covers either part.
  Suppose someone drops the `Committed` assignment or the `Verified`
  comparison. Every test still passes, and each resume after a failed
  push runs a full verification round again in VMs, which costs a
  round and tokens. `TestRoundsAfterPassStartAgain` covers only the
  reset inside `Rounds`.
- **Fix**: Move the resume decision into a small function in
  `internal/factory` and test both cases: `Verified` equals `HEAD`,
  and `HEAD` moved past `Verified`.

## Suggestions

- `internal/sandbox/harness_claude.go:112`: the comment says the
  caller retries a 429 that names no reset time. `Builder.Attempt`
  (`internal/factory/build.go:55`) counts it as a failed try with the
  feedback "The builder stopped with an error". For the verifier,
  reviewer or PR writer, a missing report stops the run. A short
  backoff and retry, as the eval runner does, would keep a passing
  rate limit from using up tries.
- `internal/factory/verify.go:117`: if the reviewer's `git diff`
  fails, `Verify` returns while the verifier's goroutine and VM are
  still running. Compute both diffs before starting either agent.
- `internal/factory/state.go:132`: `Running` takes a shared flock to
  probe. A `kobo run` that starts during a `kobo status` can see the
  lock taken and refuse with "a run is in progress". The window is
  tiny, but `LOCK_EX` is only probed. Testing with `F_GETLK`, or
  retrying once in `Start`, would close it.
- `internal/factory/schedule.go:216`: `save` takes `running` and
  ignores it. The `Scheduler` comment says it records running tasks,
  but `Run` has no field for them. Drop the parameter or record them.
- `internal/sandbox/microsandbox.go:98`: `UniqueName` is exported but
  used only by `integration_test.go`.
- `internal/evals/output.go:22` and `:43`: `printScenarioResult` and
  `PrintOverall` write to `os.Stdout`, not to the `stdout` that
  `skillEval.run` receives, so a caller cannot redirect eval output.
- `internal/evals/runner.go:190` and `:229`: the retry backoff uses
  `time.Sleep` and ignores `ctx`, so Ctrl-C waits for the sleep to end.
- `internal/factory/verify.go:375`: `FailedRequirements` counts
  `- [ ]` anywhere in the report, including inside code fences or
  "Beyond the Spec". Limiting it to the Requirements Check section
  would match how `ReviewFindings` works.
- `internal/factory/status.go`: a run at `done` whose `gh pr list`
  fails shows as "approved". Using `run.Stage` before the spec status
  would be closer to the truth.
- `.agents/skills/kobo-plan/SKILL.md:98`: the Boundary example says
  "`internal/settings/settings.go` and its test". The test file is not
  in backticks, so `parseBoundary` leaves it out, and two tasks that
  both change it may run at once. Put every file in backticks in the
  example.
- `specs/0039-goldfish-spec-review/`, `specs/0040-ponytail/` and
  `specs/0041-renovate/`: three Draft specs for other features ride
  on this branch. Splitting them out would keep this pull request to
  the factory.

Four findings: two bugs in verification and approval, one regression
in where the token is read, and one untested resume path.

## Review of the fixes

A second fresh reviewer read the diff of the four fixes to the findings
above, from e4373ac to the fixes' last commit.

### Findings

None.

### Suggestions

- `internal/factory/approve.go:66`: the doc comment says an
  Implementing spec "whose folder changed since its approval, in a
  commit or not, is approved again". The code does not do that for a
  committed change outside `spec.md`. `CheckApproved` diffs only
  `spec.md`, so if you commit a `tasks.md` edit and then run
  `kobo approve`, it says "its plan is approved already". The help
  text in `cmd/kobo/approve.go:25` ("after you change an approved
  plan") makes the same promise. `kobo run` does not need that
  approval, so nothing breaks. Still, the comment should say that a
  committed change counts only when it is to `spec.md`, and that an
  uncommitted change to any file in the folder counts.
- `internal/factory/approve.go:150`: if the commit fails, the code
  runs `git reset -- <spec dir>`. That also unstages any spec-folder
  changes the user had staged before running `kobo approve`. Their
  edits stay in the working tree, so nothing is lost, but the index is
  not left as the user had it.
- `internal/factory/vm.go:88`: a job refused with a 429 and no reset
  time is now retried after waits of 30 s and 2 min, and the retry
  prints a message. No doc says so. `web/docs/architecture/kobo.md`
  covers only the usage limit ("A run that stops, on a usage limit
  ..."). One sentence there would tell the user why a run waits.
- `internal/factory/verify.go:308`: `reportPassed` reads and parses a
  report that `measurements.EvalCurrent` has just read and parsed. If
  `EvalCurrent` also returned `pass`, the second read and the new
  `encoding/json` import would go away.
- `internal/factory/approve_test.go:267`: the test ignores the errors
  from `os.ReadFile` and `os.WriteFile`. If the setup fails, the test
  then fails at a later check with a message that hides the cause.
- `cmd/kobo/run_test.go:168`: the case with a failed round checks that
  no pull request opens. It does not check that `run.json` stays
  short of `StageVerified`, and no case covers an `openPR` error
  leaving the stage at `StageVerified` and not `StageDone`.

The four fixes (approving uncommitted plan edits, failing a round on a
current failed eval report, retrying short rate limits, and resuming at
the pull request) are correct and tested. `go vet` and `go test` pass
for `cmd/kobo` and `internal/factory`. There are no blocking findings,
only six suggestions.
