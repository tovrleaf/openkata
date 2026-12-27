# Tasks: kobo run Rebases the Branch onto origin/main

Task 1 adds the sync: the fetch, the rebase and the conflict markers.
Task 2 turns a conflict into a resolve task and checks its result.
Task 3 makes the verifier, the reviewer, the evals, `make ci` and the
PR writer use a base hash in place of the local `main`. Task 4 pushes
with a lease. Tasks 1 and 3 run side by side, and task 6, the docs,
beside both. Task 5 wires it all into `kobo run`.

## Tasks

### 1. Sync the branch with origin/main
- **Status**: Done
- **Goal**: A function fetches `main` from `origin` and rebases the
  branch onto it, commits marked conflicts, and aborts on any other
- **Boundary**: `internal/factory/sync.go` (new),
  `internal/factory/sync_test.go` (new)
- **Key files**: `internal/factory/verify.go`, `internal/factory/pr.go`
  (`AppPublisher.Push`, which fetches today),
  `specs/0050-kobo-rebase-main/notes/fetch.md`,
  `specs/0050-kobo-rebase-main/notes/markers.md`
- **Depends**: None
- **Done when**:
  - `Sync` runs `git fetch -q origin main` with `GIT_TERMINAL_PROMPT=0`,
    and with `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` when neither
    `GIT_SSH_COMMAND` nor `core.sshCommand` is set (requirement 1)
  - It returns the hash of `origin/main` it rebased onto, whether the
    branch moved, and how many commits it moved (requirements 3 to 5)
  - When `origin/main` is an ancestor of `HEAD`, it changes nothing.
    It prints `origin/main has not moved.`, or `Rebased onto
    origin/main at <hash7>.` with the count (requirements 4 and 5)
  - A worktree with changes that are not committed fails before the
    rebase and names the files. A failed fetch fails with git's error,
    and the branch is left as it was (requirements 6 and 7)
  - It rebases with `-c merge.conflictStyle=diff3`. A file is marked
    when it has stages 2 and 3 and a line that starts with `<<<<<<< `.
    At a stop where every unmerged file is marked, it adds them and
    continues with no editor. It returns
    the files that conflicted, the old base, and the hash it rebased
    onto (requirement 8)
  - At a stop with any other unmerged file, it runs `git rebase
    --abort`. It returns an error that names the files. The error says
    to rebase onto `origin/main` by hand and run `kobo run` again. The
    branch is left as it was (requirement 12)
  - Tests use a bare repository as `origin`. They cover no move, a
    clean rebase, a dirty worktree and a failed fetch. They cover a
    conflict in two commits that ends with the markers committed. And
    they cover a delete conflict and a binary conflict, which abort.
    They call `gittest.Isolate` from `TestMain` if the package does not
    already
- **Verify**: `go test ./internal/factory/...`

### 2. Turn a conflict into a resolve task
- **Status**: Done
- **Goal**: A conflict the sync committed becomes a task in `tasks.md`.
  kobo refuses the task's work while a marker line is left
- **Boundary**: `internal/factory/resolve.go` (new),
  `internal/factory/resolve_test.go` (new), `internal/factory/apply.go`
  (the check before the commit), `internal/factory/apply_test.go`
- **Key files**: `internal/factory/sync.go`, `internal/factory/verify.go`
  (`fixTask`), `internal/factory/tasks.go`
- **Depends**: 1
- **Done when**:
  - From what `Sync` returned, kobo adds a Pending task titled `Resolve
    the conflicts of the rebase onto <hash7>`. Its Boundary is the
    files that conflicted, and it depends on no task. kobo commits
    `tasks.md` (requirement 9)
  - Its Details list each file and the `origin/main` commits that
    changed it since the old base, with their diffs, cut to 6000
    characters in all. They say that markers can stack when two
    commits changed the same lines (requirement 9)
  - The Applier fails a try of that task while one of its Boundary
    files has a line that starts with `<<<<<<< ` or `>>>>>>> `. The
    feedback names the file and line, as a failed check does
    (requirement 10)
  - Tests cover the task's fields and Details, and the cut at 6000
    characters. They cover a try that leaves a marker and fails, and
    one without markers that commits
