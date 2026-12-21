# Tasks: kobo Opens Its Pull Requests as a GitHub App

Tasks 1–3 build the app's side: the setting, the `ghapp` package, and
the factory's pushes. Task 4 wires them into the commands. Task 5 is
the ruleset script. Tasks 6–11 draw one figure each and can run side
by side. Task 12 rewrites the kobo docs page around them, and task 13
updates the other text that says how kobo pushes.

## Tasks

### 1. The app's setting
- **Status**: Done
- **Goal**: `openkata.yaml` can name the GitHub App's ID
- **Boundary**: `internal/settings/settings.go` and its test,
  `openkata.yaml`
- **Key files**: `internal/settings/settings.go` (`Factory`,
  `Reviewer`)
- **Depends**: None
- **Done when**:
  - `factory.github_app.app_id` loads as an `int64`, zero by default
  - `openkata.yaml` sets it to 6324720, with a comment that the key
    lives in `~/.config/openkata/github-app.pem`
  - An unknown key under `github_app` fails, as other unknown keys do
- **Verify**: `go test ./internal/settings/...`

### 2. The `ghapp` package
- **Status**: Done
- **Goal**: One package mints the app's token, opens a pull request
  and pushes as the app, with the standard library only
- **Boundary**: `internal/ghapp/` (new) and its tests
- **Key files**: `specs/0043-kobo-github-app/design.md` (`internal/ghapp`),
  `specs/0043-kobo-github-app/notes/token.md`,
  `specs/0043-kobo-github-app/notes/push.md`,
  `internal/factory/apply.go` (`Git.RunIn`),
  `internal/sandbox/harness_claude.go` (reading a key file under
  `~/.config/openkata`), `internal/gittest/`
- **Depends**: None
- **Done when**:
  - `FromSettings` parses `origin` in SSH and HTTPS form into the repo
    and the push URL `https://x-access-token@github.com/<owner>/<name>.git`,
    and refuses an `origin` not on github.com
  - `Check` names each missing piece in an `ErrNotSetUp` error. The
    pieces are the app ID, the key file, a key that is not RSA, and
    `origin`. The error points to the "The GitHub App" section of the
    kobo docs
  - `Token` signs an RS256 JWT that a test verifies with the public
    key. The JWT has `iss`, `iat` and `exp` as the design says
  - `Token` reads PKCS#1 and PKCS#8 keys
  - Against an `httptest` server, `Token` finds the installation and
    returns the token. A 404 says the app is not installed on the
    repository
  - `CreatePR` posts the title, body, head and `base: main`, returns
    `html_url`, and passes GitHub's error message on
  - `Push` pushes to a bare test repository with the token only in the
    environment, per the design. A test with a fake `git` (or
    `GIT_TRACE` output) shows the token on no command line, and no
    returned output or error holds the token
  - `CheckRewrite` fails, naming the rule, for an `insteadOf` or
    `pushInsteadOf` value that is a prefix of the push URL, and passes
    for `url.git@github.com:.insteadOf https://github.com/`
  - Tests call `gittest.Isolate` from `TestMain` when they run git
- **Verify**: `go test ./internal/ghapp/...`

### 3. The factory pushes through a function
- **Status**: Done
- **Goal**: The factory's pushes and pull requests go through the app,
  and its messages describe the new merge gate
- **Boundary**: `internal/factory/pr.go`, `internal/factory/pr_test.go`,
  `internal/factory/number.go`, `internal/factory/number_test.go`
- **Key files**: `specs/0043-kobo-github-app/design.md` (Pushes in
  `internal/factory`), `internal/factory/status.go` (`GH`, `PRFor`)
