# Review

## Findings

### Bug: the cmd/kobo test package does not compile

- **Where**: `cmd/kobo/run_test.go:135` and `cmd/kobo/approve_test.go:93`
- **What**: Both files are in package `main`, and each declares
  `fakeHerdr`, with different signatures. `go test ./cmd/kobo/` and
  `go vet ./cmd/kobo/` fail with `fakeHerdr redeclared in this block`.
  The calls at `run_test.go:174`, `:184` and `:194` then fail with
  `not enough arguments`. No test in `cmd/kobo` runs. The new tests for
  approve, number, status, watch and notifyPlanner check nothing. The
  tests that were already there check nothing either.
- **Fix**: Rename one of the helpers, for example `fakeRunPane` in
  `approve_test.go` and `fakePlanner` in `run_test.go`, and update its
  callers.

### Bug: kobo approve from a subfolder does not switch the kobo run pane

- **Where**: `cmd/kobo/approve.go:116`
- **What**: `follow` looks up the kobo run pane with `cwd`, which is
  the output of `os.Getwd()`. `scripts/worktree.sh` labels the
  terminals with `openkata.worktree=<worktree root>`. Run
  `kobo approve` from a subfolder of the worktree, such as
  `specs/0044-x`, inside Herdr. `Terminal` then finds no match and
  returns `""` with no error. The pane keeps running
  `kobo status --watch`, and approve prints only "Follow it with:
  kobo watch", with no warning. `runNumber` avoids this by resolving
  `rev-parse --show-toplevel` first, and `build` uses that root for
  `notifyPlanner`.
- **Fix**: Resolve the worktree root with
  `git rev-parse --show-toplevel` and pass it to
  `a.herdr.Terminal`. Add a test that calls `follow` from a
  subfolder.

## Suggestions

- `internal/factory/state.go`: `Start` takes the lock before it saves
  the new `run.json` with the new `LogOffset`. A `kobo watch` that
  starts in that gap reads the previous run's offset and prints that
  run's lines. The 300 ms pause in approve makes this unlikely, but
  saving `run.json` before `follow` checks `Running` would close the
  gap. Another fix is to have `Watch` wait until the run's PID matches
  the lock holder.
- `cmd/kobo/approve.go`: approve now builds `bin/kobo` from the main
  checkout, whatever branch or uncommitted changes that checkout
  holds. Approve now also needs `go` on the PATH, which it did not
  need before. Consider printing which checkout the binary came
  from. When the build fails, approve could fall back to
  `os.Executable()` and still start the run.
- `cmd/kobo/approve.go`: when `a.start` fails, the error message does
  not say that the plan is already approved and committed. The build
  failure message does say so. Say it in both places.
- `web/docs/architecture/kobo.md`: the table says approve "builds
  `bin/kobo`, commits the plan". The code commits first and builds
  after, which is the order the build error message relies on.
- `scripts/worktree.sh`: `open_two` and `open_space` repeat the
  `prepare`, branch and name steps. A shared helper would keep the two
  layouts from drifting apart.
- `cmd/kobo/run.go`: `notifyPlanner` types the message into the
  planner's Claude session with `hc send`, which presses Enter. If the
  user is typing in that pane at the time, the message mixes with
  their text. Note this in `HERDR.md`.

Two findings: the `cmd/kobo` tests do not compile, and the kobo run
pane is looked up from the working directory instead of the worktree
root.
