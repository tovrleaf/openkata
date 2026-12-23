---
status: Implementing
depth: Standard
---

# kobo Finds Its Herdr Panes, and a Pane Each for Status and Watch

## Story

As the maintainer, I want the run's result in the planner and the run
in a pane of its own, without watching for them. Spec 0044 added both,
and neither has worked. `kobo run` never told the planner that the run
of 0045 ended. `kobo approve` never switched the `kobo run` pane to
`kobo watch`. kobo said nothing about either.

So kobo reads its panes from what `hc` prints, and says when it cannot
find one. The left column of a work item's space gets three panes:
`kobo status --watch` at the top, `kobo watch` in the middle and the
shell at the bottom. Its sizes are set again. `kobo status` gets
colors, so a failed run or an open pull request stands out.

## Background

Checked on 2026-12-23, on branch `feature/0046-kobo-panes`, with
`hc 0.1.23`:

- `herdr.Terminal` (`internal/herdr/herdr.go`) runs `hc ls --json`.
  It reads each terminal's id from `id` or `terminal`, skips one whose
  `live` is false, and runs `hc get` on the rest to read their labels.
  `hc ls --json` prints `{"terminals":[{"address":"t151",
  "state":"live",...}]}`. So every id is empty, and no pane is found
  (`notes/hc-ls.md`). Its tests use a made-up shape,
  `{"id":"t9","live":false}`
- `Notify` returns nil when it finds no planner, and `kobo run` says
  nothing (`cmd/kobo/run.go`, `notifyPlanner`). `kobo approve` prints
  `Follow it with: kobo watch` without a warning when it finds no `kobo
  run` pane (`cmd/kobo/approve.go`)
- `hc ls --label K=V`, repeatable, keeps only the terminals with all
  of these labels
- `scripts/worktree.sh open` makes three panes: `kobo run` at the top
  left with `kobo status --watch`, `shell` at the bottom left and
  `planner` on the right. Their terminals get the labels
  `openkata.pane` (`kobo-run`, `shell`, `planner`) and
  `openkata.worktree`
- `worktree.sh` resizes with `pane.resize` and `amount`. Herdr takes
  only `direction`, `pane` and `px`, so the resize always fails and
  the panes keep the even split (`notes/layout.md`). `resize_to` also
  reads a terminal's width from `columns`, and `hc get` prints it as
  `cols`
