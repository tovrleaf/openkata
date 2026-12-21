---
status: Implementing
depth: Deep
---

# kobo watch and the Work Item's Herdr Space

## Story

As the maintainer, I want to see whether `kobo run` is running, and how
it ended, without asking an agent. I want a fixed place in each work
item's Herdr space for the run and for my own commands.

So `kobo watch` follows a run in color and exits with its result.
`kobo new` lays out the space with three named panes. The planner is on
the right at full height. `kobo run` is at the top left, and `shell`
below it. The top left shows `kobo status --watch` while I plan, and
`kobo watch` after I approve. When a run ends, it sends its result to
the planner, so the planning session that knows the work item can tell
me what happened. `kobo number` renames the space to the numbered
branch. `kobo approve` builds `bin/kobo` again before it starts the
run, so a run never uses an old build.

## Background

Checked on 2026-12-21, on branch `feature/0044-kobo-watch`:

- `kobo approve` starts `kobo run` in a session of its own, with
  `setsid`, and appends its output to `run.log` in the work item's
  state folder, `<git dir>/kobo/`. It then prints `tail -f <log>`
  (`cmd/kobo/approve.go`). The log is never cut, so it holds every run
- The run's lock, `run.lock`, is held while a run is running, and
  `factory.Running` reads it. `run.json` holds the stage: `building`,
  `verifying`, `verified`, `failed` with the reason in `stopped`, or
  `done` when the pull request is open (`internal/factory/state.go`)
- `kobo status` takes no flags and prints the table once
- `kobo new` runs `scripts/worktree.sh open <dir> <brief> <model>` in
  Herdr. That makes a space named after the branch, with a shell on
  the left and Claude on the right. `scripts/worktree.sh new` makes the
  same two panes for work without a spec
- `kobo number` renames the branch, and the space keeps the old name
- `bin/kobo` is built by hand in the main checkout, as `HERDR.md`
  says. `kobo approve` starts `kobo run` with its own binary, which may
  be older than `main`

## Requirements

### `kobo watch`

1. `kobo watch`, in a work item's worktree, follows its run. It prints
   the current run's lines from `run.log`, from the line where that run
   started, and then each new line as the run writes it
2. Each line gets a color by what it says:
   - red: a failure, such as `error:`, `failed`, `stopped`, or a
     verifier or reviewer that found problems
   - green: a success, such as `committed`, `passed`, `found no
     problem`, `built and verified` or `Opened`
   - yellow: a warning or a wait, such as `warning`, `Waiting`, `rate
     limit`, `runs again` or `did not apply`
   - bold: the start of a step, such as `Building` or `Round N:`
   - any other line is plain

   Colors are used only when the output is a terminal and `NO_COLOR`
   is not set
3. When the run ends, `kobo watch` prints one last line with the
   result in color, and exits. It exits 0 when the pull request is
   open (`done`), and 1 when the run failed or ended without a result
4. When no run is running, `kobo watch` prints the result of the last
   run and exits with its code, as in requirement 3. When the work
   item has never run, it says so and exits 1
5. Ctrl+c stops `kobo watch`, never the run

### `kobo status --watch`

6. `kobo status --watch` clears the screen and prints the table again
   every 10 seconds, with the time it was read on top. Ctrl+c stops
   it. Without `--watch`, `kobo status` works as before

### `kobo new` in Herdr

7. In Herdr, `kobo new` opens the work item's space with three panes,
   each with its name in Herdr:
   - `planner` on the right, at full height: Claude on the brief, as
     now
   - `kobo run` at the top left: a login shell in the worktree, with
     `<main checkout>/bin/kobo status --watch` typed into it
   - `shell` at the bottom left: a login shell in the worktree, for
     the user. kobo never types into it
8. The left column takes about 40% of the width, and the `kobo run`
   pane about 60% of its height. Herdr resizes a pane only while its
   space is on screen. So `kobo new` shows the new space for the
   resize, then shows the space the user was in again. If the resize
   fails, the panes keep Herdr's even split, and `kobo new` warns and
   goes on
