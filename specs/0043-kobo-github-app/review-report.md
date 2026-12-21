# Review

## Findings

None.

## Suggestions

- `internal/factory/pr.go:330`: `AppPublisher.Push` returns an error
  when the push works but the fetch from `origin` or `setUpstream`
  then fails. `PullRequest.Open` then stops with "pushing ...", and
  no pull request opens, though the branch is on GitHub. A rerun
  recovers. `Reserve` only warns in the same case, and the publisher
  could do the same.
- `infra/protect-main.sh:53`: `gh api repos/.../rulesets` returns
  only the first page. On a repository with more than 30 rulesets,
  the script would miss the existing one and create a duplicate.
  `--paginate` would fix it.
- `infra/protect-main.sh:11`: the ruleset name is in the JSON body
  and again in `NAME`. Building the body with `jq --arg` would keep a
  single copy of the name.
- `internal/ghapp/ghapp_test.go:153`: the fake server's `X-Fail`
  branch is dead, because no test sets that header. Drop it, or add
  the test it was meant for.
- `internal/ghapp/ghapp.go:61`: `FromSettings` sets a default
  `http.Client` that `client()` already gives when `Client` is nil.
  One of them can go.
- `scripts/ci.sh:60` and the new `status`, `concurrency`, `verify` and
  `task` diagrams, with the "Verification and review" section of
  `web/docs/architecture/kobo.md`, are not part of the GitHub App
  change. Name them in the pull request description, or move them to
  their own pull request.
- `web/docs/architecture/kobo.md`: one line in "The GitHub App"
  (ending "from matching. So kobo checks for such a rule before") and
  the reflowed alt text of `path.svg` are not wrapped like the
  surrounding prose.

Summary: no findings; the GitHub App push and pull request path is
sound, its tests pass, and the suggestions are small.
