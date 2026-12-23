# Finish

Watch the pull request of the current worktree until it is merged
and deployed, then clean up. Fix a failed build by yourself and push
the fix. Alert the user only when they are needed. After the deploy
passes, stop any server still running in the worktree, remove the
worktree, delete the local branch and close the Herdr space.

The user runs this after approving a kobo pull request and turning
on auto-merge, or before merging their own. Run it inside the worktree you want to finish. Invoking
it is the request that [`HERDR.md`](../../HERDR.md) asks for before a
worktree is removed. It also lets you push fixes to this pull
request's branch, as [`AGENTS.md`](../../AGENTS.md) says. Closing
the space ends this session, so the last step tells the user what
happens before it runs.

## Alerts

The user is often away from this pane. Alert them only when they
must act or when `/finish` stops:

- a fix was pushed and the pull request needs them again: approval
  for a kobo one, a merge for their own
- a failure you cannot fix, or still failing after three fixes
- the pull request was closed, or auto-merge is off on a kobo one
- the deploy failed
- any check in the workflow below that stops

Send each alert with the `PushNotification` tool. It shows a desktop
notification, and reaches the user's phone when Remote Control is
connected. Keep it under 200 characters and lead with what to do,
such as "PR #64: fixed a shellcheck error, approve again". Write the
details in the pane too. Never alert for progress: a passing check,
a fix in progress or a wait.

## Workflow

1. **Check where you are.** Stop and say why if any check fails:
   - `HC_TERMINAL_ID` is set, so this runs in the Herdr app.
   - The top folder, from `git rev-parse --show-toplevel`, is
     under `<root>/.worktrees/`, where `<root>` is the main
     checkout:

     ```bash
     root="$(dirname "$(git rev-parse --path-format=absolute \
       --git-common-dir)")"
     ```

   - `git branch --show-current` names a branch. Call it
     `<branch>`.
   - `git status --porcelain` prints nothing. With uncommitted
     changes, the removal would stop later anyway.
2. **Find the pull request.** Run this in the worktree:

   ```bash
   gh pr view --json number,url,state,author,autoMergeRequest
   ```

   - `MERGED`: go to step 6.
   - `OPEN`: go to step 3. If it is a kobo one and
     `autoMergeRequest` is null, alert the user that auto-merge is
     off and watch anyway.
   - `CLOSED`, or no pull request: stop. Tell the user what you
     found and ask what to do. Do not remove anything.

   The pull request is a kobo one when its author is
   `app/openkata-kobo`. Push its fixes with `kobo push`. The user
   approves it, and auto-merge merges it.

   Any other was opened by the user. Push its fixes with
   `make push YES=1`. GitHub does not let the user approve their own
   pull request, so auto-merge never merges it. The user merges it
   with the admin bypass of the ruleset on `main`.
3. **Watch the pull request.** Tell the user once that you are
   watching it, and that you will alert them only when they are
   needed. Then repeat:
   1. Read the state:

      ```bash
      gh pr view --json state,mergeStateStatus,reviewDecision,headRefOid
      gh pr checks --json name,bucket,link
      ```

   2. Act on the first that holds:
      - `MERGED`: go to step 6.
      - `CLOSED`: alert the user and stop. Do not remove anything.
      - A check is in the `fail` bucket: go to step 4.
      - `mergeStateStatus` is `DIRTY`: the branch conflicts with
        `main`. Go to step 4.
      - All checks pass, and the pull request is still open after
        your last push: it waits for the user. Alert them once for
        each push, with the pull request's URL. Ask them to approve
        a kobo one, and to merge their own with the bypass.
   3. Wait for the next change in a background command, never with
      a foreground `sleep`. `gh event listen` returns on the next
      event of the pull request:

      ```bash
      p=com.github.pull_request
      events="${p}.state.changed.v1,${p}.review.submitted.v1"
      events+=",${p}.check_suite.status.changed.v1"
      events+=",${p}.merge_conflict.v1"
      gh event listen --resource "<url>" --event "${events}" \
        --timeout 23h
      ```

      If it fails with any status but 8, which means the timeout,
      poll the state once a minute in a background loop instead.
      Waiting for the user can take hours, so there is
      no limit. Then go back to reading the state.
4. **Fix the failure.** Find the cause:
   - A failed check: read its log with
     `gh run view <run-id> --log-failed`. The run ID is in the
     check's `link`.
   - A conflict: run `git fetch origin` and
     `git merge origin/main`, then resolve the conflicts.

   Some failures lie outside the code, such as a network error or a
   runner that died. For those, run `gh run rerun <run-id> --failed`
   once and go back to step 3. Pushing nothing keeps the user's
   approval of a kobo pull request.

   Otherwise reproduce the failure, if you can, and fix it in the
   worktree. Keep the fix to what makes the build pass. Do not
   change what the pull request does. If the fix needs a decision,
   such as a change to its behavior or its spec, alert the user and
   stop.

   For example, the build of pull request #64 failed because the
   build's `shellcheck` read a comment that started with
   "shellcheck" as a directive. The fix was a reworded comment.
