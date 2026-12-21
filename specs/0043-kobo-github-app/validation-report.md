# Validation: kobo Opens Its Pull Requests as a GitHub App

## Requirements Check

### The app

- [ ] 1. The app `openkata-kobo` is installed with Contents, Pull
  requests and Workflows read and write, and no webhook: FAILED:
  could not check. The app lives on GitHub, and this VM has no
  access to it. The parts that can be checked here pass. No non-test
  Go code names the app or its ID: `grep -rn "openkata-kobo\|6324720"`
  finds only `internal/settings/settings_test.go:42`. The docs say how
  to make the app (`web/docs/architecture/kobo.md:115-150`). This
  needs a live check by the user, not a code fix
- [x] 2. `openkata.yaml` names the app ID under `factory.github_app`,
  with no secret, and the key is read from
  `~/.config/openkata/github-app.pem`: verified by `openkata.yaml:12-13`,
  `internal/settings/settings.go:41-49`, `internal/ghapp/ghapp.go:63-65`,
  and by `TestLoadRepositoryFile` and `TestLoadGitHubAppDefaultsToZero`
- [x] 3. kobo finds the installation for the repository of `origin`
  and mints a token only when it needs one, and keeps it in memory:
  verified by `internal/ghapp/ghapp.go:218-247` (`GET
  /repos/<repo>/installation`, then `POST .../access_tokens`) and by
  `FromSettings` parsing `origin`. The token is passed only as a
  function argument and as an environment variable of the push
  (`ghapp.go:265-283`). Push errors are redacted (`ghapp.go:278-281`).
  It is not passed to a VM, file or command line. Verified by
  `TestToken`, `TestTokenNotInstalled` and `TestPush`

### Pushes and pull requests

- [x] 4. Every push kobo makes goes through the app: verified by
  `cmd/kobo/number.go:43-50` (the `PushFunc` calls `app.Push`),
  `internal/factory/pr.go` `AppPublisher.Push` (used by `kobo run`
  through `cmd/kobo/run.go:286`), and `cmd/kobo/push.go:95-98`. No
  `make push` or `git push` to `origin` remains in `internal/factory`
  or `cmd/kobo`
- [x] 5. `kobo push` pushes the current work item's branch as the app:
  verified by `cmd/kobo/push.go:48-104`, `TestPushRefusesMainAndDetached`
  and `TestUsageListsPush`
- [ ] 6. kobo pushes only the branch, never tags: FAILED:
  `internal/ghapp/ghapp.go:276` runs `git push <url> <branch>` with no
  `--no-follow-tags`. If the user's git config has
  `push.followTags=true`, git also pushes annotated tags that point at
  the pushed commits. I checked this with a scratch repo:
  `git -c push.followTags=true push ../r.git feat` pushed the tag `v1`
  too. The other parts of the requirement pass. The URL is
  `https://x-access-token@github.com/<owner>/<repo>.git`
  (`ghapp.go:71`). The token reaches git only through
  `OPENKATA_APP_TOKEN` and an env-only credential helper
  (`ghapp.go:265-276`). `origin` is not changed. Upstream is set to
  `origin/<branch>` after a fetch (`internal/factory/number.go:119-126`,
  `pr.go` `AppPublisher.Push`)
- [x] 7. Before it pushes, kobo checks that git will not rewrite the
  push URL, and names the rule: verified by `CheckRewrite`
  (`internal/ghapp/ghapp.go:288-309`), which `Push` calls first.
  `TestCheckRewrite` covers `insteadOf` and `pushInsteadOf`, and checks
  that the user's `https://github.com/` rule is allowed
- [x] 8. `kobo run` opens the pull request as the app with the same
  title, body and base: verified by `AppPublisher.Create` →
  `ghapp.CreatePR` (`ghapp.go:250-262`, base `main`), and by
  `TestCreatePR` and `TestPROpens`
- [x] 9. When the app is not set up, or the key or installation is
  missing, the command stops with a message that points to the docs
  and never falls back. A stopped `kobo run` keeps its verified state:
  verified by `ghapp.Check` and `notSetUp` (`ghapp.go:76-98`, message
  ends with `docsHint`) and by `Token` on a 404 (`ghapp.go:229-231`).
  `cmd/kobo/run.go:149-152` checks the app before any VM starts.
  `fail()` keeps `run.Verified`, and `factory.Start` carries it over
  (`internal/factory/state.go:166-167`), so `verifyAndOpen` resumes at
  the PR step. Also verified by `TestAppForNotSetUp`, `TestCheck` and
  `TestPushAndNumberStopWithoutApp`. No fallback path exists
