# Review

## Findings

### Bug: kobo run cannot stop during the eval stage

- **Where**: `internal/factory/verify.go:280` (`v.Eval(ctx, …)`),
  `cmd/kobo/run.go:278` (`evalSkill(...)`),
  `internal/evals/runner.go:205` and `internal/evals/judge.go:205`
  (`context.Background()`), `cmd/kobo/eval.go:250`
  (`sandbox.NewMsb`)
- **What**: `kobo run` catches SIGINT and SIGTERM with
  `signal.NotifyContext`, so the process no longer exits on Ctrl-C
  and relies on `ctx` to stop. The `Eval` hook drops that `ctx`:
  `evalSkill` takes no context, and the eval runner and judge call
  `Sandbox.Run(context.Background(), …)`. When a round reaches the
  stale-eval step and the user presses Ctrl-C, or `kill` sends
  SIGTERM, every scenario still runs its agent and judge VMs to the
  end, and retries a throttled one. That can take up to
  `evals.timeout` per VM, and the eval report is then committed.
  The eval VMs also come from `sandbox.NewMsb`, not
  `NewNamedMsb(…, prefix)`. If the process is then killed with
  SIGKILL, the next `kobo run` does not remove them with
  `RemoveNamed`, which it does for every other VM it starts. The
  builder, verifier, reviewer and PR writer all stop on `ctx`, and
  `TestBuilderCancelled` covers the builder, but no test covers
  stopping during an eval.
- **Fix**: Pass `ctx` through `evalSkill` into `Runner.Run`,
  `runAgent` and the judge. In `kobo run`, give the eval sandbox the
  run's VM name prefix. Add a test that cancels during an eval.

### Regression: a zero in the evals settings hangs or breaks kobo eval

- **Where**: `internal/settings/settings.go:135` (`Load`),
  `cmd/kobo/eval.go:287` (`evalConfig`),
  `internal/evals/runner.go:48`
- **What**: The old runner's `setInt` kept the default when a
  `.openkata-eval.yaml` value was 0. `settings.Load` now takes every
  value as written and checks none of them. With
  `evals: { concurrency: 0 }` in `openkata.yaml`, `Runner.Run`
  creates an unbuffered semaphore, `make(chan struct{}, 0)`. Every
  scenario goroutine then blocks on `sem <- struct{}{}`, and
  `kobo eval`, or the eval step of `kobo run`, hangs. A negative
  value panics in `make`. `evals.threshold: 0` lets every eval pass,
  and `evals.timeout: 0s` gives `context.WithTimeout(ctx, 0)`, so
  every VM times out at once. The factory has the same gaps:
  `factory.job_timeout: 0s` fails every job, and
  `verification_rounds: 0` stops after the first build without
  verifying it.
- **Fix**: Have `settings.Load` reject a count or duration below 1,
  naming the key, as `kobo run` already does for its flags. Or keep
  the default for 0, as the old runner did. Add a settings test for
  it.

### Regression: eval-start.sh can no longer run an eval

- **Where**: `.agents/skills/openkata-eval-runner/scripts/eval-start.sh:8`
- **What**: The script runs `make eval-local "skills/${name}"` with no
  `MODEL`. Before this branch, `bin/openkata-eval` got the model from
  `OPENKATA_EVAL_MODEL` or `.openkata-eval.yaml`. `kobo eval` now
  ignores both and only warns about them. `evalConfig` also does not
  read `evals.model`. So the script always stops with "error: no
  model: pass --model". The branch updated the skill's `SKILL.md`
  to pass `MODEL=<model>`, but not this script.
- **Fix**: Have the script take the model as an argument and pass
  `MODEL=…`, or default it to `evals.model`, or remove the script if
  nothing uses it.

## Suggestions

- `internal/factory/schedule.go`: a task that used up its tries gets
  one more try each time the run resumes, and the log prints "try 4
  of 3". Say that this is intended, or reset the tries on resume and
  print it.
- `internal/factory/state.go`: `Run.Alive` checks only that the PID
  exists. After a reboot, a reused PID makes `kobo run` refuse with
  "a run is in progress" and makes `kobo status` show the item as
  building. Recording the process start time, or a lock file, would
  avoid this.
- `internal/factory/approve.go`: `strings.Replace(spec, "status:
  Draft\n", …)` does nothing when the status line has trailing spaces
  or CRLF, which `FindSpec` accepts because it trims. `Approve` then
  commits and reports Implementing while the file still says Draft,
  and `kobo run` refuses. Check that the replace changed the file.
- `internal/factory/build.go`: `Attempt` reports job-log errors with
  `fmt.Printf` to the process stdout, while the other roles write to
  their `Out`. Give `Builder` an `Out` writer too.
- `internal/factory/verify.go`: `fixTask` puts the `make ci` output
  in a fenced `text` block. Output that holds a ``` line ends the
  fence early in the rendered `tasks.md`. Use a longer fence.

Three findings: an eval in `kobo run` ignores cancellation, zero
values in the settings are accepted unchecked, and `eval-start.sh`
can no longer pass a model.
