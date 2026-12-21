# Validation: kobo Opens Its Pull Requests as a GitHub App

## Requirements Check

### The app

- [x] 1. The app is made by hand and the docs say how. kobo's code
  never names it: verified by `web/docs/architecture/kobo.md` ("The
  GitHub App", steps 1–4: Contents, Pull requests and Workflows read
  and write, no webhook). A grep of the Go code finds neither
  `openkata-kobo` nor `6324720`, except a settings test that reads
  `openkata.yaml`. Installing the app is checked by hand after the
  merge
- [x] 2. `openkata.yaml` names the app ID under
  `factory.github_app.app_id`, with no secret. The key path is
  `~/.config/openkata/github-app.pem`: verified by `openkata.yaml:12-13`,
  `internal/settings/settings.go:41-45`, `internal/ghapp/ghapp.go`
  `FromSettings`, and `TestLoadRepositoryFile` and
  `TestLoadGitHubAppDefaultsToZero`
- [x] 3. kobo finds the installation for the repository of `origin`
  and mints a token when it needs one. The token stays in memory and
  never reaches a VM, a file, a command line, a log or a report:
  verified by `ghapp.go` `FromSettings` (parses `origin`) and `Token`
  (`GET /repos/<repo>/installation`, then `POST .../access_tokens`).
  `AppPublisher.Push` and `Create` (`internal/factory/pr.go`) mint a
  token for each call and never store it. `App.Push` passes it only as
  `OPENKATA_APP_TOKEN` in the environment of `git push`, and removes it
  from errors. `TestPush` checks the command line and the error. The
  PR writer VM gets no token: `pr.go` `write` adds only the diff and
  the log to the job

### Pushes and pull requests

- [x] 4. Every push kobo makes goes through the app: verified by grep.
  The only `git push` in `internal/` and `cmd/` is in
  `ghapp.go:270`. `cmd/kobo/number.go` passes `app.Push` to `Reserve`.
  `kobo run` pushes through `AppPublisher.Push` (`cmd/kobo/run.go:286`).
  `kobo push` uses `AppPublisher.Push` (`cmd/kobo/push.go`).
  `make push` and `gh pr create` no longer appear in the Go code
- [x] 5. `kobo push` pushes the current branch as the app: verified
  by `cmd/kobo/push.go` `runPush` and `pushBranch`, which refuse `main`
  and a detached HEAD. Tested by `TestPushRefusesMainAndDetached` and
  `TestUsageListsPush`
- [x] 6. Only the branch is pushed, never tags, to
  `https://x-access-token@github.com/<owner>/<repo>.git`. The token
  reaches git only through the push's environment. `origin` stays as
  it is, and the branch tracks `origin/<branch>`: verified by
  `ghapp.go` `FromSettings` (the push URL) and `Push`
  (`push --no-follow-tags <url> <branch>`). The token goes in through
  `GIT_CONFIG_*` and a credential helper that reads the environment.
  `AppPublisher.Push` fetches the branch and sets the upstream. Tested
  by `TestPush`, `TestPushSkipsTags` (with `push.followTags=true`) and
  `TestAppPublisherPush` (upstream `origin/feat`). I also checked by
  hand that a URL-specific credential helper in the user's config does
  not win over the app's helper (`git credential fill` returned the
  app's token)
- [x] 7. Before it pushes, kobo checks that no `insteadOf` or
  `pushInsteadOf` rule rewrites the push URL. If one does, it stops and
  names the rule: verified by `ghapp.go` `CheckRewrite`, which `Push`
  calls first, and by `TestCheckRewrite`
- [x] 8. `kobo run` opens the pull request as the app, with the same
  title, body and base: verified by `AppPublisher.Create`, which reads
  the body file and calls `App.CreatePR` with base `main`. Tested by
  `TestAppPublisherCreate` and `TestCreatePR`
- [x] 9. A missing app, key or installation stops the command with a
  message that names what is missing and points to the docs. kobo never
  falls back to the user's login. A stopped `kobo run` keeps its
  verified state: verified by `ghapp.go` `Check` and `notSetUp` (each
  message ends with the docs hint), and by `Token` (404 on the
  installation: "not installed on <repo>", with the docs hint). No
  fallback code path exists. `run.go:149` calls `appFor` before any VM
  starts. `fail` keeps `run.Verified`, `factory.Start` carries it over,
  and `verifyAndOpen` goes straight to the pull request when HEAD is
  verified. Tested by `TestAppForNotSetUp` and
  `TestPushAndNumberStopWithoutApp`. See Issues for the one message
  with no docs pointer
- [x] 10. After opening, kobo says to approve the pull request and turn
  on auto-merge. With an open pull request, it says to push new commits
  with `kobo push`: verified by `pr.go` `Open` (both `printf` lines)
- [x] 11. Commits stay authored by the user and made on the host:
  verified because the diff leaves the `Applier` commit path unchanged
- [x] 12. `kobo status` reads pull requests as before: verified
  because `internal/factory/status.go` is not in the diff, and
  `AppPublisher` keeps `PRFor` from `GH`

### The ruleset

- [x] 13. `infra/protect-main.sh` sets `main: require build`. It
  requires the `build` check, one approval, approval of the last push
  and merge commits only. It keeps the admin bypass. It updates the
  ruleset by name or creates it: verified by reading the script
  (`required_approving_review_count: 1`,
  `require_last_push_approval: true`, `allowed_merge_methods:
  ["merge"]`, the `build` check, `RepositoryRole` 5 with
  `bypass_mode: always`, and PUT by the id found by name or POST)

### Docs