- [x] 10. After opening the pull request, kobo prints approve and
  auto-merge, and for an open pull request it says to use `kobo push`:
  verified by `internal/factory/pr.go` `Open` ("Approve it and turn on
  auto-merge; kobo never merges." and "Push new commits with kobo
  push.") and by `TestPRAlreadyOpen`
- [x] 11. Commits stay authored by the user and made on the host:
  verified by the unchanged `Applier` commit path. The diff does not
  touch commit authorship
- [x] 12. `kobo status` keeps reading pull requests as now: verified
  by `internal/factory/status.go`, which the diff does not change.
  `AppPublisher.PRFor` still uses `gh` (`pr.go`, embedded `GH`)

### The ruleset

- [x] 13. `infra/protect-main.sh` sets `main: require build` with the
  `build` check, one approval, approval of the last push, merge
  commits only and the admin bypass, and creates or updates it by
  name: verified by reading `infra/protect-main.sh`. The script has
  `required_approving_review_count: 1`,
  `require_last_push_approval: true`, `allowed_merge_methods:
  ["merge"]`, the `build` context, and a `RepositoryRole` 5 bypass
  with `always`. It looks up the ID by name, then sends a PUT or a
  POST. `shellcheck` is not installed in this VM, so the shellcheck
  part of the acceptance criteria was not run here

### Docs

- [x] 14. `kobo.md` says the merge gate is approval plus auto-merge,
  and how to set up the app: verified by
  `web/docs/architecture/kobo.md:69-71`, `89-93` and `115-156`
- [ ] 15. The six figures, redrawn to the Diagrams rules: FAILED: the
  path figure's title and alt text still end with "You merge."
  (`web/docs/architecture/kobo/path.svg:2`,
  `web/docs/architecture/kobo.md:34-38`). The drawing itself ends in
  "2. You approve / and turn on auto-merge / GitHub merges". The title
  and alt text match each other, but they describe the old path and
  contradict the merge gate in requirement 14. The builder's commit
  ad53870 admits this ("Not done"). The other five figures pass:
  `task.svg`, `concurrency.svg`, `number.svg`, `verify.svg` (with the
  side-by-side table at `kobo.md:291-298`) and `status.svg` (its phases
  match `internal/factory/status.go:18-25`). Each SVG has `viewBox`
  440, `width` 503, `role="img"` and `aria-labelledby`. The path steps
  are numbered text below the figure (`kobo.md:39-71`)
- [x] 16. `AGENTS.md`, `kobo-plan`, `kobo-pr` and other text say what
  kobo does now: verified by `AGENTS.md:73-74` and `155-163`, and by
  `.agents/skills/kobo-plan/SKILL.md:40`. `kobo-pr/SKILL.md` already
  says only "the factory pushes and opens the pull request", which is
  still true. No other text says kobo pushes with `make push`.
  `kobo.md:38` (the alt text) is the one remaining "You merge", and
  item 15 covers it

### Acceptance criteria

- [ ] With the app set up, `kobo run` pushes and opens the pull request
  as `openkata-kobo[bot]`, and the user can approve it: FAILED: could
  not check, because this needs a live GitHub run. The code path
  matches. The risk notes `notes/approval.md` and `notes/workflows.md`
  record passing manual tests
- [ ] GitHub's activity log names the app as the pusher of every kobo
  push: FAILED: could not check, because this needs live GitHub. The
  code sends all three pushes through `ghapp.Push`. The `followTags`
  gap in item 6 does not change who pushes
- [x] Without the key, `kobo run`, `kobo number` and `kobo push` stop
  with a message naming the missing piece and push nothing: verified
  by `TestPushAndNumberStopWithoutApp` (exit 1, "not set up", branch
  not renamed) and `TestCheck`. In `run.go:149` the check comes before
  any VM or push
- [ ] No token appears in kobo's output, state files or job logs, and
  a test checks this: FAILED: no test covers output, state files or
  job logs. `TestPush` (`internal/ghapp/ghapp_test.go:243-286`) only
  checks the git command line and the redacted push error. No test
  runs `kobo run`, `kobo number` or `kobo push`, or
  `PullRequest.Open` with a token, and then searches stdout, stderr,
  `run.json` or `jobs.jsonl` for it
- [ ] `infra/protect-main.sh` passes shellcheck and the bash style
  rule, and sets the ruleset: FAILED: could not check the shellcheck
  part, because `shellcheck` is not installed in this VM. The bash
  style passes on reading (`#!/usr/bin/env bash`, `set -euo pipefail`,
  `[[ ]]`, quoted `"${var}"`). `/job/ci.md` names no failure in this
  file
- [ ] `kobo.md` has the six figures with matching titles and alt text,
  and `make ci` passes: FAILED: `make ci` failed its writing check on
  `specs/0043-kobo-github-app/brief.md:6` (three flagged sentences,
  see `/job/ci.md`). The figures are there and their titles match
  their alt text, but the path title is stale (item 15)

## Out of Scope Verified

- Confirmed: kobo does not merge, approve or turn on auto-merge. Neither
  `internal/ghapp` nor `internal/factory/pr.go` makes such a call
- Confirmed: `infra/protect-main.sh` is not run by any code or make
  target in the diff
- Confirmed: the app itself is not created by code. No manifest or
  creation call exists
- Confirmed: tags are not pushed as the app on purpose. The args are
  only the branch, but see item 6 for `push.followTags`
- Confirmed: `kobo status` does not read as the app.
  `internal/factory/status.go` is unchanged and uses `gh`
- Confirmed: pull requests opened outside kobo are not touched. The
  admin bypass stays in the ruleset
- Confirmed: nothing removes the test repository
  `tovrleaf/kobo-app-test`

## Issues Found

- `internal/ghapp/ghapp.go:276`: the push does not pass
  `--no-follow-tags`, so `push.followTags=true` in a user's config
  pushes tags as the app (item 6)
- `web/docs/architecture/kobo/path.svg:2` and
  `web/docs/architecture/kobo.md:34-38`: the title and alt text still
  say "You merge." (item 15)
- No test checks that the token stays out of kobo's output, state
  files and job logs (acceptance criteria)
- `make ci` fails the writing check on
  `specs/0043-kobo-github-app/brief.md:6` (`/job/ci.md`)
- `CheckRewrite` (`internal/ghapp/ghapp.go:288-309`) runs
  `git config` without the push's environment. A rule added through
  `GIT_CONFIG_COUNT` in the caller's environment would be caught. But
  `Push` replaces `GIT_CONFIG_COUNT` with its own value, which drops
  any `GIT_CONFIG_*` entries the user set. No requirement covers this.
  I note it only for the reader

## Beyond the Spec

- `web/docs/architecture/kobo/vm.svg` is deleted, and `task.svg`
  replaces it: not checked. Suggest: accept
- `infra/README.md` gains a section on the ruleset script: not
  checked. Suggest: accept
- `infra/protect-main.sh` adds `require_extra_approval_for_unattributed_changes:
  true`, `dismiss_stale_reviews_on_push: false`, an `integration_id`
  of 15368 for `build`, and a `REPO` environment override: not
  checked. Suggest: add to the spec, or confirm that the API accepts
  the first field
- `kobo push` refuses `main` and a detached HEAD, and prints the
  branch's pull request URL: not checked. Suggest: accept
- `ghapp.FromSettings` accepts SSH, HTTPS, `ssh://` and `git://`
  `origin` forms and refuses non-github.com hosts. `parseKey` accepts
  PKCS#1 and PKCS#8 keys and refuses EC keys: not checked. Suggest:
  accept
- `AppPublisher` mints a new token for each push and each pull
  request call: not checked. Suggest: accept
- `.agents/skills/kobo-plan/CHANGELOG.md` gets an entry: not checked.
  Suggest: accept
- `kobo.md` gains the sections "Spec numbers", "`kobo status`" and
  "Verification and review", and a commands table row for `kobo push`:
  not checked. Suggest: accept

Result: 13 of 16 requirements pass. Items 6 (tags via `followTags`)
and 15 (stale path title) fail, and item 1 needs a live check.
Five acceptance criteria fail: the token-leak test is missing,
`make ci` fails on `brief.md`, and three could not be checked here.