- **Depends**: 2
- **Done when**:
  - `Publisher.Push` takes the branch. `GHPublisher` is gone
  - `AppPublisher` pushes with `ghapp.App.Push`. Then it fetches the
    branch from `origin` and sets its upstream. It opens the pull
    request with `CreatePR`. `PRFor` still uses `gh`
  - `Reserve` takes a `PushFunc` and still reads from `remote`. After
    a push it fetches the branch and sets the upstream. The tests pass
    a function that pushes to the bare test remote, and cover a taken
    name and a refused push as before
  - `Open` prints
    `Approve it and turn on auto-merge; kobo never merges.` after it
    opens the pull request, and `Push new commits with kobo push.` for
    an open one
- **Verify**: `go test ./internal/factory/...`

### 4. The commands use the app
- **Status**: Done
- **Goal**: `kobo run`, `kobo number` and the new `kobo push` act as
  the app, and stop without it
- **Boundary**: `cmd/kobo/run.go`, `cmd/kobo/run_test.go`,
  `cmd/kobo/number.go`, `cmd/kobo/push.go` (new),
  `cmd/kobo/push_test.go` (new), `cmd/kobo/main.go`,
  `cmd/kobo/main_test.go`
- **Key files**: `specs/0043-kobo-github-app/design.md` (Commands in
  `cmd/kobo`), `cmd/kobo/status.go`, `internal/factory/state.go`
- **Depends**: 1, 2, 3
- **Done when**:
  - `kobo run` checks the app before it starts a VM, and stops with
    the setup message when it is not set up. A run that fails at the
    PR step keeps `run.Verified`
  - When the app is not set up, `kobo number` stops with the setup
    message before it renames the branch. When the app is set up,
    `kobo number` pushes as the app
  - `kobo push` pushes the current branch as the app. It refuses
    `main` and a detached HEAD, and pushes no tags. It prints the pull
    request when there is one
  - `kobo` with no arguments lists `push`
  - No test reads the real key or reaches GitHub
- **Verify**: `go build -o bin/kobo ./cmd/kobo/ && go test ./cmd/kobo/...`

### 5. The ruleset script
- **Status**: Done
- **Goal**: One script sets the ruleset that requires my approval
- **Boundary**: `infra/protect-main.sh`, `infra/README.md`
- **Key files**: `specs/0043-kobo-github-app/notes/approval.md`,
  `rules/bash-style/RULE.md`
- **Depends**: None
- **Done when**:
  - The script finds `main: require build` by name and updates it, or
    creates it. The ruleset has:
    - the `build` check (integration 15368)
    - one approval, and approval of the last push
    - merge commits only
    - `require_extra_approval_for_unattributed_changes`
    - the admin bypass `always`
  - The script prints the ruleset after
  - It follows the bash style rule and passes `shellcheck`
  - `infra/README.md` says what it sets and that it runs by hand
- **Verify**: `shellcheck infra/protect-main.sh`

### 6. The path figure
- **Status**: Done
- **Goal**: `path.svg` shows the path with the new merge gate
- **Boundary**: `web/docs/architecture/kobo/path.svg`
- **Key files**: `web/docs/contributing/conventions.md` (Diagrams),
  `specs/0043-kobo-github-app/design.md` (Docs: what each figure
  holds), `web/docs/architecture/kobo/path.svg`
- **Depends**: None
- **Done when**:
  - It shows these steps in order:
    - idea, `kobo new`, planning with you, `kobo number`, approve
    - `kobo run`: build, verify, fix tasks
    - the pull request as the app
    - you approve and turn on auto-merge
    - GitHub merges on `build`, deploy
  - The two decisions stand out
  - It follows every rule of the Diagrams section, and its title says
    what it shows in plain sentences
- **Verify**: `go test ./cmd/openkata-web/...`

### 7. The one-task figure
- **Status**: Done
- **Goal**: `task.svg` shows one task from files in to a commit on the
  host, and replaces `vm.svg`
- **Boundary**: `web/docs/architecture/kobo/task.svg` (new)
- **Key files**: `web/docs/architecture/kobo/vm.svg`,
  `web/docs/contributing/conventions.md` (Diagrams),
  `specs/0043-kobo-github-app/design.md` (Docs)