- **Verify**: `go test ./internal/factory/...`

### 3. Diff against a base hash, not the local main
- **Status**: Done
- **Goal**: The verifier, the reviewer, the evals, `make ci` and the
  PR writer start at a base hash the caller gives
- **Boundary**: `internal/factory/verify.go` (`Verifier`, `Verify`,
  `ci`, `evals`), `internal/factory/verify_test.go`,
  `internal/factory/pr.go` (`PullRequest`, `write`),
  `internal/factory/pr_test.go`
- **Key files**: `scripts/ci.sh`, `internal/sandbox/microsandbox.go`
- **Depends**: None
- **Done when**:
  - `Verifier` and `PullRequest` take the base hash. The diffs, the
    changed skills and the logs start at it, and nothing reads `main`
    with `merge-base` (requirements 13 and 15)
  - `make ci` runs with `BASE=<hash>`, and the summary the verifier
    reads names that base (requirement 14)
  - A test makes the local `main` lag behind the base and checks that
    the diffs, the log and the `make ci` command use the base
  - `Verifier` gets an exported method that runs `make ci` alone and
    returns its Failure, for task 5 (requirement 17)
- **Verify**: `go test ./internal/factory/...`

### 4. Push with a lease
- **Status**: Done
- **Goal**: `kobo run` pushes the branch as the app with a lease on its
  hash on `origin`
- **Boundary**: `internal/factory/pr.go` (`AppPublisher.Push`),
  `internal/factory/apppublisher_test.go`
- **Key files**: `internal/ghapp/ghapp.go` (`Push`),
  `specs/0050-kobo-rebase-main/notes/lease.md`
- **Depends**: 3
- **Done when**:
  - Just before the push, it reads the branch's hash on `origin` with
    `git ls-remote origin refs/heads/<branch>`. It pushes with
    `--force-with-lease=refs/heads/<branch>:<hash>`. The hash is empty
    when the branch is not there (requirement 20)
  - A refusal with `(stale info)` returns an error that says the branch
    on `origin` changed since kobo fetched it. It does not retry
    (requirement 21)
  - `kobo push` and `kobo number` do not change (requirement 22)
  - Tests against a bare repository cover a branch that is not there, a
    rebased branch that replaces the one there, and a refused lease
- **Verify**: `go test ./internal/factory/...`

### 5. Sync in kobo run
- **Status**: Done
- **Goal**: `kobo run` syncs before the build, before each round and
  before the PR writer, and acts on what the sync found
- **Boundary**: `cmd/kobo/run.go`, `cmd/kobo/run_test.go`,
  `internal/factory/verify.go` (`Rounds`), `internal/factory/state.go`,
  `internal/factory/state_test.go`
- **Key files**: `internal/factory/sync.go`, `internal/factory/resolve.go`,
  `internal/factory/pr.go`
- **Depends**: 1, 2, 3, 4
- **Done when**:
  - The run state keeps the base hash of the last sync (requirement 3)
  - The run syncs before it builds and before each round. A conflict
    adds the resolve task. The task is built before the round and does
    not use up a round (requirements 2 and 11)
  - Before the PR writer it syncs again. No move goes on as now. A move
    runs `make ci` alone, and when it passes, records the rebased
    `HEAD` as verified (requirements 16 and 17)
  - A failed `make ci` there commits a fix task titled `Fix what make
    ci found after the rebase onto <hash7>` and goes back to the
    rounds. A conflict there adds the resolve task and goes back too.
    Each full round counts against `verification_rounds`
    (requirements 11 and 18)
  - A run that resumes at stage `verified` syncs only before the PR
    writer (requirements 2 and 19)
  - A sync that fails stops the run with stage `failed` and its message
  - Tests cover each case above with fakes for the sync, the rounds
    and the PR step
- **Verify**: `go test ./cmd/kobo/... ./internal/factory/...`

