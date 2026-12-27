# Review

## Findings

None.

## Suggestions

- `internal/factory/pr.go:357`: the lease comes from
  `refs/remotes/origin/<branch>`. When that ref is stale because the
  branch was deleted on GitHub, for example after a closed pull request,
  git refuses the push as `(stale info)`. kobo then says the branch
  "changed since kobo read it" and asks for a rebase onto an
  `origin/<branch>` that no longer exists. Name that case in the
  message, or suggest `git fetch --prune` there.
- `internal/factory/resolve.go:119`: `leftMarkers` rejects any line in
  the Boundary that starts with `<<<<<<< `, `||||||| ` or `>>>>>>> `.
  A file that holds such lines on purpose, such as a test fixture for
  this feature, can never pass the resolve task. Few files do this, but
  the builder's feedback could say how to get out of it.
- `internal/factory/state.go:40`: `Run.Base` is saved to the state
  file, but nothing reads it back from disk. Each sync sets it again
  before it is used. `TestRunKeepsBase` tests a round trip that no code
  path needs. Keep the field in memory only, or say why it is saved.
- `internal/factory/verify.go:511`: `Rounds` is now called only from
  tests. `RoundsSynced` with a nil sync does the same work, so the
  wrapper could go and the tests could call `RoundsSynced`.
- `cmd/kobo/run.go:349`: after the late sync sends the run back to
  the rounds and they pass, no "built and verified, in round N" line
  is printed, as there is after the first pass. `run.Late` also stays
  set for the rest of the run. Both are harmless now, but a reader of
  the log can't see that the run went back to the rounds and passed.
- `cmd/kobo/run_test.go:133`: `TestVerifyAndOpenLateRebase` switches
  on `tt.name == "moved, make ci passes"` in two places. A `newHead
  bool` field in the table would make the special case explicit.
- `.agents/skills/kobo-verify/SKILL.md:24` and
  `.agents/prompts/kobo-verify-spec.md:21` still say `make ci
  BASE=main`. The verifier's `ci.md` now says `make ci BASE=<hash>`.
- `AGENTS.md`: the Git and factory sections describe `kobo run`'s push
  as one plain push, approved by `kobo approve`. It can now replace a
  rebased branch on `origin` with `--force-with-lease`. A line there
  would match `web/docs/architecture/kobo.md`, since AGENTS.md asks
  agents to explain a force push before making one.

No blocking findings: the sync, resolve-task, late-rebase and lease
push changes behave as written, and the `cmd/kobo` and
`internal/factory` tests pass.
