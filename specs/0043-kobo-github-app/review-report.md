# Review

## Findings

### Weak test: the fetch after the app's push in Reserve is untested

- **Where**: `internal/factory/number_test.go:39` (`pushTo`), covering
  `internal/factory/number.go:117`
- **What**: `Reserve` now pushes to the app's URL instead of
  `origin`, so it fetches the branch and sets the upstream itself. The
  test helper `pushTo` pushes to the remote by name (`git push origin
  ...`), which updates `refs/remotes/origin/<name>` as a side effect.
  `TestReserve` therefore passes even when the fetch is gone. I
  replaced the fetch condition with `if false` in a copy of the tree,
  and `go test ./internal/factory -run Reserve` still passed. In real
  use, without that fetch the branch would have
  `branch.<name>.merge` set but no `origin/<name>` ref, and
  `@{upstream}` would fail.
- **Fix**: Make `pushTo` push to the bare repository's path (as
  `appPublisherFixture` does with `PushURL: bare`), not to the remote
  name. The upstream check in `TestReserve` then covers the fetch.

## Suggestions

- `internal/factory/pr.go:882`: `AppPublisher.Push` returns an error
  when the fetch from `origin` fails, even though the push as the app
  has already succeeded. `PullRequest.Open` then stops before
  `Create`, and the next `kobo run` writes the PR description again in
  a new VM. `Reserve` only warns in the same situation. Consider
  warning here too, or at least not failing the PR step on the fetch.
- `cmd/kobo/push.go:213`: `kobo push` has no way to force-push. The
  docs now say to use `kobo push` and never `make push` once a kobo
  PR is open. A branch that was rebased or amended after the PR
  opened therefore has no supported way to update. A
  `--force-with-lease` flag, or a doc line on what to do in that
  case, would close the gap.
- `infra/protect-main.sh:429`: the ruleset name appears twice, in
  `NAME` and again inside the JSON body. If one is edited without the
  other, the lookup misses and the script creates a second ruleset.
  Build the body with `jq --arg name "${NAME}"`, or substitute it in.
- `infra/protect-main.sh`: the script no longer touches the old
  classic branch protection that the previous version set
  (`enforce_admins: true`). On a repository where that protection is
  still active, it sits beside the new ruleset. Say so in
  `infra/README.md`, or delete the old protection.
- `web/docs/architecture/kobo.md`: the new diagrams and sections for
  status, concurrency, and verification and review (`status.svg`,
  `concurrency.svg`, `verify.svg`, `task.svg`, which replaces
  `vm.svg`) have nothing to do with the GitHub App. They might read
  better as their own pull request.
- `scripts/ci.sh:60`: excluding `specs/*/brief.md` from the
  clear-writing check is also unrelated to the app. Mention it in the
  PR description so reviewers know why it is there.
- `web/docs/architecture/kobo.md` ("The GitHub App"): one line runs
  past 80 characters ("keeps the common rule for
  `https://github.com/` from matching. So kobo checks..."). The same
  happens in `web/docs/contributing/conventions.md:100`. Rewrap both.

One weak test to fix; the GitHub App push path is otherwise sound,
and the build, vet and the changed packages' tests pass.
