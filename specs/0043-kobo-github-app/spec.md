---
status: Implementing
depth: Deep
---

# kobo Opens Its Pull Requests as a GitHub App

## Story

As the maintainer, I want kobo to push and open its pull requests as
a GitHub App, so that I can approve them on GitHub. Then the ruleset
on `main` can require an approval, and a push made after my approval
waits for a new one.

The flow becomes this. I plan and grill the spec. Agents build the
code and review it on my machine. kobo opens the pull request as the
app. I read it, approve it and turn on auto-merge. GitHub merges once the
`build` check passes, and the merge deploys. kobo never merges.

As the maintainer, I also want kobo's docs to show how it works, with
the figures of the workshop page drawn for the docs.

## Background

Checked on 2026-12-21, on branch `feature/0043-kobo-github-app`:

- kobo pushes with my own login. `kobo number` runs `git push` to
  `origin` (`internal/factory/number.go`), and `kobo run` runs `make
  push YES=1` and `gh pr create` (`internal/factory/pr.go`,
  `GHPublisher`). `origin` is an SSH remote
- I author every kobo pull request, and GitHub never lets the author
  of a pull request approve it. So the ruleset `main: require build`
  (id 29949900) requires the `build` check and no approval. Repository
  admins may bypass it, with `bypass_mode: always`
- The repository allows auto-merge. I merge by turning it on after I
  read the pull request
- `infra/protect-main.sh` still sets the old branch protection, with
  no review. The ruleset was made by hand
- `kobo status` reads pull requests with `gh pr list`
  (`internal/factory/status.go`). It shows the phases planning,
  approved, building, verifying, verified, failed, pull request open
  and merged
- `web/docs/architecture/kobo.md` has two figures, `kobo/path.svg` and
  `kobo/vm.svg`. Its path ends with "You review and merge"
- The workshop page is `~/.agent/diagrams/kobo-workshop.src.html`,
  dated 2026-12-14. It has six figures: the path with the two
  decisions, one task, concurrency, spec numbers, the verifier's
  inputs, and the phases of `kobo status`. It is older than the code:
  it names git hooks, the `spec-validator` profile for both checks and
  `/verify-spec` commands. The code wins where they differ

## Requirements

### The app

1. A GitHub App, `openkata-kobo` (app ID 6324720), is installed on
   this repository, with Contents, Pull requests and Workflows read and
   write, and no webhook. I make it by hand, and the docs say how.
   kobo's code never names the app: it works with any app ID
2. `openkata.yaml` names the app's ID under `factory.github_app`. It
   holds no secret. The private key is read from
   `~/.config/openkata/github-app.pem`
3. kobo finds the installation for the repository of `origin` itself,
   and mints an installation token when it needs one. The token lives
   in memory only. It never goes into a VM, a file, a command line, a
   log or a report

### Pushes and pull requests

4. Every push kobo makes goes through the app. These are the push of
   `kobo number`, the push of `kobo run` before it opens the pull
   request, and the push of the new `kobo push`
5. `kobo push` pushes the current work item's branch as the app. I
   use it for commits made after the pull request opened, so that I
   can approve them
6. kobo pushes only the branch, never tags, to
   `https://x-access-token@github.com/<owner>/<repo>.git`, a URL that
   no `insteadOf` rule for `https://github.com/` rewrites. The token
   reaches git only through the environment of that one push. `origin`
   stays as it is, and after a push the branch tracks
   `origin/<branch>` as before
7. Before it pushes, kobo checks that git will not rewrite the push
   URL. If a rule would, it stops and names the rule, because the push
   would go out as me
8. `kobo run` opens the pull request as the app, with the same title,
   body and base as today
9. The app may not be set up, or the key or installation may be
   missing. Then the command that needs it stops with a message. The
   message says what is missing and points to the docs. It never falls
   back to my login. A `kobo run` that stops this way keeps its
   verified state, and runs again from the pull request step
10. After opening the pull request, kobo prints that I approve it and
   turn on auto-merge. When the branch has an open pull request
   already, it says to push new commits with `kobo push`
11. Commits stay authored by me and made on the host, as today
12. `kobo status` keeps reading pull requests as it does now

### The ruleset