- **Depends**: None
- **Done when**:
  - It shows, top to bottom:
    - the host packs the files at `HEAD`
    - the builder works in the VM with no `.git` and no GitHub token
    - the msb proxy adds the token on requests to the harness's API
    - the files come back
    - the host checks and commits
    - a rejected check starts a new VM, up to the task's tries
  - It follows every rule of the Diagrams section
- **Verify**: `go test ./cmd/openkata-web/...`

### 8. The concurrency figure
- **Status**: Done
- **Goal**: `concurrency.svg` shows the concurrency table as bars
- **Boundary**: `web/docs/architecture/kobo/concurrency.svg` (new)
- **Key files**: `web/docs/architecture/kobo.md` (Concurrency),
  `web/docs/contributing/conventions.md` (Diagrams)
- **Depends**: None
- **Done when**:
  - Horizontal bars for 1, 2, 3 and 5 at once, with lengths in
    proportion to 135, 89, 82 and 79 steps
  - Each bar is labeled with its count and saving
  - It follows every rule of the Diagrams section
- **Verify**: `go test ./cmd/openkata-web/...`

### 9. The spec number figure
- **Status**: Done
- **Goal**: `number.svg` shows how `kobo number` reserves a number
- **Boundary**: `web/docs/architecture/kobo/number.svg` (new)
- **Key files**: `internal/factory/number.go`,
  `web/docs/contributing/conventions.md` (Diagrams)
- **Depends**: None
- **Done when**:
  - It shows these steps:
    - the `specs/` folders and every local and remote branch name
      being scanned
    - the highest number plus one
    - the rename
    - the push as the app that reserves it
    - a taken name going to the next number
  - It follows every rule of the Diagrams section
- **Verify**: `go test ./cmd/openkata-web/...`

### 10. The verification figure
- **Status**: Done
- **Goal**: `verify.svg` sets the verifier and the reviewer side by
  side
- **Boundary**: `web/docs/architecture/kobo/verify.svg` (new)
- **Key files**: `.agents/skills/kobo-verify/SKILL.md`,
  `.agents/skills/kobo-review/SKILL.md`,
  `internal/factory/verify.go`,
  `web/docs/contributing/conventions.md` (Diagrams)
- **Depends**: None
- **Done when**:
  - Each column, in a fresh VM, shows what it gets, what it never
    gets, the report it writes, and a failure becoming a fix task.
    The contents follow the code, not the workshop page
  - It follows every rule of the Diagrams section, stacking the two
    columns if they do not fit in about 480 units
- **Verify**: `go test ./cmd/openkata-web/...`

### 11. The status figure
- **Status**: Done
- **Goal**: `status.svg` shows the phases of `kobo status`
- **Boundary**: `web/docs/architecture/kobo/status.svg` (new)
- **Key files**: `internal/factory/status.go` (`phase`),
  `web/docs/contributing/conventions.md` (Diagrams)
- **Depends**: None
- **Done when**:
  - It shows planning, approved, building, verifying, verified, pull
    request open and merged in order, with failed as a side branch
  - It shows what moves an item between them
  - It shows that a running build or verification comes first, as
    `phase` decides
  - It follows every rule of the Diagrams section
- **Verify**: `go test ./cmd/openkata-web/...`

### 12. The kobo docs page
- **Status**: Done
- **Goal**: `kobo.md` describes the app, the new merge gate, and holds
  the six figures
- **Boundary**: `web/docs/architecture/kobo.md`,
  `web/docs/architecture/kobo/vm.svg` (removed)
- **Key files**: `specs/0043-kobo-github-app/design.md` (Docs),
  `specs/0043-kobo-github-app/spec.md`, the six figures
- **Depends**: 4, 5, 6, 7, 8, 9, 10, 11
- **Done when**:
  - Every change the design's Docs section lists is made. These
    include the sections "The GitHub App", "Spec numbers",
    "Verification and review" and `kobo status`
  - The commands table has `kobo push`
  - Each figure is linked, and its alt text is its `<title>`, word for
    word. `vm.svg` is removed and nothing links it
  - The page says no step that the code does not do