9. Each terminal of the three gets the labels `openkata.pane`
   (`planner`, `kobo-run` or `shell`) and `openkata.worktree` (the
   worktree's folder). kobo finds its panes by these labels
10. `scripts/worktree.sh new`, for work without a spec, keeps its two
    panes

### `kobo approve`

11. Before it starts the run, `kobo approve` builds `bin/kobo` in the
    main checkout with `go build -o bin/kobo ./cmd/kobo/`, from what
    the main checkout has checked out. It starts `kobo run` with that
    binary. If the build fails, it prints Go's output and exits 1
    without starting the run. It says that the plan is approved and
    committed, and how to start the run. `--no-run` skips the build too
12. After it starts the run, `kobo approve` waits up to 10 seconds for
    the run to hold its lock. So `kobo watch` never reads the last
    run's result as this one's. A run that takes its lock and ends
    between two checks has started: `run.json` shows its process ID.
    `kobo approve` then reports the run's result, not that it did not
    start
13. In Herdr, `kobo approve` looks for the work item's `kobo run`
    pane. It stops what runs there with ctrl+c, then types `<main
    checkout>/bin/kobo watch` into it. Without the pane it prints
    `Follow it with: kobo watch`. Either way it no longer prints `tail -f`

### `kobo run`

14. When a run ends, passed or failed, it sends its result to the
    work item's `planner` pane with `hc send`. This needs Herdr and the
    pane. The message names the spec folder and the
    result. For `done` it gives the pull request's URL. For `failed`
    it gives the reason, as `kobo status` shows it. It also gives the
    path of `run.log`
15. A message that cannot be sent is a warning in the run's output.
    It does not change the run's result or its exit code. Outside
    Herdr, or with no `planner` pane, the run sends nothing and says
    nothing about it

### `kobo number`

16. In Herdr, after it renames the branch, `kobo number` renames the
    space whose folder is the worktree to the new branch. When that
    fails, it warns, and still prints the number alone on its last line

### Docs

17. `HERDR.md`, the Kōbō page (`web/docs/architecture/kobo.md`) and
    `AGENTS.md` describe the three panes, `kobo watch`, `kobo status
    --watch`, the result message, and the build in `kobo approve`
18. The `kobo-plan` skill tells the planner what follows `kobo
    approve`. The `kobo run` pane follows the run. The run's result
    arrives in this session as a message from kobo run. When it
    arrives, the planner tells the user the result and what to do next

## Out of Scope

- A layout that follows the window's size after the space is made.
  The 40/60 split is set once, by `kobo new`
- A message to the planner outside Herdr, such as a desktop
  notification
- `kobo watch` for `kobo eval`
- Spaces made before this change. They keep their two panes
- A run killed with `SIGKILL` sends no message. `kobo watch` still
  ends, as the run's lock is freed

## Rejected Approaches

- **Finding panes by their Herdr names.** `herdr-app ls` does not show
  a pane's name (`notes/layout.md`). kobo uses hc labels
- **`kobo watch` sends the result.** Nothing would be sent when the
  pane is closed or the user stopped watching. The run itself knows
  when it ends
- **`kobo status --watch` hands over to `kobo watch` when a run
  starts.** One command would do two jobs. `kobo approve` switches the
  pane instead (`notes/pane-switch.md`)
- **Building `bin/kobo` from the work item's worktree.** The main
  checkout's `bin/kobo` is the one `HERDR.md` uses for `kobo new` and
  every other command, so that is the one to keep current
- **Marking the run's start with a line in the log.** A line can be
  written by other code too. `run.json` records the log's size when the
  run starts instead

## Risks

- **The layout in a Herdr space** (`layout.md`). A script can make the
  three panes in their places, name them, and size them to about
  40/60. **Passed** after two changes. `herdr-app ls` does not show
  pane names, so kobo finds panes by hc labels. `pane.resize` works
  only while the space is shown, so `kobo new` shows it for the resize
  and then goes back
- **Switching the program in the `kobo run` pane** (`pane-switch.md`).
  `hc interrupt` and `hc send` stop a command in a shell pane and run
  another. **Passed**. `hc interrupt` reports `outcome: unknown` even
  when it worked, so kobo does not read it
- **The run's result in the planner pane** (`result-message.md`). A
  process in a session of its own finds the planner by its labels and
  sends it a message. Claude Code takes it as a prompt. **Passed**,
  both with the planner idle and while it was busy
- **Renaming the space** (`space-rename.md`). The space is found by
  its folder and renamed with `space.rename`. **Passed**

## Acceptance Criteria

- `go test ./...` covers `kobo watch`'s colors, its exit codes and the
  start of the current run in `run.log`, with a run that the test
  writes
- Tests cover the result message of `kobo run` for `done` and
  `failed`, and that a failed send changes nothing but a warning
- Tests cover `kobo approve`: a failed build starts no run, and the
  run is started with the main checkout's `bin/kobo`
- The Herdr calls go through one small package that tests replace, so
  no test needs Herdr
- `scripts/worktree.sh` follows the bash style rule
- `make ci` passes

## Checked by Hand After the Merge

A VM has no Herdr and no `shellcheck`, so the verifier does not check
these. I check them on the first work item after this one:

- `shellcheck scripts/worktree.sh` passes

- `kobo new` opens the space with the three named panes in place, at
  about 40/60, and goes back to the space I was in
- `kobo number` renames the space
- `kobo approve` builds `bin/kobo`, and the `kobo run` pane switches to
  `kobo watch`
- The run's result arrives in the planner pane when the run ends
