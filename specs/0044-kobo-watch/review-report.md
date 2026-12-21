# Review

## Findings

### Weak test: the run lock's retry has no test

- **Where**: `internal/factory/state.go:132`
- **What**: `lockRun` now retries for `lockWait` while another
  process holds the lock. The retry is there for the shared lock of a
  `Running` check, from `kobo approve` or `kobo watch`. Without it,
  `kobo run` could refuse to start. No test covers it. `TestWatch` takes the
  lock in-process through `held`, and the `follow` tests replace
  `running` with a fake. Remove the loop and every test still passes.
  Yet `kobo run` would then fail with "a run is in progress" when
  `kobo watch` polls just as it locks.
- **Fix**: Set `lockWait` short in a state test. Hold a `LOCK_SH`
  on the lock file for less than `lockWait`, and check that `Start`
  succeeds. Add a second case where the lock stays held
  past `lockWait`, and check that `Start` refuses.

## Suggestions

- `cmd/kobo/approve.go:103`: a run that takes the lock and fails
  between two polls is never seen as running. One example is
  `openkata.yaml` failing to load, outside Herdr where
  `notifyPlanner` returns at once. `kobo approve` then prints
  "kobo run did not start", exits 1 and leaves the pane on
  `kobo status --watch`, even though the run started and failed.
  The log tail shows the real error, but the message is wrong.
  Checking whether `run.json` has a new PID, or a stage past the
  start, would tell the two cases apart.
- `cmd/kobo/run.go:293`: `run.Stopped` can hold newlines, as in
  "the plan is not ready:\n  ...". `hc send` pastes the text and
  presses Enter, so a multi-line message may reach Claude in
  pieces. Joining the lines before sending would avoid that.
- `internal/herdr/herdr.go:19`: `PaneShell` is never used in Go. The
  only label set to "shell" comes from `scripts/worktree.sh`.
- `internal/herdr/herdr.go:61`: the `terminal` fallback in `listed`
  and the object form in `parseList` cover output shapes of `hc ls`
  that no code here shows to exist. Keep them only if `hc` really
  prints them.
- `cmd/kobo/status.go:76`: `--watch` writes read errors to stderr
  right after clearing the screen. The next clear erases them after
  10 seconds, so a lasting error just flickers. Printing it under the
  time line on stdout would keep it in view.

One finding: the lock-retry change is untested. The rest of the code
is sound, and the tests pass.