- [x] 14. `kobo.md` says the merge gate is the user's approval plus
  auto-merge, and how to set up the app: verified by
  `web/docs/architecture/kobo.md` ("Your two decisions" and "The
  GitHub App")
- [ ] 15. The page has the six workshop figures, redrawn: FAILED: the
  one-task figure must show "host, VM, proxy, Claude and GitHub".
  `web/docs/architecture/kobo/task.svg` shows the host, the VM and the
  msb proxy. Claude appears only as "the harness's API", and GitHub
  appears only in "no GitHub token". Neither has its own element. The
  other five figures are there: `path.svg` (two numbered decisions,
  ends in approve and auto-merge, steps as numbered text below it),
  `concurrency.svg` (bars), `number.svg`, `verify.svg` (with the
  side-by-side table in `kobo.md`) and `status.svg` (the phases of
  `status.go`). Each title matches its alt text, and `make ci` passed
- [x] 16. `AGENTS.md`, `kobo-plan` and other text say what kobo does
  now: verified by `AGENTS.md:148-163` (`kobo number`, `kobo run` and
  `kobo push` push as the app, and `kobo push` replaces `make push` for
  an open kobo pull request) and `.agents/skills/kobo-plan/SKILL.md:39`.
  `kobo-pr/SKILL.md` names neither `make push` nor a merge by the user,
  so it needed no change. See Issues for ADR 0013

### Acceptance criteria

- [x] Without the key, `kobo run`, `kobo number` and `kobo push` stop
  with a message naming the missing piece, and push nothing: verified
  by `TestPushAndNumberStopWithoutApp` (number and push, and the branch
  is not renamed) and `TestAppForNotSetUp`. For `kobo run`, by reading:
  `run.go:149` checks the app before the build starts
- [ ] No token appears in kobo's output, state files or job logs, and
  a test checks this: FAILED: no test checks kobo's output, its state
  files (`run.json`) or its job logs (`jobs.jsonl`). `TestPush`
  (`internal/ghapp/ghapp_test.go:243`) checks only git's command line
  and the error of a failed push. Commit `e74a9af` names this test as
  "Not done", and the later commit `0b4f456` does not add it
- [x] `infra/protect-main.sh` follows the bash style rule, and its body
  sets the ruleset above: verified by reading (`#!/usr/bin/env bash`,
  `set -euo pipefail`, `[[ ]]`, quoted `"${var}"`, 2-space indent, no
  line over 80 characters). `shellcheck` is checked by hand after the
  merge
- [x] `kobo.md` has the six figures, each with a title that matches its
  alt text, and `make ci` passes: verified by `/job/ci.md` (all checks
  ok) and the six `<title>` elements. Item 15 covers the content of
  `task.svg`

## Out of Scope Verified

- Confirmed: kobo does not merge, approve or turn on auto-merge. No
  code calls a merge, review or auto-merge API
- Confirmed: nothing runs `infra/protect-main.sh`
- Confirmed: the app is not made in code
- Confirmed: no tags are pushed as the app (`--no-follow-tags`, a
  branch refspec only)
- Confirmed: `kobo status` does not read as the app (`status.go` is
  unchanged and uses `gh`)
- Confirmed: no change to pull requests opened outside kobo
- Confirmed: nothing removes `tovrleaf/kobo-app-test`

## Issues Found

- `cmd/kobo/push.go` `appFor`: a repository with no `origin` remote
  fails with "the GitHub App is not set up: no origin remote". Unlike
  every other setup message, it does not point to the docs
  (requirement 9)
- `internal/ghapp/ghapp.go` `Push`: `cmd.Env` is `os.Environ()` plus
  `OPENKATA_APP_TOKEN`, so a local `pre-push` hook gets the token in
  its environment and could log it (requirement 3)
- `web/docs/architecture/kobo/status.svg`: the step from Building to
  Verifying is labeled "make ci passes". In
  `internal/factory/verify.go:481-489` the stage turns to verifying
  when the build ends, and `make ci` runs inside verification. The
  step to Verified is labeled "verifier passes", but every source must
  pass: `make ci`, the verifier and the reviewer
- `docs/adr/0013-adopt-kobo-vocabulary.md:14` still says "You review
  and merge the pull request". It is an ADR's context, which may be
  meant to stay as written (requirement 16)
- `infra/protect-main.sh` sets
  `require_extra_approval_for_unattributed_changes: true`, which the
  spec does not ask for. I could not confirm that the rulesets API
  accepts this parameter. If it does not, the script fails when it
  runs

## Beyond the Spec

- `scripts/ci.sh`: the writing check skips `specs/*/brief.md`: not
  checked. Suggest: split out, or accept
- `internal/factory/number.go` `Reserve`: a number counts as reserved
  once the push works, and a failed fetch or upstream step is only a
  warning: not checked. Suggest: accept
- `kobo push` refuses `main` and a detached HEAD, and prints the
  branch's pull request: not checked. Suggest: accept
- `web/docs/architecture/kobo/vm.svg` is deleted, and `task.svg`
  replaces it: not checked. Suggest: accept
- `infra/README.md` gets a section about `protect-main.sh`: not
  checked. Suggest: accept
- `kobo.md` gets new prose sections ("Spec numbers", "`kobo status`",
  "Verification and review") around the figures: not checked.
  Suggest: accept
- `infra/protect-main.sh` sets
  `require_extra_approval_for_unattributed_changes`: not checked.
  Suggest: add to the spec, or remove it
- `.agents/skills/kobo-plan/CHANGELOG.md` gets an entry: not checked.
  Suggest: accept

Result: 18 of 20 requirements and criteria pass; 2 fail.
The token-leak test for output, state files and job logs is missing,
and `task.svg` does not show Claude and GitHub as parts of one task.

## Round 2 fixes

- `docs/adr/0013-adopt-kobo-vocabulary.md:14` is not a problem. It
  records the context of a past decision and stays as written.
