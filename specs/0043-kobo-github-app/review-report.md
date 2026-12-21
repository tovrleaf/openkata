# Review

## Findings

### Bug: a fetch failure after a successful reserve push gives the number back locally

- **Where**: `internal/factory/number.go:117`
- **What**: `Reserve` now pushes the numbered branch, then fetches it
  and sets the upstream before it sets `reserved = true`. If the push
  succeeds and that fetch or the `git config` call fails (a network
  drop, say), `Reserve` returns an error. The deferred rename then
  turns the local branch back into `<type>/<slug>`, but the remote
  already holds `<type>/NNNN-<slug>`. The next `kobo number` finds
  the name taken and reserves N+1. Number N is left behind on GitHub
  as an orphan branch that no work item owns.
- **Fix**: Set `reserved = true` as soon as the push succeeds. Then
  report a fetch or upstream failure as a warning, or return it
  without renaming the branch back.

### Weak test: `AppPublisher` has no test

- **Where**: `internal/factory/pr.go:704`
- **What**: `AppPublisher.Push` replaces `make push YES=1` with three
  steps: an app push, a fetch from `origin` and a hand-written
  upstream config. `AppPublisher.Create` replaces `gh pr create` by
  reading the body file and calling `CreatePR`. No test runs either
  method. `pr_test.go` uses `fakeGitHub`. `ghapp_test.go` tests
  `App.Push` and `App.CreatePR` only. A wrong fetch refspec, a
  missing upstream after `kobo push`/`kobo run`, or an unread body
  file would all still pass. `kobo push` (`pushBranch`) is tested
  only on the paths that refuse to push.
- **Fix**: Add a test that builds an `AppPublisher` with an `App`
  pointing at a bare repo as `PushURL` and an `httptest` API. It
  should check that `Push` leaves `@{upstream}` at `origin/<branch>`
  and that `Create` sends the body file's contents.

## Suggestions

- `cmd/kobo/number.go`: `loadApp` runs before `Reserve`, so
  `kobo number` on a branch that already has a number now fails when
  the app is not set up, though it would push nothing. Load the app
  lazily inside the push function, or check for a numbered branch
  first.
- `internal/ghapp/ghapp.go`: the token stays in the environment of
  the whole `git push`, so a `pre-push` hook can read
  `OPENKATA_APP_TOKEN`. Think about mentioning this in the docs. You
  could also run the push with `--no-verify` or `core.hooksPath`
  cleared, if hooks do not matter here.
- `internal/ghapp/ghapp.go`: `CheckRewrite` uses a plain prefix match
  for `insteadOf` and `pushInsteadOf` together. That is a little
  stricter than git's longest-match rule, which is safe. Add a comment
  saying so, so that no one "fixes" it later.
- `web/docs/architecture/kobo.md`: the branch also adds new sections
  and diagrams that have nothing to do with the GitHub App: the
  `kobo status` diagram, the concurrency chart, "Verification and
  review", and the swap of `vm.svg` for `task.svg`. Think about
  moving them to their own pull request, to keep this one focused.
- `infra/protect-main.sh`: the ruleset body repeats the name that
  `NAME` holds. Build the body from `NAME`, for example with `jq`, so
  the two cannot drift apart.
- `.agents/skills/kobo-plan/SKILL.md`: the rewrapped bullet ends a
  line early, at "Then make". Rewrap the paragraph.

Two findings: a reserve that loses its number when the fetch after a
push fails, and the new `AppPublisher` with no tests.
