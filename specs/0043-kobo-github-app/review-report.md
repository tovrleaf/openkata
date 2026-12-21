# Review

## Findings

### Missing docs: the conventions page contradicts the new ruleset and push rules

- **Where**: `web/docs/contributing/conventions.md:100` and
  `web/docs/contributing/conventions.md:110`
- **What**: The page still says "Merge with a merge commit, or
  rebase". It also says the one push exception is `make push YES=1`
  when an agent opens a pull request. `infra/protect-main.sh` now sets
  `allowed_merge_methods: ["merge"]`, so GitHub refuses a rebase merge
  on `main`. AGENTS.md now lets `kobo number`, `kobo run` and
  `kobo push` push as the app. Once a kobo pull request is open, it
  says to push with `kobo push`, never `make push`. A contributor who
  follows the conventions page picks a merge method the ruleset
  refuses, and pushes a kobo branch with `make push`. That push is
  made with their own key, which `kobo.md` says makes their approval
  stop counting.
- **Fix**: Say that pull requests merge with a merge commit only. Add
  the kobo pushes to the exception, as AGENTS.md lists them.

## Suggestions

- `web/docs/architecture/kobo.md`: "The GitHub App" says that an
  `insteadOf` rule for `https://github.com/` would rewrite the push,
  and that kobo stops on it. It would not: the push URL is
  `https://x-access-token@github.com/...`, which that prefix does not
  match. `TestCheckRewrite` ("user form") asserts that kobo lets such
  a rule through. Name a rule that does match, such as one for
  `https://x-access-token@github.com/`, or say that the userinfo in the
  URL keeps the common rule from matching.
- `web/docs/architecture/kobo.md`: the YAML example under "The
  settings" lists every `factory` key except `github_app`. Add
  `github_app: { app_id: ... }` so the example matches `openkata.yaml`.
- `cmd/kobo/number.go:36`: `loadApp` runs before `Reserve`. So
  `kobo number` on a numbered branch now fails when the app is not
  set up, though it pushes nothing. Load the app
  lazily inside the push function, or check for a numbered branch
  first.
- `internal/ghapp/ghapp.go:1160`: `OPENKATA_APP_TOKEN` is in the
  environment of the whole `git push`, so any `pre-push` hook in the
  repository sees the token. That conflicts with the claim in
  `kobo.md` that the token never reaches a log. Consider
  `--no-verify`, or say in the docs that hooks run with the token.
- `infra/protect-main.sh:467`: check that the API accepts
  `require_extra_approval_for_unattributed_changes`. I could not
  confirm it is a documented `pull_request` rule parameter. An unknown
  key may make the POST or PUT fail with 422.
- `infra/protect-main.sh`: the old script blocked force pushes and
  deletions. The ruleset has no `non_fast_forward` or `deletion` rule.
  The `pull_request` rule blocks most direct pushes, but listing both
  rules states the intent and keeps it if the PR rule changes.

One docs finding: the conventions page contradicts the new merge
ruleset and push rules. The GitHub App code is sound and its tests pass.
