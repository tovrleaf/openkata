# Design: kobo Opens Its Pull Requests as a GitHub App

## Architecture

### A new package: `internal/ghapp`

It holds everything that talks to GitHub as the app, with the standard
library only (`notes/token.md`).

```go
// App is a GitHub App installed on one repository.
type App struct {
	ID      int64
	KeyFile string // ~/.config/openkata/github-app.pem
	Repo    string // owner/name, from origin
	API     string // https://api.github.com; a test server in tests
	PushURL string // https://x-access-token@github.com/owner/name.git; a bare repo in tests
	Client  *http.Client
}

func FromSettings(appID int64, originURL string) (*App, error)
func (a *App) Check() error                            // set up? no network
func (a *App) Token(ctx context.Context) (string, error)
func (a *App) CreatePR(ctx context.Context, token, branch, title, body string) (string, error)
func (a *App) Push(g Runner, token string, args ...string) error
func CheckRewrite(g Runner, url string) error
```

- `FromSettings` parses `origin` in both forms,
  `git@github.com:owner/name.git` and `https://github.com/owner/name`,
  and sets `PushURL` to the user-named HTTPS form
- `Check` needs no network. It fails with `ErrNotSetUp` and a message
  that names the missing piece. The missing piece is one of these:
  - no `factory.github_app.app_id` in `openkata.yaml`
  - no key file
  - a key that is not an RSA key
  - an `origin` that is not on github.com

  Each message points to the "The GitHub App" section of the kobo docs
- `Token` signs a JWT with RS256. The JWT has `iat` now − 60 s, `exp`
  now + 9 min and `iss` the app ID. `Token` then asks
  `GET /repos/{repo}/installation`, then
  `POST /app/installations/{id}/access_tokens`. A 404 on the first call says
  the app is not installed on the repository. The key may be PKCS#1 or
  PKCS#8
- `CreatePR` calls `POST /repos/{repo}/pulls` with `base: main` and
  returns `html_url`. GitHub's error message is passed on
- `Push` runs `git push <PushURL> args...` with the token in the
  environment only:

  ```text
  GIT_TERMINAL_PROMPT=0
  GIT_CONFIG_COUNT=2
  GIT_CONFIG_KEY_0=credential.helper   GIT_CONFIG_VALUE_0=
  GIT_CONFIG_KEY_1=credential.helper
  GIT_CONFIG_VALUE_1=!f() { test "$1" = get || exit 0; echo "password=${OPENKATA_APP_TOKEN}"; }; f
  OPENKATA_APP_TOKEN=<token>
  ```

  It calls `CheckRewrite` first, and replaces the token with `<token>`
  in any output or error it returns
- `CheckRewrite` reads `git config --get-regexp
  '^url\..*\.(push)?insteadof$'` and fails when any value is a prefix
  of the push URL, naming the rule. This catches a rewrite to SSH,
  which would push as me without an error (`notes/push.md`)

`Runner` is the small interface `factory.Git` already meets
(`RunIn(env, stdin, args...)`), so `ghapp` does not import `factory`.

### Settings

`internal/settings` gets `factory.github_app.app_id`, an integer, zero
by default. `openkata.yaml` sets it to 6324720. The key path is fixed.
There is no setting for it, like the Claude token.

### Pushes in `internal/factory`

- `Publisher.Push()` becomes `Push(branch string) error`.
  `GHPublisher` goes, and `AppPublisher` takes its place:
  - `PRFor` still asks `gh`, so reads stay as they are
  - `Push` mints a token and calls `App.Push(g, token, branch)`, then
    `git fetch origin <branch>` and `git branch -u origin/<branch>`
  - `Create` mints a token and calls `CreatePR`

  A token is minted for each call. It lasts an hour, and a run reaches
  the PR step once
- `Reserve` takes the push as a function instead of pushing itself:

  ```go
  type PushFunc func(args ...string) error
  func Reserve(g Git, remote string, push PushFunc, out io.Writer) (int, string, error)
  ```

  It still reads (`fetch`, `ls-remote`) from `remote`. It calls
  `push("-q", "--force-with-lease=refs/heads/<name>:", <name>)` and
  then fetches and sets the upstream itself, since the push no longer
  goes to `remote`. Tests pass a function that pushes to the bare
  test remote
- `PullRequest.Open` prints
  `Opened <url>. Approve it and turn on auto-merge; kobo never merges.`,
  and for an open pull request, `... Push new commits with kobo push.`

### Commands in `cmd/kobo`

- A helper, `newApp(root)`, loads the settings, reads `origin` and
  returns the `ghapp.App` after `Check`
- `kobo run` calls `newApp` before it starts any VM. Without the app it
  stops at once, before an hour of building, with the setup message.
  The PR step uses `AppPublisher`
