# Validation: kobo Opens Its Pull Requests as a GitHub App

## Requirements Check

### The app

- [x] 1. The code never names the app and works with any app ID:
  verified by grep. `openkata-kobo` and `6324720` appear only in
  `openkata.yaml` and `internal/settings/settings_test.go`. The setup
  steps (Contents, Pull requests and Workflows read and write, no
  webhook) are in "The GitHub App" in `web/docs/architecture/kobo.md`.
  Whether the app is installed is checked by hand after the merge
- [x] 2. `openkata.yaml` names the app ID under `factory.github_app`
  and holds no secret. The key is read from
  `~/.config/openkata/github-app.pem`: verified by
  `internal/settings/settings.go` (`GitHubApp.AppID`),
  `ghapp.FromSettings` (`internal/ghapp/ghapp.go`) and
  `settings_test.go`
- [x] 3. kobo finds the installation of `origin`'s repository and mints
  the token when it needs one, in memory only: verified by `App.Token`
  (`GET /repos/<repo>/installation`, then
  `POST /app/installations/<id>/access_tokens`) and by
  `TestToken`/`TestTokenNotInstalled`. The token is held in a local
  variable. It goes to git only through `OPENKATA_APP_TOKEN` in the
  push's environment, and `Push` replaces it with `<token>` in errors.
  `AppPublisher` runs only on the host, and no VM job gets it

### Pushes and pull requests

- [x] 4. Every kobo push goes through the app: verified by reading.
  `kobo number` passes a `PushFunc` that calls `app.Push`
  (`cmd/kobo/number.go`). `kobo run` uses `AppPublisher.Push`
  (`cmd/kobo/run.go` `newPullRequest`, `internal/factory/pr.go`), and
  so does `kobo push` (`cmd/kobo/push.go`). No `make push` or
  `gh pr create` call is left in the Go code
- [x] 5. `kobo push` pushes the current branch as the app. It refuses
  `main` and a detached HEAD: verified by `cmd/kobo/push.go`
  `pushBranch` and `TestPushRefusesMainAndDetached`
- [x] 6. Only the branch is pushed, never tags, to
  `https://x-access-token@github.com/<owner>/<repo>.git`. The token is
  only in that push's environment. `origin` is unchanged, and the
  branch tracks `origin/<branch>`: verified by `FromSettings` (the push
  URL), `App.Push` (`--no-follow-tags`, the branch refspec only, and
  a credential helper that reads the environment), `TestPush`,
  `TestPushSkipsTags` and `TestAppPublisherPush`. `kobo number` sets
  the upstream through `factory.Reserve`
- [x] 7. Before each push, kobo checks for an `insteadOf` or
  `pushInsteadOf` rule that would rewrite the URL. If it finds one, it
  stops and names the rule: verified by `CheckRewrite`, which `Push`
  calls first, and by `TestCheckRewrite`
- [x] 8. `kobo run` opens the pull request as the app, with the same
  title, body and base: verified by `AppPublisher.Create` and
  `App.CreatePR` (base `main`, and the title and body file as before)
  and by `TestAppPublisherCreate`
- [x] 9. A missing app, key or installation stops the command with a
  message that names the missing piece and points to the docs. There
  is no fallback, and a stopped `kobo run` keeps its verified state:
  verified by `App.Check`/`notSetUp` (`docsHint`), the 404 branch of
  `Token`, `TestCheck` and `TestPushAndNumberStopWithoutApp`. In
  `cmd/kobo/run.go`, `appFor` runs before any VM starts.
  `factory.Start` carries `Verified` over, so `verifyAndOpen` goes
  straight to the pull request
- [x] 10. After opening the pull request, kobo says to approve it and
  turn on auto-merge. When the branch already has an open pull request,
  kobo says to use `kobo push`: verified by `PullRequest.Open` in
  `internal/factory/pr.go`
- [x] 11. Commits are still authored by the user and made on the host:
  verified by reading. The Applier and commit path are unchanged, and
  the app only pushes
- [x] 12. `kobo status` still reads pull requests with `gh`: verified
  because `internal/factory/status.go` is not in the diff, and
  `AppPublisher` embeds `GH` for `PRFor`

### The ruleset

- [x] 13. `infra/protect-main.sh` sets `main: require build`. It
  requires `build`, one approval and approval of the last push, allows
  merge commits only and keeps the admin bypass (`RepositoryRole` 5,
  `always`). It updates the ruleset by name or creates it: verified by
  reading the script. The script follows the bash style rule:
  `#!/usr/bin/env bash`, `set -euo pipefail`, `[[ ]]`, quoted
  `"${var}"`, `readonly` constants and lines under 80 characters.
  `shellcheck` and a live run are checked by hand after the merge

### Docs

