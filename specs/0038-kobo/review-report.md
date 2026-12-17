# Review

## Findings

### Bug: Ctrl-C or SIGTERM uses up every task's tries

- **Where**: `internal/factory/build.go:72`, `internal/factory/schedule.go:103`
- **What**: `kobo run` cancels its context on SIGINT or SIGTERM
  (`cmd/kobo/run.go:151`). After that, every `Msb.Run` returns
  `ErrTimeout`, because `timedOut` and the check at
  `internal/sandbox/microsandbox.go:203` look only at `ctx.Err()`.
  `Builder.Attempt` treats `ErrTimeout` as `Failed` ("The job ran out of
  time"), so the scheduler adds a try and requeues the task. The
  scheduler never checks `ctx.Done()`, so it starts new attempts at
  once with the cancelled context. Each one fails right away until a
  task reaches `task_tries`. The run then stops with "task N failed 3
  tries … ran out of time". `run.json` keeps the used-up tries, and
  `Start` carries them over. So after one Ctrl-C, each task that was
  running or queued gets only one try ("try 4 of 3") when the run
  resumes. No test covers a cancelled context.
- **Fix**: Return `stopped(ctx.Err())` from `Attempt` when the parent
  context is done, before the `ErrTimeout` branch. Have `Schedule` start
  no new attempts once `ctx.Err() != nil`. Add a test that cancels the
  context during a run.

### Bug: A failed push after the fragment commit makes the resumed run verify again, or fail

- **Where**: `cmd/kobo/run.go:214`, `internal/factory/verify.go:497`,
  `internal/factory/pr.go:219`
- **What**: `run.Verified` is set to HEAD before the PR writer runs.
  The PR writer then commits a changelog fragment, which moves HEAD.
  Suppose `make push YES=1` or `gh pr create` then fails, for example
  because of the network or gh auth. The run is marked failed. On
  `kobo run` again, `run.Verified != head`, so `Rounds` runs. Two
  cases follow:
  - Verification passed in the last allowed round
    (`Round == verification_rounds`). The check at `verify.go:497`
    returns "verification failed 3 rounds". The work item passed, but
    it is stuck until someone raises `--verification-rounds`.
  - Otherwise, a whole new round of make ci, verifier and reviewer runs
    on a commit that only added kobo's own fragment.
- **Fix**: After a fragment commit, update `run.Verified` to the new
  HEAD and save it, or treat a HEAD whose only change since `Verified`
  is the fragment as verified.

### Bug: An eval that errors becomes a failed eval and a fix task

- **Where**: `cmd/kobo/run.go:306`, `internal/factory/verify.go:312`
- **What**: The `Eval` closure returns `runEval(...) == 0, nil`, so an
  error is never returned. Exit 1 covers both "score below threshold"
  and errors such as a snapshot build failure, a missing secret or a
  failed report write, as the closure's own comment says. A scenario
  that hits the usage limit or a VM error gets no verdicts, so it
  scores 0 (`scoreScenario`), and the skill fails. `evals()` then
  commits that report as the current one, adds a "Fix what the eval of
  skills/x found" task for a skill that may be fine, and does not wait
  for the limit to reset, unlike the builder, verifier and reviewer.
  Sometimes no report is written, for example when the snapshot fails.
  Then `commitPaths` runs `git add` on a results folder that may not
  exist, and fails with a pathspec error that hides the cause.
- **Fix**: Call the eval runner as a function that returns
  `(passed, err)`, and pass errors and usage limits back as errors (or
  `ErrLimit`), not as a failed eval.

## Suggestions

- `internal/factory/approve.go:119`: `strings.Replace` needs exactly
  `status: Draft\n`, but `FindSpec` accepts `status:Draft`,
  `status: Draft ` or CRLF line endings. With any of those, Approve
  prints "its status is Implementing" and commits a spec that is still
  Draft, or fails with "nothing to commit". Rewrite the parsed line
  instead.
- `internal/factory/approve.go:172`: a Risks section with no list items
  passes when its prose has the word "none" anywhere, such as "None of
  these were tested". Consider requiring a section whose only text is
  "None".
- `internal/factory/schedule.go:111`: tries carried over from a stopped
  run print "try 4 of 3". Either reset the tries of a task that used
  them all when a run resumes, or say in the output that a resume gives
  one more try.
- `internal/factory/verify.go:90`: `make ci` bundles the repository
  while `evals()` may be committing reports in the same repository, so
  the commit that make ci checks depends on timing. Bundle before the
  evals start, or run make ci after them.
- `internal/factory/build.go:69`: the job-log error goes to
  `fmt.Printf`, not to the run's output writer like the rest of the
  package.
- `internal/factory/apply.go:257` and `apply.go:321`: matching
  `"exit status 1"` in the error text is fragile. `errors.As` with
  `*exec.ExitError` and `ExitCode() == 1` says the same thing more
  safely.

Summary: three bugs in `kobo run`. A Ctrl-C uses up every task's
tries. A push that fails after the fragment commit forces a new
verification, which can fail on the last round. An eval error is
reported as a failed skill.
