# Validation: kobo Opens Its Pull Requests as a GitHub App

## Requirements Check

### The app

- [x] 1. kobo's code never names the app and works with any app ID:
  no Go file outside a test names `openkata-kobo` or `6324720`.
  `ghapp.FromSettings` takes the ID from the settings. The docs say how
  to make the app, with Contents, Pull requests and Workflows read and
  write, and no webhook (`web/docs/architecture/kobo.md`, "The GitHub
  App"). Making and installing the app is checked by hand after the
  merge
- [x] 2. `openkata.yaml` has `factory.github_app.app_id: 6324720` and
  no secret. `settings.GitHubApp` (`internal/settings/settings.go:44`)
  loads it, checked by `settings_test.go:42`. The key is read from
  `~/.config/openkata/github-app.pem` (`internal/ghapp/ghapp.go:62`)
- [x] 3. kobo finds the installation for the `origin` repository with
  `GET /repos/<repo>/installation` and mints a token in `App.Token`
  (`ghapp.go`). The token is held only in a local variable. It reaches
  git through the environment (`OPENKATA_APP_TOKEN`), and it is
  removed from push errors. Checked by `TestToken`, `TestPush` and
  `TestAppPublisherLeaksNoToken`

### Pushes and pull requests

- [x] 4. All three pushes go through the app: `kobo number` gives
  `factory.Reserve` a push function that calls `app.Push`
  (`cmd/kobo/number.go`). `kobo run` uses `AppPublisher.Push`
  (`cmd/kobo/run.go`, `newPullRequest`). `kobo push` uses
  `AppPublisher.Push` (`cmd/kobo/push.go`). No call to `make push` or
  `gh pr create` is left in the Go code
- [x] 5. `kobo push` pushes the current branch as the app, and refuses
  `main` and a detached HEAD (`cmd/kobo/push.go:pushBranch`).
  Checked by `TestPushRefusesMainAndDetached` and `TestUsageListsPush`
- [x] 6. The push goes to `https://x-access-token@github.com/<repo>.git`
  (`ghapp.go:FromSettings`), with `--no-follow-tags` and only the
  branch as the refspec. The token is passed only through the
  command's environment and a credential helper that reads it from
  there. `origin` is unchanged. After the push, kobo fetches the branch
  from `origin` and sets the upstream (`pr.go:AppPublisher.Push`,
  `number.go:Reserve`). Checked by `TestPushSkipsTags` and
  `TestAppPublisherPush`
- [x] 7. `CheckRewrite` runs before every push. It refuses any
  `insteadOf` or `pushInsteadOf` rule whose value is a prefix of the
  push URL, and the error names the rule (`ghapp.go:CheckRewrite`,
  `TestCheckRewrite`)
- [x] 8. `AppPublisher.Create` opens the pull request with the same
  title, the body file's contents and base `main`, as the app
  (`ghapp.go:CreatePR`, `TestAppPublisherCreate`)
- [x] 9. `App.Check` names a missing app ID, an origin that is not on
  GitHub, or a missing or unusable key. `Token` names a missing
  installation. Each message points to "The GitHub App" in `kobo.md`.
  There is no fallback to the user's login. `kobo run` calls `appFor`
  before any VM starts. Its `fail` keeps `run.Verified`, and
  `factory.Start` carries it over, so the next run goes straight to the
  pull request step (`verifyAndOpen`, `TestVerifyAndOpenResumes`)
- [x] 10. `PullRequest.Open` prints "Approve it and turn on auto-merge;
  kobo never merges." When an open pull request exists, it prints
  "Push new commits with kobo push." (`internal/factory/pr.go`)
- [x] 11. Commits are still made on the host by the `Applier`. The diff
  does not change how commits are authored
- [x] 12. `internal/factory/status.go` is not in the diff. `PRFor`
  still reads pull requests with `gh`

### The ruleset

- [x] 13. `infra/protect-main.sh` sets "main: require build". It
  requires the `build` check, one approval, approval of the last push
  and merge commits only (`allowed_merge_methods: ["merge"]`). It keeps
  the admin bypass (RepositoryRole 5, `always`). It finds the ruleset
  by name and updates it with PUT, or creates it with POST

### Docs

- [x] 14. `kobo.md` says the merge gate is "your approval plus
  auto-merge" and has a section, "The GitHub App", on how to set up the
  app
- [ ] 15. Six figures redrawn to the Diagrams rules: FAILED. The page
  links `path.svg`, `task.svg`, `concurrency.svg`, `number.svg`,
  `verify.svg` (with a table that sets the two roles side by side) and
  `status.svg`. The path's steps are numbered text below the figure.
  The phases in `status.svg` match `factory.phase`. But the `<title>`
  of `web/docs/architecture/kobo/task.svg` mentions Claude and GitHub,
  and the alt text at `web/docs/architecture/kobo.md:231-235` does not.
  Conventions require the title to match the alt text word for word,
  and `TestDiagramTitlesMatchAltText` fails on it (`/job/ci.md`)
- [x] 16. `AGENTS.md`, `kobo-plan/SKILL.md` and
  `web/docs/contributing/conventions.md` now say that kobo pushes as
  the app and that a kobo branch with an open pull request is pushed
  with `kobo push`. `kobo-pr/SKILL.md` names neither `make push` nor a
  merge by the user. See Issues for ADR 0013

### Acceptance criteria

- [x] Without the key, `kobo run`, `kobo number` and `kobo push` stop
  with a message naming the missing piece and push nothing. All three
  call `appFor`/`loadApp` before any push or rename. Checked by
  `TestAppForNotSetUp` (missing key, no app ID) and
  `TestPushAndNumberStopWithoutApp`, which also checks that the branch
  was not renamed
- [x] No token in kobo's output, state files or job logs, checked by a
  test: `TestAppPublisherLeaksNoToken`
  (`internal/factory/apppublisher_test.go:111`) checks the pull request
  URL, a failed push's error and every file in the repository,
  including `.git`. The token never goes into a VM, so job logs cannot
  hold it
- [ ] `infra/protect-main.sh` follows the bash style rule: FAILED.
  The constants `REPO` and `NAME` (`infra/protect-main.sh:6-7`) are
  UPPER_SNAKE_CASE but are not declared with `readonly` or
  `declare -r`, as `rules/bash-style/RULE.md` ("Naming") requires. The
  body sets the ruleset that requirement 13 describes
- [ ] `kobo.md` has the six figures, each with a title that matches its
  alt text, and `make ci` passes: FAILED. `make ci` fails in
  `TestDiagramTitlesMatchAltText`
  (`cmd/openkata-web/docs_embedded_test.go:193`): the `task.svg` title
  and its alt text in `kobo.md` differ (see requirement 15)

## Out of Scope Verified

- Confirmed: kobo does not merge, approve or turn on auto-merge. The
  `ghapp` package calls only the installation, token and pulls
  endpoints
- Confirmed: no code or workflow runs `infra/protect-main.sh`.
  `infra/README.md` says to run it by hand
- Confirmed: no code creates the app
- Confirmed: no tags are pushed as the app (`--no-follow-tags`, the
  branch as the only refspec, `TestPushSkipsTags`)
- Confirmed: `kobo status` does not read as the app. `status.go` is
  unchanged and uses `gh`
- Confirmed: nothing changes for pull requests opened outside kobo
- Confirmed: nothing touches `tovrleaf/kobo-app-test`

## Issues Found

- `make ci` fails: the `<title>` of `web/docs/architecture/kobo/task.svg`
  and the alt text at `web/docs/architecture/kobo.md:231-235` differ. The
  title was updated in commit c60f250 ("Claude and GitHub as parts of
  the task"), but the alt text was not. The alt text should take the
  title's wording
- `infra/protect-main.sh:6-7`: `REPO` and `NAME` are not `readonly`,
  against the bash style rule
- Commit c60f250 says the one-task figure now shows Claude and GitHub.
  That is true of the SVG, but the commit left the page's alt text
  behind, so `make ci` fails
- `docs/adr/0013-adopt-kobo-vocabulary.md:14` still says "You review
  and merge the pull request". It is the context of an accepted ADR,
  which records the state when it was written, so this report does not
  count it against requirement 16
- When the app check fails at the start of `kobo run`, `fail` sets the
  stage to failed, so `kobo status` shows "failed" rather than
  "verified" until the next run. `run.Verified` is kept, and the next
  run goes straight to the pull request step, which is how this report
  reads "keeps its verified state" in requirement 9

## Beyond the Spec

- `scripts/ci.sh`: leaves `specs/*/brief.md` out of the clear-writing
  check (commit c17c113): not checked. Suggest: split out, or accept
- `infra/README.md`: a new "Branch protection" section on
  `protect-main.sh`: not checked. Suggest: accept
- `web/docs/contributing/conventions.md`: now says the ruleset allows
  only merge commits and refuses a rebase merge: not checked. Suggest:
  accept
- `kobo push` prints the branch's pull request URL after it pushes:
  not checked. Suggest: accept
- `factory.Reserve` now counts the number as reserved once the push
  works, and a later fetch or upstream failure is only a warning
  (commit 0b4f456): not checked. Suggest: accept
- `ghapp.App.Push` passes `--no-verify`, which skips the pre-push
  hook: not checked. Suggest: add to the spec, since it changes how
  kobo's pushes interact with repository hooks
- `kobo.md` adds the sections "`kobo status`", "Spec numbers" and
  "Verification and review", and removes `kobo/vm.svg`: not checked.
  Suggest: accept

Result: 3 of 20 checks failed: requirement 15 and two acceptance criteria.
The `task.svg` title does not match its alt text, so `make ci` fails, and
`protect-main.sh` does not declare its constants `readonly`.