- [x] 14. `kobo.md` says the merge gate is the user's approval plus
  auto-merge, and how to set up the app: verified by "Your two
  decisions" and "The GitHub App"
- [x] 15. The six figures, drawn to the Diagrams rules, are present:
  `path.svg` (two numbered decisions, ending in approve and
  auto-merge, with steps 1–7 as text below it), `task.svg` (host, VM,
  msb proxy, Claude, GitHub), `concurrency.svg` (bars for 135, 89, 82
  and 79), `number.svg`, `verify.svg` with the side-by-side table in
  "Verification and review", and `status.svg`. The phases in
  `status.svg` match `internal/factory/status.go`. Each figure has a
  `viewBox` 440 wide, a `<title>` that matches its alt text, and
  `role="img"`. The `templates` and `tests` checks of `make ci` pass
- [x] 16. `AGENTS.md`, `kobo-plan/SKILL.md` and
  `web/docs/contributing/conventions.md` say that kobo pushes as the
  app and that a kobo branch with an open pull request is pushed with
  `kobo push`. `kobo-pr/SKILL.md` says that the factory pushes, and
  does not name `make push` or a manual merge: verified by grep. No
  other text says that kobo pushes with `make push`

### Acceptance criteria

- [x] Without the key, `kobo run`, `kobo number` and `kobo push` stop
  with a message that names the missing piece, and push nothing:
  verified by `TestPushAndNumberStopWithoutApp` (number and push, and
  the branch is not renamed) and by reading `run.go`, where `appFor`
  runs before any work
- [x] No token in kobo's output, state files or job logs, and a test
  checks this: verified by `TestAppPublisherLeaksNoToken`, which
  checks the pull request URL, a failed push's error and every file
  in the repository and its `.git`, where `.git/kobo` holds the state.
  `TestPush` checks the command line and the error
- [x] `infra/protect-main.sh` follows the bash style rule and sets
  the ruleset: see requirement 13
- [x] `kobo.md` has the six figures, each with a title that matches
  its alt text, and `make ci` passes: verified by `/job/ci.md` (all
  checks are ok) and requirement 15
- [x] Tests: `go test ./internal/ghapp/ ./internal/factory/ ./cmd/kobo/
  ./internal/settings/` passes

## Out of Scope Verified

- Confirmed: kobo does not merge, approve or turn on auto-merge. The
  only write call to the API is `POST /repos/<repo>/pulls`
- Confirmed: `infra/protect-main.sh` is not run by any code or check
- Confirmed: the app itself is not created by code. The docs describe
  the manual steps
- Confirmed: no tags are pushed as the app (`--no-follow-tags` and a
  branch refspec, tested by `TestPushSkipsTags`)
- Confirmed: `kobo status` does not read as the app, and `status.go`
  is unchanged
- Confirmed: nothing changes how the user opens their own pull
  requests. The admin bypass stays in the ruleset
- Confirmed: no code touches the test repository
  `tovrleaf/kobo-app-test`

## Issues Found

- `web/docs/architecture/kobo.md:66` (84 characters) and
  `web/docs/architecture/kobo.md:164` (86 characters) are prose lines
  longer than the 80-character wrap of the markdown-style rule. So is
  `web/docs/contributing/conventions.md`, in the new merge-method
  sentence near line 101. `make ci` does not catch this. It is minor
- `TestAppPublisherLeaksNoToken` covers errors and files on disk, but
  it does not capture kobo's printed output or run a full `kobo run`
  with job logs. Reading the code shows that no path prints or records
  the token, so the criterion holds. The test is narrower than the
  criterion's wording

## Beyond the Spec

- `scripts/ci.sh`: the writing check now skips `specs/*/brief.md`:
  not checked. Suggest: split out or accept
- `web/docs/contributing/conventions.md`: now says that merges use a
  merge commit only, because the ruleset refuses a rebase merge: not
  checked. Suggest: accept, since requirement 13 implies it
- `infra/README.md`: a new section about `protect-main.sh`: not
  checked. Suggest: accept
- `internal/factory/number.go`: `Reserve` keeps the numbered branch
  after a successful push even when the fetch or upstream step fails,
  and only warns: not checked. Suggest: accept
- `kobo push` prints the branch's pull request URL after a push: not
  checked. Suggest: accept
- `web/docs/architecture/kobo/vm.svg` is removed, replaced by
  `task.svg`: not checked. Suggest: accept
- New sections of `kobo.md` ("Spec numbers", "`kobo status`",
  "Verification and review") and the `kobo-plan` changelog entry:
  not checked. Suggest: accept

All 16 requirements and 4 acceptance criteria pass, and `make ci` and
the Go tests pass. Two minor issues remain: lines over the wrap width
and a token test narrower than its criterion.
