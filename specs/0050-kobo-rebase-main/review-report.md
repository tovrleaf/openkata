# Review

## Findings

### Bug: the lease error tells the user to fetch, and the next run overwrites origin

- **Where**: `internal/factory/pr.go:362`
- **What**: Someone pushes commit X to `origin/feat`, and no pull
  request is open yet. `kobo run` rebases, and the lease push is
  refused, which is correct. The error then says "fetch it and run
  again". The user runs `git fetch`. This moves
  `refs/remotes/origin/feat` to X but does not bring X into the local
  branch. On the next `kobo run`, `hasOpenPR` is false and `Sync`
  rebases onto `origin/main` only. The lease now expects X, so
  `--force-with-lease` succeeds and X is lost from origin. A lease
  protects nothing when the advice is to update the tracking ref
  without merging. I checked with git that an empty lease against an
  existing branch also fails with `(stale info)`, so this message
  shows in that case too.
- **Fix**: Tell the user to bring the commits on `origin/<branch>`
  into the local branch first, for example by rebasing onto
  `origin/<branch>` or merging it. Do not suggest a plain fetch. The
  doc paragraph at `web/docs/architecture/kobo.md:121` should say the
  same.

### Weak test: no test covers the untracked-file clash in Sync

- **Where**: `internal/factory/sync.go:60-82`
- **What**: `Sync` refuses to rebase when an untracked file has the
  same path as a file that `origin/main` adds. No test covers this
  path. I ran an extra test on a copy of the package, and the check
  works today: it names `new.txt` in its error. But if the
  `--diff-filter=A` range or the `ls-files` flags break, every test still passes. The rebase
  would then fail halfway and report the generic "rebase onto
  origin/main by hand" error.
- **Fix**: Add a case to `sync_test.go`. Add `new.txt` on origin
  through `advance`, and write an untracked `new.txt` in the clone.
  Then check that the error names the file and HEAD has not moved.

## Suggestions

- `internal/factory/state.go:40`: `Run.Base` is saved to the state
  file, but nothing reads it back from a loaded run. Each sync sets it
  again. `TestRunKeepsBase` tests a round trip that no code uses.
  Either drop the JSON tag, or use the saved base, for example in
  `kobo status`.
- `internal/factory/verify.go:511`: `Rounds` now has no caller outside
  the tests. Point the tests at `RoundsSynced` with a nil sync and
  remove the wrapper, or note that it stays only for the tests.
- `internal/factory/resolve.go:106-136`: `leftMarkers` rejects any
  line in the Boundary that starts with `<<<<<<< `, `||||||| ` or
  `>>>>>>> `. A doc or test fixture that shows a conflict on purpose
  would then make the resolve task fail on every try. Compare the
  marker lines against the base tree, or flag only lines that the
  task added, to remove this edge case.
- `cmd/kobo/run.go:155`: `hasOpenPR` now runs `gh pr list` before any
  VM starts, so a `gh` that is offline or logged out stops every run
  at once. Before this change, `gh` was first needed at the PR step.
  This is reasonable, since the PR step needs `gh` anyway, but the
  doc could mention it.
- `cmd/kobo/run.go:287`: `keepBase` reads the local `origin/main`
  without a fetch. If that ref does not exist, the error is a bare git
  error. A message that names the missing ref would help.
- `cmd/kobo/run_test.go`: `TestVerifyAndOpenLateRebase` changes its
  sync with `if tt.name == "moved, make ci passes"`. A field on the
  test case, such as `newHead bool`, would be easier to follow than
  matching on the name.

The rebase, resolve-task and late make ci flow holds together, and
the package tests pass. Two findings: the lease error gives advice
that leads to overwriting origin, and the untracked-file check has no
test.