- **Verify**: `go test ./cmd/openkata-web/... && make ci ONLY=templates,tests`

### 13. The other text
- **Status**: Done
- **Goal**: Agent instructions say that kobo pushes as the app
- **Boundary**: `AGENTS.md` (Git, The factory),
  `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`
- **Key files**: `specs/0043-kobo-github-app/design.md` (Docs)
- **Depends**: 4
- **Done when**:
  - `AGENTS.md` says `kobo number`, `kobo run` and `kobo push` push as
    the app
  - `AGENTS.md` says that once a kobo branch's pull request is open,
    the branch is pushed with `kobo push`, never `make push`
  - `kobo-plan` says `kobo number` pushes as the app, with a
    changelog entry under Unreleased
- **Verify**: `make ci`

### 14. Fix what make ci found in round 1
- **Status**: Done
- **Note**: Closed by the user. The only failure was the writing check
  on `brief.md`, which holds the user's words. `scripts/ci.sh` now
  leaves `specs/*/brief.md` out of that check
- **Goal**: Fix what make ci found in round 1
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- writing failed:
  specs/0043-kobo-github-app/brief.md:6: long (45 words), tangled (3 clauses) | Flow: the user plans and grills the spec, agents write the code and review it locally, kobo opens the PR as the app, the user reads it, approves it and enables auto-merge, and GitHub merges once the build check passes, which deploys. kobo never merges.
  specs/0043-kobo-github-app/brief.md:6: long (55 words), tangled (3 clauses), long aside in parentheses (weak) | Why: kobo stops acting with the user's full gh login (the app is installed on this one repo, with contents and pull request permissions and short-lived tokens), and the ruleset 'main: require build' can then require one approval and approval of the last push, so a push after the approval waits for a new one.
  specs/0043-kobo-github-app/brief.md:6: long (57 words), tangled (3 clauses) | Also update kobo's docs (web/docs/architecture/kobo.md and its diagrams) to match /Users/niko.kivela/.agent/diagrams/kobo-workshop.html: the merge gate becomes approve plus auto-merge, and add what the page has and the docs lack: how a spec number is reserved, the phases of kobo status, and the verifier and reviewer side by side.
  
  Failed: writing. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 15. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0043-kobo-github-app/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 16. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0043-kobo-github-app/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 17. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0043-kobo-github-app/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 18. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0043-kobo-github-app/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 19. Fix what make ci found in round 3
- **Status**: Done
- **Note**: Fixed by the user. The alt text of `task.svg` in `kobo.md`
  now matches its title, and `protect-main.sh` marks its constants
  `readonly`
