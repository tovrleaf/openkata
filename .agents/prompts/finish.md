# Finish

Finish the branch of the current worktree after its pull request is
merged. Wait for the merge if the pull request is still open. Then
stop any server still running in the worktree, remove the
worktree, delete the local branch and close the Herdr space.

Run this inside the worktree you want to finish. Invoking it is the
request that [`HERDR.md`](../../HERDR.md) asks for before a worktree
is removed. Closing the space ends this session, so the last step
tells the user what happens before it runs.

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
2. **Find the pull request.** Run
   `gh pr view --json state,mergedAt,url` in the worktree.
   - `MERGED`: go to step 4.
   - `OPEN`: go to step 3.
   - `CLOSED`, or no pull request: stop. Tell the user what you
     found and ask what to do. Do not remove anything.
3. **Wait for the merge.** Check the state once a minute, for
   at most 30 minutes. Tell the user this before you start. Wait
   in a monitor or a background command, not with a foreground
   `sleep`:

   ```bash
   for _ in $(seq 30); do
     state="$(gh pr view --json state --jq .state)"
     [[ "${state}" != OPEN ]] && break
     sleep 60
   done
   echo "${state}"
   ```

   Then act on the state as in step 2. If the pull request is
   still open after 30 minutes, stop and tell the user to run
   `/finish` again later.
4. **Bring local main up to date.** Run
   `git -C "${root}" fetch origin`. Then find where `main` is
   checked out, with `git -C "${root}" worktree list --porcelain`:
   - In the main checkout, with a clean `git -C "${root}" status
     --porcelain`: run
     `git -C "${root}" merge --ff-only origin/main`.
   - Not checked out anywhere: run
     `git -C "${root}" fetch origin main:main`.
   - Anywhere else, or the main checkout has changes: stop and tell
     the user. Local `main` must hold the merge before the branch
     can be removed.

   If the fast-forward fails, stop and show the error.
5. **Check the merge.** Run
   `git -C "${root}" merge-base --is-ancestor "<branch>" main`.
   If it fails, stop. Explain that the branch tip isn't in `main`.
   This happens after a squash or rebase merge, or when the branch
   has commits that weren't merged. Do not force the removal.
6. **Find servers in the worktree.** Closing the space ends its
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

   The rest are the servers to stop.
7. **Tell the user, then remove.** In the same reply, before the
   commands, tell the user:
   - which pull request was merged, with its URL
   - which servers will be stopped, by process ID and name
   - that the worktree and the local branch `<branch>` will be
     removed, and the remote branch kept
   - that the Herdr space closes last, which ends this session

   Stop the servers with `kill <pid>...`, without `-9`. Check
   after five seconds with `ps -p <pid>`. If one still runs, stop
   and tell the user. Do not remove anything.

   Then run the main checkout's copy of the script, from the main
   checkout:

   ```bash
   cd "${root}" && scripts/worktree.sh remove "<branch>"
   ```

   The script checks again for uncommitted changes and for the
   merge. If it stops, show its message to the user.

## Constraints

- Run only in the Herdr app and inside a worktree under
  `.worktrees/`.
- Leave the remote branch alone.
- Never delete the branch or remove the worktree by hand. Let
  `scripts/worktree.sh` do it.
- Never force anything: no `--force` on a merge, fetch or push,
  and no `kill -9`.
- Do nothing after the removal command. The session may already be
  gone.
