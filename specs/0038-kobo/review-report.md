# Review

## Findings

### Bug: the plan check accepts tasks that the run cannot finish

- **Where**: `internal/factory/tasks.go:261` (`Plan.Check`), with
  `internal/factory/schedule.go:93` and `internal/factory/apply.go:347`
- **What**: `Check` asks each task for a Depends line and a Boundary,
  but not for a Status line or a known status. Take this plan:

  ```markdown
  ### 1. Do it
  - **Depends**: None
  - **Boundary**: `a.go`

  ### 2. Other
  - **Status**: pending
  - **Depends**: None
  - **Boundary**: `b.go`
  ```

  `Check()` returns no problems, so `kobo approve` and `kobo run`
  accept the plan (I ran this against a scratch copy of the package).
  Task 1 has status `""`. The scheduler queues it and a builder VM
  runs. Then `markDone` calls `SetStatus`, which fails with "task 1 has
  no Status line". The attempt ends as Stopped, and the whole run stops
  after the paid VM job. Task 2's `pending` (lowercase) is not
  `Pending`, so `Schedule` puts it in `done`. It is never built, and the
  tasks that depend on it start without it. Nothing reports this.
- **Fix**: Have `Check` report any task that has no Status line or a
  status other than Pending, Done, Deferred or Dropped. `kobo approve`
  and `kobo run` both call `Check`, so they would both refuse such a
  plan.

### Bug: `factory.roles.planner` has no effect

- **Where**: `internal/settings/settings.go:44`, `openkata.yaml:12`,
  `web/docs/architecture/kobo.md:106`, `cmd/kobo/new.go:67`
- **What**: The settings, the committed `openkata.yaml` and the Kōbō
  page all list a planner role with a harness and a model. No code
  reads `Roles.Planner` except to check that its harness name is
  known. `kobo new` prints `claude "$(cat <brief>)"`, and
  `scripts/worktree.sh open` runs `claude <brief>`. Neither passes a
  model. Set `planner.model` to `claude-sonnet-5-5` and the planning
  session still starts on the user's default model.
- **Fix**: Pass the planner's model to the session that `kobo new`
  prints and that `worktree.sh open` starts, for example with
  `--model`. If the setting is not meant to do anything, remove it from
  the settings, `openkata.yaml` and the docs.

## Suggestions

- `internal/factory/verify.go` (`Rounds`): a resumed run that already
  used its last round builds the pending fix tasks, commits them, and
  only then stops with "verification failed N rounds". The test treats
  this as intended. Still, check the round limit before you build, or
  name `--verification-rounds` in the error. Either way, nobody pays
  for builds that no round will verify.
- `internal/factory/schedule.go`: a task that failed its last try gets
  exactly one more try on resume and prints "try 4 of 3". Say in the
  output or the docs that a resume gives one more try, or reset that
  task's count on resume.
- `internal/factory/status.go` (`phase`): a run that was killed while
  `building` or `verifying` shows as `approved`, because its process is
  dead and its stage is neither failed nor verified. Show such a run as
  `stopped` or `failed`.
- `internal/factory/approve.go`: `Approve` changes the status by
  replacing the exact text `status: Draft\n`. `FindSpec` trims spaces,
  so with a trailing space or CRLF line endings the spec is read as
  Draft but not rewritten. The commit then holds a Draft spec, and
  `kobo run` refuses it. Rewrite the line that `FindSpec` matched.
- `internal/factory/pr.go`: the PR writer may change any file under
  `.changes/`, not just `FragmentPath(branch)`. Allow only the branch's
  own fragment.
- `internal/factory/pr.go` (`CheckDescription`): when the reviewer is
  turned off, an old `review-report.md` from an earlier run still makes
  the description require `## Review notes`.
- `internal/factory/build.go:93`: job-log errors go to `fmt.Printf`,
  not to an `Out` writer as in the verifier and the PR writer.
- `internal/evals/scenario.go:101`: the `ParsePath` doc comment now sits
  above `SkillName`, so godoc attaches it to the wrong function.

Two bugs in the plan and settings handling: the plan check accepts tasks
that the run then cannot build, and the planner role setting does
nothing.