5. **Push the fix.**
   1. Run `make ci`. Fix what it reports until it passes.
   2. Write the commit message to a file in the scratchpad, as
      [`rules/git-naming/RULE.md`](../../rules/git-naming/RULE.md)
      says. Check it with `make commit-check MSG=<file>`, then
      commit with `git commit -F <file>`.
   3. Push, without `--force`:
      - a kobo pull request: run `"${root}/bin/kobo" push` in the
        worktree. If `bin/kobo` is missing, build it first in the
        main checkout with `go build -o bin/kobo ./cmd/kobo/`.
      - any other: run `make push YES=1` in the worktree.

   Count the fixes for the same failure. After the third, alert the
   user with the cause and what you tried, and stop. Do not remove
   anything. Otherwise go back to step 3.
6. **Wait for the deploy.** The Deploy workflow runs on each push to
   `main`, and deploys only when the merge changed `cmd/`,
   `internal/`, `web/`, `go.mod` or `go.sum`. A run that deploys
   nothing still passes. Find the run of the merge commit:

   ```bash
   sha="$(gh pr view --json mergeCommit --jq .mergeCommit.oid)"
   gh run list --workflow deploy.yaml --commit "${sha}" \
     --json databaseId,status,conclusion
   ```

   The run can take a minute to appear, and queues behind an earlier
   deploy. Wait for it in a background command, such as
   `gh run watch <run-id> --exit-status`.
   - `success`: go to step 7.
   - Any other conclusion: alert the user with the failed job and
     the cause from `gh run view <run-id> --log-failed`, and stop.
     Do not remove the worktree. The fix goes to `main` in a new
     pull request.
7. **Bring local main up to date.** Run
   `git -C "${root}" fetch origin`. Then find where `main` is
   checked out, with `git -C "${root}" worktree list --porcelain`:
   - In the main checkout, with a clean `git -C "${root}" status
     --porcelain`: run
     `git -C "${root}" merge --ff-only origin/main`.
   - Not checked out anywhere: run
     `git -C "${root}" fetch origin main:main`.
   - Anywhere else, or the main checkout has changes: stop and alert
     the user. Local `main` must hold the merge before the branch
     can be removed.

   If the fast-forward fails, stop and show the error.
8. **Check the merge.** Run
   `git -C "${root}" merge-base --is-ancestor "<branch>" main`.
   If it fails, stop and alert the user. Explain that the branch tip
   isn't in `main`. This happens after a squash or rebase merge, or
   when the branch has commits that weren't merged. Do not force the
   removal.
9. **Find servers in the worktree.** Closing the space ends its
   terminals. A server started in the background or with `nohup`
   can outlive them and keep running from the deleted folder. List
   the processes whose working folder is in the worktree:

   ```bash
   dir="$(git rev-parse --show-toplevel)"
   lsof -a -d cwd -F pcn 2>/dev/null | awk -v d="${dir}" '
     /^p/{p=substr($0,2)} /^c/{c=substr($0,2)}
     /^n/{n=substr($0,2)
          if (n == d || index(n, d "/") == 1) print p, c}'
   ```

   Leave out these, which end with the session or the space:
   - this session and its parents: `claude` and the shell that
     runs the command, found by following `ps -o ppid= -p <pid>`
   - shells such as `zsh`, `bash` and `sh`
   - Claude's own helpers, such as `caffeinate`, and the `lsof`
     and `awk` of the command above
   - the background commands you started to wait, which you stop
     with their task ID

   The rest are the servers to stop.
10. **Tell the user, then remove.** In the same reply, before the
    commands, tell the user:
    - which pull request was merged, with its URL, and the fixes you
      pushed
    - that the deploy passed, with the run's URL
    - which servers will be stopped, by process ID and name
    - that the worktree and the local branch `<branch>` will be
      removed, and the remote branch kept
    - that the Herdr space closes last, which ends this session

    Stop the servers with `kill <pid>...`, without `-9`. Check
    after five seconds with `ps -p <pid>`. If one still runs, stop
    and alert the user. Do not remove anything.

    Then run the main checkout's copy of the script, from the main
    checkout:

    ```bash
    cd "${root}" && scripts/worktree.sh remove "<branch>"
    ```

    The script checks again for uncommitted changes and for the
    merge. If it stops, show its message to the user and alert them.

## Constraints

- Run only in the Herdr app and inside a worktree under
  `.worktrees/`.
- Fix and push without asking. Push only this pull request's branch,
  and only with `kobo push` or `make push YES=1`.
- Never approve, merge or close the pull request, and never turn
  auto-merge on or off.
- Leave the remote branch alone, except for pushing fixes.
- Never delete the branch or remove the worktree by hand. Let
  `scripts/worktree.sh` do it.
- Never force anything: no `--force` on a merge, fetch or push, no
  rebase of a pushed branch, and no `kill -9`.
- Do nothing after the removal command. The session may already be
  gone.
