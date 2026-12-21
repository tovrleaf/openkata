# Validation: kobo Opens Its Pull Requests as a GitHub App

## Requirements Check

### The app

- [x] 1. The app works with any app ID, and the docs say how to make it
  with Contents, Pull requests and Workflows read and write, and no
  webhook: verified by `web/docs/architecture/kobo.md:118-131` ("The
  GitHub App", steps 1–4). No Go code names `openkata-kobo` or
  `6324720`. The ID appears only in `internal/settings/settings_test.go:42`,
  which reads the committed `openkata.yaml`. Making and installing the
  app is checked by hand after the merge, as the spec says
- [x] 2. `openkata.yaml` names the app ID under `factory.github_app`,
  holds no secret, and the key is read from
  `~/.config/openkata/github-app.pem`: verified by `openkata.yaml`
  (`github_app: app_id: 6324720`), `internal/settings/settings.go`
  (`GitHubApp.AppID`), `internal/ghapp/ghapp.go` `FromSettings`
  (KeyFile), and `TestLoadRepositoryFile`,
  `TestLoadGitHubAppDefaultsToZero` and the "unknown github_app key"
  case of `TestLoadErrors`
- [x] 3. kobo finds the installation for the repository of `origin`
  and mints a token when it needs one, which lives in memory only:
  verified by `ghapp.FromSettings` (parses `origin`), `App.Token`
  (`GET /repos/<repo>/installation`, then
  `POST /app/installations/<id>/access_tokens`), and `TestToken`.
  The token reaches git only through the `OPENKATA_APP_TOKEN`
  environment variable and a credential helper given in
  `GIT_CONFIG_*` variables (`App.Push`). It is never in argv, never
  written to a file, and is stripped from push errors. `--no-verify`
  keeps it from a pre-push hook. No VM job gets it, since
  `AppPublisher` runs on the host only
  (`internal/factory/pr.go`, `AppPublisher.Push` and `Create`)

### Pushes and pull requests

- [x] 4. Every kobo push goes through the app: verified by
  `cmd/kobo/number.go` (the `push` func calls `app.Token` and
  `app.Push`), `cmd/kobo/run.go` (`AppPublisher` in
  `newPullRequest`), and `cmd/kobo/push.go` (`pushBranch` uses
  `AppPublisher.Push`). No `make push` or `gh pr create` call is left
  in the Go code (grep)
- [x] 5. `kobo push` pushes the current branch as the app: verified by
  `cmd/kobo/push.go` `runPush` and `pushBranch`, registered in
  `cmd/kobo/main.go`. It refuses `main` and a detached HEAD
  (`TestPushRefusesMainAndDetached`), and the usage lists it
  (`TestUsageListsPush`)
- [x] 6. kobo pushes only the branch, never tags, to
  `https://x-access-token@github.com/<owner>/<repo>.git`. The token is
  in the environment of that one push, `origin` stays as it is, and
  the branch tracks `origin/<branch>`: verified by
  `ghapp.FromSettings` (PushURL), `App.Push` (`--no-follow-tags`,
  branch refspec only), `TestPushSkipsTags`, `TestPush`,
  `TestAppPublisherPush` (upstream is `origin/feat`), and `TestReserve`
  (upstream after `kobo number`)
- [x] 7. Before it pushes, kobo checks for an `insteadOf` or
  `pushInsteadOf` rule that rewrites the push URL, and stops naming
  the rule: verified by `ghapp.CheckRewrite`, called first in
  `App.Push`, and `TestCheckRewrite`. The plain `https://github.com/`
  rule passes, and rules for the user form are refused and named
- [x] 8. `kobo run` opens the pull request as the app, with the same
  title, body and base: verified by `App.CreatePR` (`base: main`,
  `head`, `title`, `body`), compared with the removed `gh pr create
  --base main --head --title --body-file` call, and by
  `TestAppPublisherCreate`
- [x] 9. A missing app, key or installation stops the command with a
  message that names what is missing and points to the docs. It never
  falls back, and a stopped `kobo run` keeps its verified state:
  verified by `App.Check` and `notSetUp` (each message ends with
  `docsHint`), the 404 case of `App.Token` (`TestTokenNotInstalled`),
  `ghapp.NoOrigin`, `TestAppForNotSetUp` and
  `TestPushAndNumberStopWithoutApp` (`kobo number` keeps the branch
  name). `kobo run` checks the app in `build` before any VM starts
  (`cmd/kobo/run.go:149`). `factory.Start` keeps `run.Verified`, and
  `verifyAndOpen` goes straight to the PR step when `Verified ==
  HEAD`. No code path pushes in any other way
- [x] 10. After opening the pull request, kobo says to approve it and
  turn on auto-merge. When there is already an open pull request, it
  says to push with `kobo push`: verified by `PullRequest.Open` in
  `internal/factory/pr.go` (both messages)
- [x] 11. Commits stay authored by the user and made on the host:
  verified by the diff. `Applier` and the commit path are unchanged
- [x] 12. `kobo status` reads pull requests as before: verified by the
  diff. `internal/factory/status.go` is unchanged, and `PRFor` still
  uses `gh` through the embedded `GH`

### The ruleset

- [x] 13. `infra/protect-main.sh` sets `main: require build`, with the
  `build` check, one approval, last-push approval, merge commits only
  and the admin bypass (`RepositoryRole` 5, `always`). It creates the
  ruleset or updates it by name: verified by reading the script (the
  JSON body, then the `select(.name == ...)` lookup with PUT or POST).
  It uses `#!/usr/bin/env bash`, `set -euo pipefail`, `[[ ]]`, quoted
  variables, `readonly` constants and no line over 80 characters.
  `shellcheck` and running it are checked by hand after the merge

### Docs

- [x] 14. `kobo.md` says the merge gate is approval plus auto-merge,
  and how to set up the app: verified by
  `web/docs/architecture/kobo.md:12-14`, `:73-75`, `:91-94` and the
  section "The GitHub App"
- [x] 15. The page has the six figures, drawn to the Diagrams rules:
  verified by `path.svg`, `task.svg`, `concurrency.svg`, `number.svg`,
  `verify.svg` and `status.svg`, each linked from `kobo.md`. A script
  checked every file: viewBox 440 wide, width 503 (8/7), no height,
  `role="img"` and `aria-labelledby`, ids and style rules prefixed
  with the `svg` id, every color a token with a fallback, a dark
  block, the body font and no Mermaid. `go test ./cmd/openkata-web
  -run Diagram` passes, which includes `TestDiagramTitlesMatchAltText`.
  The path ends in "2. You approve and turn on auto-merge", "GitHub
  merges" and "Deployed", and its steps are numbered text below it
  (`kobo.md:41-75`). The task figure shows host, VM, proxy, Claude and
  GitHub. The concurrency figure has bars for 1, 2, 3 and 5. The
  verification section has the figure and a side-by-side table. The
  status figure follows `phase()` in `internal/factory/status.go`
- [x] 16. `AGENTS.md`, `kobo-plan`, `kobo-pr` and other text that says
  kobo pushes with `make push` or that the user merges now say what
  kobo does: verified by the `AGENTS.md` and `kobo-plan/SKILL.md` diff,
  the `web/docs/contributing/conventions.md` diff, and a grep of the
  repository outside `specs/`. `kobo-pr/SKILL.md` says only "pushes
  and opens", which stays true. See Issues for ADR 0013

### Acceptance criteria

- [x] Without the key, `kobo run`, `kobo number` and `kobo push` stop
  with a message naming the missing piece, and push nothing: verified
  by `TestAppForNotSetUp`, `TestPushAndNumberStopWithoutApp`, and
  `appFor` running before any VM or push in `kobo run`
- [x] No token appears in kobo's output, state files or job logs, and a
  test checks this: verified by `TestAppPublisherLeaksNoToken`. It
  checks the pull request URL and a failed push's error, and walks
  every file of the work repository, including `.git/kobo`, where
  `factory.StateDir` keeps the state and job logs. `AppPublisher`
  prints nothing itself, so its errors are its only output
- [x] `infra/protect-main.sh` follows the bash style rule and sets the
  ruleset: see requirement 13
- [x] `kobo.md` has the six figures, each with a title that matches its
  alt text, and `make ci` passes: verified by `/job/ci.md` (every
  check ok) and `TestDiagramTitlesMatchAltText`

### Commit messages

Each claim was checked against the code. The fix commits (`e74a9af`,
`0b4f456`, `c60f250`, `ba46f4c`, `fce7747` and `2245fd2`) match the
code: `--no-follow-tags`, the number kept after a push, `--no-verify`,
`readonly REPO`/`NAME`, the task figure's alt text and the Reserve
tests pushing by path. `go test` passes for `internal/ghapp`,
`internal/factory`, `cmd/kobo` and `internal/settings`.

## Out of Scope Verified

- Confirmed: kobo does not merge, approve or turn on auto-merge. The
  only GitHub write calls are the installation token and
  `POST /repos/<repo>/pulls`
- Confirmed: no code runs `infra/protect-main.sh`
- Confirmed: no code creates the GitHub App
- Confirmed: no tags are pushed (`--no-follow-tags`, branch refspec
  only, `TestPushSkipsTags`)
- Confirmed: `kobo status` does not use the app (`status.go`
  unchanged)
- Confirmed: nothing changes for pull requests opened outside kobo. The
  ruleset keeps the admin bypass
- Confirmed: nothing touches `tovrleaf/kobo-app-test`

## Issues Found

- `web/docs/contributing/conventions.md:101` is a new prose line of 103
  characters, and `web/docs/architecture/kobo.md:150` is a new prose
  line of 100 characters. The markdown-style rule wraps prose at 72–80
  characters. `make ci` does not catch this
- `docs/adr/0013-adopt-kobo-vocabulary.md:14` still says "You review
  and merge the pull request". It is the dated Context of an accepted
  ADR, so it is counted as a historical record and not as a failure of
  requirement 16. The user may want a note there
- `TestAppPublisherLeaksNoToken` does not capture `kobo run`'s stdout.
  It covers the errors that would be printed and the state files

## Beyond the Spec

- `scripts/ci.sh`: leaves `specs/*/brief.md` out of the writing check:
  not checked. Suggest: split out, or accept
- `web/docs/contributing/conventions.md`: says to merge with a merge
  commit only, since the ruleset refuses a rebase merge: not checked.
  Suggest: accept
- `infra/README.md`: a new "Branch protection" section that describes
  the script: not checked. Suggest: accept
- `kobo.md`: new prose sections "Spec numbers", "`kobo status`" and
  "Verification and review" around the figures, and `github_app` in
  the settings example: not checked. Suggest: accept
- `web/docs/architecture/kobo/vm.svg` removed, replaced by `task.svg`:
  not checked. Suggest: accept
- `.agents/skills/kobo-plan/CHANGELOG.md`: a changelog entry: not
  checked. Suggest: accept

Every requirement and acceptance criterion passes, and `make ci` passed.
Three minor issues remain: two prose lines over 80 characters, ADR
0013's old wording, and stdout left out of the token test.