- `kobo number` passes a `PushFunc` that mints a token and calls
  `App.Push`. Without the app it stops before it renames the branch
- `kobo push` (new, `cmd/kobo/push.go`) pushes the current branch as
  the app. It refuses `main` and a detached HEAD, prints what it
  pushed, and prints the pull request when there is one. It pushes
  only the branch

### The ruleset

`infra/protect-main.sh` is rewritten. It finds the ruleset
`main: require build` by name with `gh api`. It updates the ruleset,
or creates it when it is missing. The body is the one tested in
`notes/approval.md`. It requires the `build` check (integration
15368), one approval, approval of the last push and merge commits
only. It keeps the admin bypass `always`. It prints
the ruleset's ID and rules after. The user runs it after this work
item merges.

### Docs

`web/docs/architecture/kobo.md` changes in these places:

- The intro, step 6 and step 7 of the path, and "Your two decisions".
  They say that kobo pushes and opens the pull request as the app. I
  approve it and turn on auto-merge. GitHub merges when `build`
  passes, and the merge deploys
- A new section, "The GitHub App". It says:
  - why the app exists: my approval, and no full login
  - how to make it. Give it the permissions Contents, Pull requests
    and Workflows read and write, and no webhook. Install it on the
    repository. Put the key in `~/.config/openkata/github-app.pem` with
    mode 600, and the ID in `openkata.yaml`
  - why every push must be the app's
  - `kobo push`
  - the `insteadOf` check
- A new section, "Spec numbers", with its figure
- "kobo status" gets its own section with the phases figure, naming
  the phases as `internal/factory/status.go` has them
- A new section, "Verification and review", with its figure and a
  table: what each asks, gets, never gets, writes, and what becomes a
  task. The names follow the code. The verifier follows the
  `spec-validator` profile and `kobo-verify`. The reviewer follows the
  `kobo-review` skill with no profile. The commands are
  `/kobo-verify-spec` and `/kobo-review-code`
- "Concurrency" gets its bars figure above the table
- The commands table gets `kobo push`

The six figures, each a hand-drawn SVG in `web/docs/architecture/kobo/`
that follows the Diagrams rules of `contributing/conventions.md`,
about 440–480 units wide, top to bottom:

| File | Figure |
|---|---|
| `path.svg` (changed) | idea → `kobo new` → plan with you → `kobo number` → approve → `kobo run` (build, verify, fix tasks) → PR as the app → you approve + auto-merge → GitHub merges on `build` → deploy. The two decisions stand out |
| `task.svg` (new, replaces `vm.svg`) | one task as a sequence: host packs files at `HEAD`, VM builder works, the msb proxy adds the token on requests to the harness's API, the VM has no `.git` and no GitHub token, files come back, the host checks and commits, a rejected check starts a new VM up to the task's tries |
| `concurrency.svg` (new) | bars for 1, 2, 3 and 5 at once: 135, 89, 82 and 79 steps |
| `number.svg` (new) | scan `specs/` and every branch name, highest + 1, rename, push as the app; a taken name tries the next number |
| `verify.svg` (new) | the verifier and the reviewer side by side, each in a fresh VM: what each gets, what each never gets, the report each writes, and a failure becoming a fix task |
| `status.svg` (new) | the phases of `kobo status`: planning → approved → building → verifying → verified → pull request open → merged, and failed |

The path figure's steps go in the numbered list below it, as now. Each
figure's `<title>` is its alt text in `kobo.md`, word for word. The
build's test checks that.

`AGENTS.md` changes in Git and The factory. It says that kobo pushes
as the app, and names `kobo push`. `kobo-plan`'s note on the
`kobo number` push says the same. `infra/README.md` says what
`protect-main.sh` sets.

## Decisions

- **The token is minted per use and held in memory.** No cache file:
  a minted token lasts an hour and costs two requests
- **The push URL names the user.** It is the only form that both skips
  my `insteadOf` rule and keeps the token out of the URL
- **Reads stay on `gh`.** `kobo status` and the open-PR check read with
  my login. Reading acts on nothing, and `kobo status` then works
  without the app
- **`kobo run` checks the app before it builds**, as well as failing
  at the PR step if the token cannot be minted. A run that stops at
  the PR step keeps `run.Verified`, so `kobo run` goes straight back to
  the pull request
- **`vm.svg` is replaced** by `task.svg`. Both show what goes into a
  VM. The new one also shows the commit on the host and the retry
- **The ruleset is a script**, as `infra/` does for the rest. A factory
  task cannot reach GitHub, and the user decides when it changes

## Dependencies

- The app `openkata-kobo`, ID 6324720, installed on
  `tovrleaf/openkata`, with Contents, Pull requests and Workflows read
  and write. Made on 2026-12-21
- The key at `~/.config/openkata/github-app.pem`, mode 600
- `gh` stays for reads and for `infra/protect-main.sh`
