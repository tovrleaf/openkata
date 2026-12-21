# Review

## Findings

None.

## Suggestions

- `internal/factory/pr.go:882`: `AppPublisher.Push` returns an error
  when the fetch from `origin` fails after the push succeeded. The pull
  request then does not open, and the error says "pushing" though the
  push went out. `Reserve` treats the same fetch failure as a warning
  (`internal/factory/number.go:699`). Treat it the same way here, so
  that an `origin` the host cannot fetch from does not block the pull
  request.
- `cmd/kobo/number.go:108`: `kobo number` now loads and checks the app
  before `Reserve` looks at the branch. On a branch that has a number
  already, which needs no push, it still fails when the app is not set
  up. Check the app only when a push is coming, or say in the usage
  text that the app is always needed.
- `cmd/kobo/run.go:149`: no test shows that `kobo run` stops before any
  VM work when the app is not set up, or that a verified run resumes at
  the pull request step once the app is set up, as `kobo.md` says.
  `TestPushAndNumberStopWithoutApp` covers `push` and `number` only.
- `internal/ghapp/ghapp_test.go`: the push tests push to a local bare
  repository, so the credential helper that hands git the token never
  runs. A test that runs `git credential fill` with the same
  environment would pin it. By hand, the helper answers with the token
  and the empty `credential.helper` resets URL-scoped helpers too.
- `cmd/kobo/push.go:213`: `kobo push` cannot force-push, so a branch
  rebased after review cannot be pushed as the app. If that is on
  purpose, say so in the "The GitHub App" section of `kobo.md`.
- `web/docs/architecture/kobo.md:150`, `:164` and
  `web/docs/contributing/conventions.md:101`: new prose lines run past
  80 characters, against the markdown-style rule.
- `web/docs/architecture/kobo.md`: the branch also adds the `kobo
  status`, "Spec numbers" and "Verification and review" sections and
  four new diagrams, and swaps `vm.svg` for `task.svg`. These do not
  relate to the GitHub App. They read well, but a separate pull request
  would keep this one focused. The same goes for the `brief.md`
  exclusion in `scripts/ci.sh`.
- `.agents/skills/kobo-plan/CHANGELOG.md:10`: the new line describes a
  change to existing behaviour, so it belongs under "Changed", not
  "Added".

The GitHub App push and pull request path is sound, and its tests
pass: no blocking findings, eight suggestions.
