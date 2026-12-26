# Review

## Findings

None.

## Suggestions

- `cmd/kobo/run.go`: `hasOpenPR` runs `gh pr list` before any build
  and fails the whole run when `gh` fails, for example with no network
  or no `gh` login. Before this change, `kobo run` needed `gh` only at
  the PR step. A clearer error would help, such as one that names `gh`
  and says the run checks for an open pull request. Or the run could
  treat the failure as "no pull request" and print a warning
- `cmd/kobo/run.go`: `run.Late` is set in the late loop and never
  cleared. It is not saved, so it does no harm now. Clearing it after
  `rounds` returns would keep the field true to its comment ("set
  while the rounds run again")
- `internal/factory/verify.go`: `Rounds` is now called only from
  tests, and production calls `RoundsSynced`. Either move the tests to
  `RoundsSynced` with a nil sync and drop the wrapper, or keep it on
  purpose
- `internal/factory/resolve.go`, `internal/factory/verify.go`:
  `AddResolveTask` and `AddRebaseFixTask` repeat the same steps: read
  the plan, add a task, write the plan, commit it. One helper that
  takes the title, the fields and the message would remove the copy
- `internal/factory/resolve.go`: `leftMarkers` rejects any line in
  the Boundary files that starts with `<<<<<<< `, `||||||| ` or
  `>>>>>>> `. A file that shows conflict markers on purpose, such as
  a doc with a sample in a code block, could never pass a resolve
  task. This is rare. A sentence in the task's Details would warn the
  builder
- `cmd/kobo/run.go`: when the late rebase moves the branch and
  `make ci` passes, the verifier and reviewer reports in the spec
  folder still describe the old base. The docs say this on purpose.
  A line in the PR description, saying that the branch was rebased
  after verification and only `make ci` ran again, would tell
  reviewers

The branch is sound: the sync, the resolve task, the late rebase and
the lease push are covered by tests that pass, and I found no
blocking issue.
