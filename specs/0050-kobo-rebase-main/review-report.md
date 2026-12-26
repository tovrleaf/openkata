# Review

## Findings

### Bug: the push lease is read just before the push, so it guards nothing

- **Where**: `internal/factory/pr.go:355`
- **What**: With `Lease` set, `AppPublisher.Push` runs `git ls-remote`
  and passes the hash it gets straight to `--force-with-lease`. The
  lease always matches what origin holds at that moment, so the push
  works the same as `--force`. It is refused only when someone pushes
  in the few milliseconds between the two commands. Example: an
  earlier `kobo run` pushed the branch, then `gh pr create` failed or
  the pull request was closed. Meanwhile a teammate pushed a commit to
  the branch on GitHub, for example by accepting a review suggestion.
  The next `kobo run` rebases, takes the new remote hash as the lease
  and overwrites the teammate's commit without a warning. The
  `(stale info)` message never shows in practice. No test covers it,
  since `TestAppPublisherPushLease` only checks pushes that work.
- **Fix**: Take the lease from what kobo last saw of the branch. That
  is `refs/remotes/origin/<branch>`, which `Push` already updates
  after each push. Use an empty lease when that ref is missing. Add a
  test where origin moves ahead of the tracking ref and the push is
  refused.

## Suggestions

- `internal/factory/pr.go`: `Push` runs `ls-remote origin` with the
  user's credentials and without `GIT_TERMINAL_PROMPT=0` or SSH
  `BatchMode`, while `Sync` sets both for its fetch. A remote that
  asks for a password could make the push step hang. Use the same
  environment as `Sync`, or read the hash through the app's push URL.
- `cmd/kobo/run.go`: when the late sync sends the run back to the
  rounds and earlier rounds already used `verification_rounds`,
  `RoundsSynced` fails at once with "verification failed N rounds".
  But the last round passed, and only `main` moved. A message that
  names the rebase would help the user more.
- `internal/factory/resolve.go`: `resolveDetails` puts raw `git log
  -p` output in a ```` ```diff ```` fence inside `tasks.md`. A changed
  Markdown file whose diff holds a ```` ``` ```` line closes the fence
  early, and the rest of the diff then renders as text in the plan.
  A longer fence, such as ```` ```` ````, would avoid it.
- `internal/factory/sync.go`: when a rebase stops with no unmerged
  files, for example on a commit that became empty, the error says
  only "the rebase onto origin/main failed". Adding git's message or
  the commit it stopped on would make the hand rebase easier.
- `internal/factory/verify.go`: `Rounds` is now just a wrapper that
  passes a nil sync to `RoundsSynced`, and only tests call it now. A
  `sync` parameter on `Rounds` would do the same job with one name
  for the loop.

One finding: the push lease protects nothing, so a rerun of `kobo run`
can overwrite commits on origin; the sync and rebase flow is otherwise
sound and well tested.