13. `infra/protect-main.sh` sets the ruleset `main: require build`.
    It requires the `build` check, one approval, approval of the last
    push and merge commits only. It keeps the admin bypass as it is. It
    creates the ruleset or updates it by name, so it can run again. I
    run it after this work item merges

### Docs

14. `web/docs/architecture/kobo.md` says the merge gate is my approval
    plus auto-merge, and how to set up the app
15. The page has the six figures of the workshop page, redrawn to the
    Diagrams rules of `web/docs/contributing/conventions.md`:
    - the path, with my two decisions, ending in approve and
      auto-merge. Its steps are numbered text below the figure
    - one task: host, VM, proxy, Claude and GitHub
    - the concurrency table as bars
    - how a spec number is reserved
    - what the verifier and the reviewer get and never get, with a
      table that sets them side by side
    - the phases of `kobo status`, as the code has them
16. `AGENTS.md`, the `kobo-plan` and `kobo-pr` skills and any other
    text that says kobo pushes with `make push` or that I merge say
    what kobo does now

## Out of Scope

- kobo merging, approving or turning on auto-merge
- Running `infra/protect-main.sh`. I do that after the merge
- Making the app itself. That is done by hand in GitHub
- Pushing tags as the app
- `kobo status` reading as the app
- Pull requests I open myself, outside kobo. They merge with the admin
  bypass
- Removing the test repository `tovrleaf/kobo-app-test`. I delete it
  after the risk tests

## Rejected Approaches

- **Falling back to my login when the app is missing.** The pull
  request would be mine again, and I could not approve it. The gate
  would turn off without anyone seeing
- **Pushing to `https://github.com/...` with an auth header.** My
  `~/.gitconfig` rewrites that URL to SSH, so git pushed with my key
  and ignored the header (`notes/push.md`)
- **Setting `origin` to HTTPS.** My own pushes use SSH, and changing
  the remote changes them too. kobo pushes to the HTTPS URL directly
- **A token in the push URL or a credential file.** The token would
  show on a command line or stay on disk
- **Turning on auto-merge from a workflow with `GITHUB_TOKEN`.** A
  merge made with that token starts no workflow, so Deploy would not
  run
- **Removing the admin bypass.** My own pull requests could then never
  merge

## Risks

- **Approving the app's pull request** (`approval.md`). The ruleset
  requires one approval and approval of the last push. With that, I
  can approve a pull request that the app opened and pushed, even
  though I wrote its commits.
  **Passed.** A push by the app after my approval needed a new
  approval. A push made with my key made my approval not count, so
  every push to the branch must be the app's
- **Workflows on app pushes** (`workflows.md`). A push and a pull
  request made with the app's token start `build`, and the merge
  starts the deploy workflow. **Passed**
- **Pushing over HTTPS while `origin` is SSH** (`push.md`). Git takes
  the token from the environment, with no token on a command line, and
  the branch then tracks `origin`. **Passed** after one change. My
  `insteadOf` rule turned `https://github.com/` into SSH. So the push
  URL names the user, `https://x-access-token@github.com/...`, and
  kobo checks for rewrites
- **Branches that change workflows** (`workflow-files.md`). Without
  the Workflows permission, GitHub refuses a push that changes
  `.github/workflows/`. **Failed**, so the app has the Workflows
  permission, and the push then **passed**
- **Minting the token in Go** (`token.md`). The standard library signs
  the app's JWT with RS256, and GitHub trades it for an installation
  token. **Passed**

## Acceptance Criteria

- Without the key, `kobo run`, `kobo number` and `kobo push` stop with
  a message naming the missing piece, and push nothing
- No token appears in `kobo`'s output, its state files or its job
  logs. A test checks this
- `infra/protect-main.sh` follows the bash style rule, and its body
  sets the ruleset described above
- `kobo.md` has the six figures, each with a title that matches its alt
  text, and `make ci` passes

## Checked by Hand After the Merge

A VM cannot reach GitHub or run `shellcheck`, so the verifier does not
check these. I check them on the first kobo pull request after this
one:

- The app `openkata-kobo` is installed on the repository with the
  permissions of requirement 1, and no webhook
- `kobo run` on a verified work item pushes and opens the pull request
  as `openkata-kobo[bot]`, and I can approve it
- GitHub's activity log names the app as the pusher of every push
  kobo makes
- `infra/protect-main.sh` passes `shellcheck`, and running it sets the
  ruleset