- **Goal**: Fix what make ci found in round 3
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that make ci found is fixed
- **Verify**: Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`
- **Details**: the output of the failed checks:
  
  ```text
  --- tests failed:
  ok  	github.com/tovrleaf/openkata/cmd/changelog	0.237s
  ok  	github.com/tovrleaf/openkata/cmd/docs-dates	0.215s
  ok  	github.com/tovrleaf/openkata/cmd/generate-versions	0.023s
  ok  	github.com/tovrleaf/openkata/cmd/kobo	0.042s
  ok  	github.com/tovrleaf/openkata/cmd/measure	1.103s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-mcp	0.014s
  --- FAIL: TestDiagramTitlesMatchAltText (0.00s)
      docs_embedded_test.go:193: architecture/kobo/task.svg <title> = "The host packs the files at HEAD and sends them to a VM. The builder works there with no .git and no GitHub token. The VM reaches Claude through the msb proxy, which adds the token. GitHub gets no token and no route. The files come back, and the host checks and commits. A rejected check starts a new VM, up to the task's tries.", want the alt text in architecture/kobo.md: "The host packs the files at HEAD and sends them to a VM. The builder works there with no .git and no GitHub token. The msb proxy adds the token on requests to the harness's API. The files come back, and the host checks and commits. A rejected check starts a new VM, up to the task's tries."
  FAIL
  FAIL	github.com/tovrleaf/openkata/cmd/openkata-web	1.036s
  ok  	github.com/tovrleaf/openkata/cmd/openkata-web/templates	0.004s
  ok  	github.com/tovrleaf/openkata/cmd/release	0.023s
  ok  	github.com/tovrleaf/openkata/cmd/site-version	0.016s
  ok  	github.com/tovrleaf/openkata/cmd/stats-fetch	0.060s
  ok  	github.com/tovrleaf/openkata/internal/analytics	0.001s
  ok  	github.com/tovrleaf/openkata/internal/assets	0.002s
  ok  	github.com/tovrleaf/openkata/internal/changelog	0.555s
  ok  	github.com/tovrleaf/openkata/internal/docsdates	0.133s
  ok  	github.com/tovrleaf/openkata/internal/evalresults	0.001s
  ok  	github.com/tovrleaf/openkata/internal/evals	0.194s
  ok  	github.com/tovrleaf/openkata/internal/exclude	0.001s
  ok  	github.com/tovrleaf/openkata/internal/factory	1.718s
  ok  	github.com/tovrleaf/openkata/internal/ghapp	0.244s
  ok  	github.com/tovrleaf/openkata/internal/gittest	0.002s
  ok  	github.com/tovrleaf/openkata/internal/measurements	0.121s
  ok  	github.com/tovrleaf/openkata/internal/sandbox	1.176s
  ok  	github.com/tovrleaf/openkata/internal/settings	0.002s
  ok  	github.com/tovrleaf/openkata/internal/siteversion	0.027s
  ok  	github.com/tovrleaf/openkata/internal/versionindex	0.001s
  ok  	github.com/tovrleaf/openkata/scripts	1.071s
  ?   	github.com/tovrleaf/openkata/web/docs	[no test files]
  ?   	github.com/tovrleaf/openkata/web/static	[no test files]
  FAIL
  
  Failed: tests. See web/docs/contributing/checks.md.
  make: *** [mk/dev.mk:16: ci] Error 1
  ```

### 20. Fix what the verifier found in round 3
- **Status**: Done
- **Note**: Fixed by the user. The alt text of `task.svg` in `kobo.md`
  now matches its title, and `protect-main.sh` marks its constants
  `readonly`
- **Goal**: Fix what the verifier found in round 3, in `specs/0043-kobo-github-app/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 21. Fix what the reviewer found in round 4
- **Status**: Done
- **Note**: Fixed by the user. The `Reserve` tests push to the bare
  remote by its path, so they fail when the fetch after the push is
  gone
- **Goal**: Fix what the reviewer found in round 4, in `specs/0043-kobo-github-app/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-21, task 1: feat(settings): add factory.github_app.app_id

- 2026-12-21, task 5: feat(infra): set the main ruleset that requires approval

- 2026-12-21, task 2: feat(ghapp): add the package that acts as the GitHub App

- 2026-12-21, task 3: feat(factory): push through a function as the GitHub App

- 2026-12-21, task 6: docs(kobo): show the merge gate in the path figure

- 2026-12-21, task 4: feat(kobo): act as the GitHub App in run, number and push

- 2026-12-21, task 7: docs(kobo): add the one-task figure

- 2026-12-21, task 8: docs(kobo): add the concurrency figure

- 2026-12-21, task 9: docs(kobo): add the spec number figure

- 2026-12-21, task 10: docs(web): add the verification figure of kobo

- 2026-12-21, task 13: docs(kobo): say that kobo pushes as the GitHub App

- 2026-12-21, task 11: docs(kobo): add the status figure

- 2026-12-21, task 12: docs(kobo): describe the GitHub App and add the six figures

- 2026-12-21, task 15: fix(ghapp): push no tags and fix the path figure text

- 2026-12-21, task 16: fix(kobo): keep a reserved number when the fetch fails

- 2026-12-21, task 17: fix(kobo): fix what the verifier found in round 2

- 2026-12-21, task 18: docs(kobo): fix the merge and push rules in the docs
