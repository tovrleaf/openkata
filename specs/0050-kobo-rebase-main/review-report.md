# Review

## Findings

### Regression: `kobo push` now overwrites commits on origin

- **Where**: `internal/factory/pr.go:349`
- **What**: `AppPublisher.Push` reads the branch's hash with
  `git ls-remote origin` and passes that hash to
  `--force-with-lease` on the very next line. The lease therefore
  always matches what origin holds, so the push becomes a plain force
  push. It is refused only if origin changes in the few milliseconds
  between the two calls. Before this branch, a push that was not a
  fast-forward was refused. Example: someone pushes a fix to the open
  PR branch on GitHub, then `kobo push` (or `/finish`, which uses
  it) runs from a checkout that lacks that commit. The commit is gone
  from origin. I reproduced this with git: a plain push was rejected
  as non-fast-forward. The same push with
  `--force-with-lease=refs/heads/feat:<hash from ls-remote>` replaced
  `human fix` with the local commit. This also breaks the AGENTS.md
  promise that `/finish` "never force pushes".
- **Fix**: Take the lease from what kobo last knew, the
  `refs/remotes/origin/<branch>` tracking ref (empty when it does not
  exist), not from a fresh `ls-remote`. Or force only from `kobo run`
  after its own rebase, and keep `kobo push` a plain push.

### Weak test: the sync before each round is not tested

- **Where**: `internal/factory/verify.go:536`, `cmd/kobo/run.go:215`
- **What**: No test calls `RoundsSynced` with a non-nil `sync`. Every
  existing test goes through `Rounds`, which passes `nil`. No test
  covers the `sync` closure in `build` either. That closure sets
  `run.Base` and `verifier.Base` and adds the resolve task on a
  conflict. These failures would all go unnoticed:
  - the sync call is dropped from the loop
  - a sync error does not stop the run
  - the sync runs after the build instead of before it
  - `verifier.Base` is never set, so every `Verify` fails with "the
    verifier has no base hash"
- **Fix**: Add a `RoundsSynced` test that records the order of sync,
  build and verify calls across two rounds, and checks that a sync
  error returns before the build. Cover the base and resolve-task
  wiring by extracting the closure into a function you can test.

## Suggestions

- `internal/factory/resolve.go:396`: `leftMarkers` and the task's
  "Done when" check only `<<<<<<< ` and `>>>>>>> ` lines, but the
  intro asks the builder to remove `|||||||` and `=======` lines too.
  A builder that leaves a stray `|||||||` line, which diff3 style
  produces, gets the commit accepted. Checking `||||||| ` is safe,
  even though `=======` is not because of setext headings.
- `internal/factory/resolve.go:357`: Details wraps `git log -p` output
  in a ```` ```diff ```` fence. A conflicted Markdown file whose diff
  holds a ```` ``` ```` line closes the fence early and breaks the
  tasks.md rendering. A longer fence (four backticks) avoids this.
- `internal/factory/verify.go:231`: the late `make ci` runs with the
  current `run.Round`, so it overwrites `ci-round-N.log` from the round
  that passed. A distinct name such as `ci-rebase-N.log` keeps both.
- `internal/factory/pr.go:349`: the `ls-remote origin` runs as the
  user, without the `GIT_TERMINAL_PROMPT=0` and `BatchMode` settings
  that `Sync` uses. With an HTTPS origin and no credential helper, it
  can wait for a password.
- `cmd/kobo/run.go:340`: when the late sync sends the run back after
  the last allowed round passed, `RoundsSynced` stops at once with
  "verification failed 3 rounds". That message is misleading, because
  no round failed. Neither the resolve task nor the fix task gets
  built. A message that names the rebase would help.
- `internal/factory/verify.go:511`: `Rounds` is now used only by tests.
  The tests could call `RoundsSynced(..., nil, ...)` instead, and the
  wrapper could go.

Summary: two findings. The new lease turns `kobo push` into a force
push that can drop commits on origin, and the per-round sync wiring
has no test.
