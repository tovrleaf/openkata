# Review

## Findings

### Regression: `kobo push` now overwrites a rewritten branch on origin

- **Where**: `internal/factory/pr.go:350`
- **What**: `AppPublisher.Push` now always passes
  `--force-with-lease=refs/heads/<branch>:<tracking hash>`. Before this
  branch it ran a plain push. `cmd/kobo/push.go:95` uses the same
  publisher, so `kobo push` is now a force push too. Say a user (or
  `/finish`) amends or rebases a commit on a branch whose pull request
  is open, and runs `kobo push`. While `refs/remotes/origin/<branch>`
  still matches origin, the push replaces the remote history. Before,
  git refused it as non-fast-forward. AGENTS.md says `/finish` "never
  force pushes" and that it pushes kobo branches with `kobo push`, so
  that promise no longer holds. The docs mention the lease only for
  `kobo run`. The row for `kobo push` in `web/docs/architecture/kobo.md`
  and its usage text still describe a plain push.
- **Fix**: Give the lease only to the push that `kobo run` makes after a
  sync, through a field on `AppPublisher` or a separate method. Keep
  `kobo push` a plain push. If `kobo push` should
  force with a lease, document that in its usage text, in `kobo.md`
  and in AGENTS.md.

## Suggestions

- `web/docs/architecture/kobo.md`: the lease paragraph says the lease
  hash is "fetched just before the push". The code takes the
  tracking ref from the fetch after the last push and does not fetch
  again before pushing. Fetching first would defeat the lease. The
  code is right, so reword the doc to match it.
- `internal/factory/resolve.go:103`: `markerLine` and the resolve
  task's "Done when" check only for `<<<<<<< ` and `>>>>>>> ` lines.
  Sync rebases with `merge.conflictStyle=diff3`. A builder that deletes
  only the outer markers leaves `|||||||` and `=======` lines, and the
  task still commits. Checking for `||||||| ` too would catch
  that (`=======` alone is common in real text).
- `internal/factory/sync.go` and `SyncBranch`: the resolve task gets
  `Depends: None` and the next number. If fix tasks with Boundary `*`
  are already pending, they run first, on a tree that still has
  conflict markers. Their tests then fail in any package that has a
  marker. Running the resolve task first, or making pending tasks
  depend on it, would spare those tries.
- `internal/factory/verify.go:511`: only tests call `Rounds` now. They
  could call `RoundsSynced` with a nil sync, so the wrapper can go.
- `cmd/kobo/run.go:341`: the `run.Save` after the late-sync loop
  repeats a save that each path through the loop has already made,
  except the path where `make ci` passed. Saving there would make the
  flow easier to follow.

One finding: `kobo push` now force-pushes with a lease. The rest of the
sync and rebase work looks right, and `go test` passes for
`internal/factory` and `cmd/kobo`.