- The open pull request of spec 0045 (#64) changes `herdr-app do` to
  `herdr-app 'do'` in `worktree.sh`, for shellcheck. It does not touch
  the resize
- `kobo status` prints a `text/tabwriter` table with no colors
  (`internal/factory/status.go`, `PrintStatus`). `kobo watch` colors
  its lines when stdout is a terminal and `NO_COLOR` is empty
  (`useColor` in `cmd/kobo/watch.go`)

## Requirements

### Finding a pane

1. `herdr.Terminal(worktree, pane)` finds the live terminal whose
   labels are `openkata.pane=<pane>` and `openkata.worktree=<worktree>`.
   It runs `hc ls --json --label openkata.pane=<pane> --label
   openkata.worktree=<worktree>`, and reads `terminals[].address` and
   `terminals[].state`. It returns the first terminal whose `state` is
   `live`, or `""` when there is none. Output it cannot read is an
   error that names `hc ls`
2. The tests of `internal/herdr` read `hc ls --json` output as
   `hc 0.1.23` prints it, as in `notes/hc-ls.md`, with every field an
   entry has there. One test has a terminal whose `state` is not
   `live`, and one has an empty `terminals` list

### Saying when a pane is missing

3. `Notify` returns an error when it finds no planner pane, and nothing
   is sent. `kobo run` prints it as a warning, as it prints a failed
   send now: `warning: sending the result to the planner: no planner
   pane for <worktree>`. It still changes neither the run's result
   nor its exit code. Outside Herdr, `kobo run` still sends nothing and
   says nothing
4. When `kobo approve` runs in Herdr and finds neither pane of
   requirement 9, it prints `warning: no kobo watch pane for
   <worktree>` and then `Follow it with: kobo watch`. Outside Herdr it
   prints only `Follow it with: kobo watch`, as now

### The layout

5. In Herdr, `kobo new` opens the work item's space with four panes,
   each with its name in Herdr:
   - `planner` on the right, at full height: Claude on the brief, as
     now
   - `kobo status` at the top left: a login shell in the worktree, with
     `<main checkout>/bin/kobo status --watch` typed into it
   - `kobo watch` in the middle left: a login shell in the worktree.
     `kobo approve` types into it
   - `shell` at the bottom left: a login shell in the worktree, for
     the user. kobo never types into it
6. Their terminals get the label `openkata.pane` with the values
   `planner`, `status`, `watch` and `shell`, and the label
   `openkata.worktree` with the worktree's folder
7. `worktree.sh` resizes with `pane.resize` and `px`, and reads the
   sizes from the `cols` and `rows` of `hc get`. The left column
   takes at most 42% of the columns. Each of the three left panes gets
   about a third of the column's rows: none has fewer than a quarter
   of them. As now, the space is shown for the resize and the user's
   space is shown again after it. When the resize fails, the panes
   keep Herdr's split, and `kobo new` warns and goes on
8. `scripts/worktree.sh new`, for work without a spec, keeps its two
   panes

### `kobo approve`

9. In Herdr, `kobo approve` looks for the work item's `watch` pane.
   When there is none, it looks for a `kobo-run` pane, which work items
   made before this change have. It stops what runs in the pane it
   found with ctrl+c, and types `<main checkout>/bin/kobo watch` into
   it, as it does now with the `kobo run` pane

### Colors in `kobo status`

10. When stdout is a terminal and `NO_COLOR` is empty, `kobo status`
    and `kobo status --watch` color the table:
    - the header row bold
    - the phase by what it means:
      - `failed` red
      - `building` and `verifying` yellow
      - `verified` and `pull request open` green
      - `merged` dim
      - `planning` and `approved` plain
    - the pull request by its state: `open` green, `merged` magenta,
      `closed` red
    - the lines under the table that say why a run stopped, or what
      could not be read, red
11. The columns line up in the terminal with colors on. Each column's
    width comes from its plain text (`notes/colors.md`)
12. Without color, `kobo status` prints the table as it does now, byte
    for byte

### Docs

13. `HERDR.md`, the Kōbō page (`web/docs/architecture/kobo.md`) and the
    comment at the top of `scripts/worktree.sh` describe the four
    panes and the colors of `kobo status`. They say that kobo warns
    when it finds no planner or watch pane
14. The `kobo-plan` skill says that the `kobo watch` pane follows the
    run, where it now names the `kobo run` pane, and its `CHANGELOG.md`
    says so
15. A changelog fragment, `.changes/0046-kobo-panes.md`, describes the
    fix, the layout and the colors, for the Kōbō page

## Out of Scope

- Moving the panes of spaces made before this change. `kobo approve`
  finds their `kobo-run` pane (requirement 9), and they keep two left
  panes
- Older `hc` output shapes, such as a bare list or an `id` field. kobo
  reads what `hc 0.1.23` prints
- Colors in `kobo watch`, which has them, and in other kobo commands
- A layout that follows the window's size after the space is made

## Rejected Approaches

- **`hc get` on every terminal to read its labels.** That is one call
  per terminal of the machine, and `hc ls --label` filters in one call
- **Reading `id`, `terminal` and `address`, and `live` and `state`.**
  The `hc` in use never printed the old fields. Code for them would
  hide a change in the format. kobo reads one shape and fails loudly
  on another
- **`kobo status --watch` starts `kobo watch` when a run starts.**
  Rejected in 0044 for the same reason: one command would do two jobs.
  Each now has its own pane
- **`kobo watch` started in its pane at once, waiting for a run.**
  `kobo watch` exits 1 when the work item has no run, and a waiting
  mode would be a new feature. `kobo approve` types it in, as now
- **`tabwriter.StripEscape` for colored cells.** It counts the escape
  codes as text, so colored columns do not line up (`notes/colors.md`)

## Risks

- **What `hc ls --json` prints** (`hc-ls.md`). The list is under
  `terminals`, the id is `address` and `state` is `"live"`. `hc ls
  --label` filters by labels in one call. **Passed**, and it shows the
  bug: kobo read `id` and `terminal`, which are empty
- **Switching a shell pane and messaging the planner** (`send.md`).
  `hc interrupt` and `hc send` stop `kobo status --watch` and run
  another command. `hc send` delivers a line to a busy planner.
  **Passed**
- **Three panes in the left column** (`layout.md`). Two `down` splits
  make them, and `pane.resize` sizes them. **Passed** after one
  change: `pane.resize` takes `px`. `worktree.sh` sends `amount` and
  reads `columns`, not `cols`. So its resize has always failed, and
  this spec fixes it
- **Colors in the table** (`colors.md`). **Failed**: `tabwriter`
  counts escape codes as width, so colored columns do not line up. The
  plan changed: `PrintStatus` pads each cell by its plain text

## Acceptance Criteria

- `go test ./internal/herdr/...` passes, with `hc ls` output as in
  `notes/hc-ls.md`. It covers a found pane and no pane. It also covers
  a terminal that is not live and output it cannot read
- `go test ./cmd/kobo/...` covers the warning of `kobo run` and of
  `kobo approve` when no pane is found, and the `kobo-run` fallback of
  `kobo approve`
- `go test ./internal/factory/...` covers `PrintStatus` with colors:
  each color of requirement 10, and columns that line up when the
  escape codes are taken out. The table without color matches the
  current output
- `go test ./scripts/...` passes. `bash -n scripts/worktree.sh` passes,
  and the script sends `px`, never `amount`, and reads `cols`
- `make ci` passes
