# Grilling: kobo run Rebases the Branch onto origin/main

## Spec

- **Should kobo run also sync at the start, before the builders get
  `HEAD`?** Yes. It costs a fetch, the tasks get built against the
  `main` of today, and a conflict shows before hours of building.
  Requirement 2 now syncs before the build too
- **When `main` moved after the passing round and the rebase was
  clean, what runs again?** `make ci` alone. A clean rebase leaves the
  branch's own diff as it was, and that diff is all the verifier and
  reviewer judge. Requirement 16 now says that `make ci` is not a
  round, and names its fix task
- **A rebase that conflicts: stop the run, or a fix task?** A fix
  task. I answered stop, since the builder has no `.git`. The user
  wants the run to go on without them. Requirements 8 to 12 replace
  the stop, and the rejected approaches changed
- **How does the builder see the conflict?** kobo commits the files
  with their markers at each commit where the rebase stops. Then it
  adds one resolve task. The task names the files. It carries the
  `origin/main` commits that changed them. kobo does not commit the task's work
  while a marker line is left. A conflict git cannot mark (binary,
  delete, rename) still aborts and stops the run. Rejected: a merge
  commit with the markers, which the next sync would drop. The cost:
  commits that hold markers stay in the branch's history
- **Planning paused for the user's changes to `main`.** On
  2026-12-24 the user paused the grilling to merge spec 0047, which
  reserves the number on `specs-index` and no longer pushes the work
  branch. The branch was rebased onto `main` at `978b099`, and the
  Background now says the push of `kobo run` is usually the first.
  0050 was reserved the old way. The branch on `origin` keeps it,
  since the first `specs-index` scans the branches
- **The push: a lease on the branch's hash on `origin`, fetched just
  before the push?** Yes, as drafted. On a first push the empty lease
  costs nothing, and it covers a rebased branch that a stopped run
  pushed before. A refused lease stops the run. `kobo push` does not
  change. Nothing changed in the plan
- **Fetch as the user over SSH, or as the app?** As the user, from
  `origin`. `kobo run` fetches that way after a push today, and it
  keeps `origin/main` current for the user too. Requirement 1 now says
  so, and that the fetch never waits on a prompt. A risk test checks
  it from a kobo pane
- **The base of every diff: the recorded hash, or `origin/main` by
  name?** The recorded hash. A later fetch could move `origin/main`
  within a round. Requirement 3 now keeps the hash in the run state
- **End of the pass.** No branch is left open

## After round 3

- **The lease guards nothing.** Round 3's reviewer was right. A hash
  read from `origin` just before the push always matches, so the push
  acts as `--force`. Requirement 20 now leases on
  `refs/remotes/origin/<branch>`, what kobo last saw of the branch
- **A run on a branch with an open pull request rebases it.** Round
  3's verifier was right: the spec put that out of scope, but no
  requirement stopped it. Added requirement 24: with an open pull
  request, `kobo run` does not sync
- **A late rebase after the last round: a free round, or a stop?** A
  stop, with its own message. Round 4's reviewer offered both. Round
  5's builder took the free round. That broke requirements 11 and 18,
  and left the loop with no limit. One limit for every round
  is simpler, and the extra-rounds card on the board covers more
  rounds without asking. Requirement 18 now says so
- **Other tasks build next to the resolve task, on a tree with
  markers.** Round 6's reviewer was right, and the spec missed it.
  Requirement 11 now adds the resolve task's number to the Depends of
  every other pending task, so it builds alone and first. Rejected: a
  scheduler rule for resolve tasks, which is more code for the same
  result. Requirement 18 now names where the stop message goes, since
  rounds 4 and 6 both found it missing
- **The resolve task holds back the others by a scheduler rule, not
  by Depends.** Round 7's builder took the scheduler rule I had
  rejected as more code. That code is now written and tested, and it
  also holds back tasks added after the resolve task. Requirement 11
  now asks for the scheduler rule