### 6. Document the sync
- **Status**: Done
- **Goal**: The kobo docs say where `kobo run` syncs, what it does on a
  conflict, and that it pushes with a lease
- **Boundary**: `web/docs/architecture/kobo.md`
- **Key files**: `specs/0050-kobo-rebase-main/spec.md`
- **Depends**: None
- **Done when**: `web/docs/architecture/kobo.md` describes the three
  syncs and the base hash. It describes the resolve task, and the
  abort on a conflict without markers. It also describes `make ci`
  after a late rebase, and the push with a lease (requirement 23). The
  clear-writing check passes on it
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed HEAD web/docs/architecture/kobo.md`

### 7. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 8. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 9. Fix what the verifier found in round 2
- **Status**: Done
- **Goal**: Fix what the verifier found in round 2, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 10. Fix what the reviewer found in round 2
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 2, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 11. Fix what the verifier found in round 3
- **Status**: Done
- **Goal**: Fix what the verifier found in round 3, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 12. Fix what the reviewer found in round 3
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 3, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 13. Fix what the verifier found in round 4
- **Status**: Done
- **Goal**: Fix what the verifier found in round 4, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 14. Fix what the reviewer found in round 4
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 4, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 15. Fix what the verifier found in round 5
- **Status**: Done
- **Goal**: Fix what the verifier found in round 5, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 16. Fix what the reviewer found in round 5
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 5, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 17. Fix what the verifier found in round 6
- **Status**: Done
- **Goal**: Fix what the verifier found in round 6, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 18. Fix what the reviewer found in round 6
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 6, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 19. Fix what the verifier found in round 7
- **Status**: Done
- **Goal**: Fix what the verifier found in round 7, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change
- **Details**: requirement 11 changed after round 7. It now asks for
  the scheduler rule that `29f4c5e` added, so keep it and add no
  Depends. The one problem left is the test of a run on a branch with
  an open pull request. Drive the `sync` closure in `build`
  (`cmd/kobo/run.go`) and check that it does not sync and the branch
  stays as it was

### 20. Fix what the reviewer found in round 8
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 8, in `specs/0050-kobo-rebase-main/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 21. Fix what the verifier found in round 9
- **Status**: Done
- **Goal**: Fix what the verifier found in round 9, in `specs/0050-kobo-rebase-main/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-26, task 3: feat(kobo): diff against a base hash, not the local main

- 2026-12-26, task 1: feat(kobo): sync the branch with origin/main

- 2026-12-26, task 4: fix(kobo): push the branch with a lease on its hash on origin

- 2026-12-26, task 2: feat(kobo): turn a rebase conflict into a resolve task

- 2026-12-26, task 6: docs(kobo): document the sync with origin/main

- 2026-12-26, task 5: feat(kobo): sync with origin/main in kobo run

- 2026-12-26, task 7: fix(kobo): fix the sync problems the verifier found

- 2026-12-26, task 8: fix(kobo): lease the push on the fetched hash and test the sync

- 2026-12-26, task 9: fix(kobo): push with a lease only in kobo run

- 2026-12-26, task 10: fix(kobo): catch diff3 base markers in resolve tasks

- 2026-12-26, task 11: fix(kobo): stop kobo run on a branch with an open pull request

- 2026-12-26, task 12: fix(kobo): lease the push on the hash kobo last saw

- 2026-12-26, task 13: fix(kobo): skip the syncs on an open pull request

- 2026-12-26, task 14: fix(kobo): give a late rebase its own round

- 2026-12-27, task 15: fix(kobo): count the late re-entry round against the limit

- 2026-12-27, task 16: test(kobo): test AddRebaseFixTask

- 2026-12-27, task 17: fix(kobo): say origin/main moved when no round is left late

- 2026-12-27, task 18: fix(kobo): run a resolve task before any other task

- 2026-12-27, task 19: test(kobo): test the sync of a run on a branch with an open PR

- 2026-12-27, task 20: fix(kobo): tell the user to merge origin's commits after a lease refusal

- 2026-12-27, task 21: fix(kobo): name every marker line a resolve task leaves
