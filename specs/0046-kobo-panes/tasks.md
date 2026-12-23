# Tasks: kobo Finds Its Herdr Panes, and a Pane Each for Status and Watch

Task 1 fixes how kobo finds a pane, and task 2 uses it in `kobo run`
and `kobo approve`. Tasks 3 and 4, the colors and the layout, can run
beside tasks 1 and 2. Task 5 updates the docs and the planning skill.

## Tasks

### 1. Find a pane by its labels with hc ls
- **Status**: Done
- **Goal**: `herdr.Terminal` finds a pane from what `hc 0.1.23`
  prints, and `Notify` says when there is no planner
- **Boundary**: `internal/herdr/herdr.go` and
  `internal/herdr/herdr_test.go`
- **Key files**: `specs/0046-kobo-panes/notes/hc-ls.md`
- **Depends**: None
- **Done when**:
  - `Terminal` runs `hc ls --json --label openkata.pane=<pane> --label
    openkata.worktree=<worktree>` and no `hc get`. It reads
    `terminals[].address` and `terminals[].state`, and returns the
    first terminal whose `state` is `live`, or `""`. Output it cannot
    read is an error that names `hc ls` (spec requirement 1)
  - `Notify` returns an error, `no planner pane for <worktree>`, when
    `Terminal` finds none, and sends nothing (requirement 3)
  - The pane names are constants: `PanePlanner` (`planner`),
    `PaneStatus` (`status`), `PaneWatch` (`watch`), `PaneShell`
    (`shell`) and `PaneRun` (`kobo-run`), which work items made before
    this spec have
  - The tests feed `hc ls --json` output with every field of
    `notes/hc-ls.md`, and check the arguments `Terminal` passes. They
    cover a found pane and an empty `terminals` list. They cover a
    terminal whose `state` is not `live` and output that is not JSON.
    They cover `Notify` with no planner. No test uses `id`, `terminal`
    or a `live` boolean
- **Verify**: `go test ./internal/herdr/...`

### 2. Warn when kobo run or kobo approve finds no pane
- **Status**: Done
- **Goal**: A missing planner or watch pane is a warning, and `kobo
  approve` uses the `watch` pane, or the `kobo-run` pane of an older
  work item
- **Boundary**: `cmd/kobo/approve.go`, `cmd/kobo/approve_test.go`,
  `cmd/kobo/run.go` (`notifyPlanner`), `cmd/kobo/run_test.go`
- **Key files**: `internal/herdr/herdr.go`,
  `specs/0046-kobo-panes/notes/send.md`
- **Depends**: 1
- **Done when**:
  - `kobo run` in Herdr with no planner pane prints `warning: sending
    the result to the planner: no planner pane for <worktree>`. Its
    result and exit code do not change. Outside Herdr it prints
    nothing (requirement 3)
  - `kobo approve` in Herdr looks up `PaneWatch`, then `PaneRun`. It
    stops the pane it found with `hc interrupt` and types `<main
    checkout>/bin/kobo watch` into it (requirement 9)
  - With neither pane, it prints `warning: no kobo watch pane for
    <worktree>` and then `Follow it with: kobo watch`. Outside Herdr it
    prints only `Follow it with: kobo watch` (requirement 4)
  - Tests cover the watch pane, the `kobo-run` fallback, no pane in
    Herdr, and no planner pane for `kobo run`. Their fake `hc` prints
    the `hc ls --json` shape of `notes/hc-ls.md`
- **Verify**: `go test ./cmd/kobo/...`

### 3. Colors in kobo status
- **Status**: Done
- **Goal**: `kobo status` colors the header, the phase, the pull
  request and the stopped lines, with the columns lined up
- **Boundary**: `internal/factory/status.go` (`PrintStatus` and new
  helpers), `internal/factory/status_test.go`, `cmd/kobo/status.go`,
  `cmd/kobo/status_test.go`
- **Key files**: `internal/factory/watch.go` (`Paint` and its ANSI
  codes), `cmd/kobo/watch.go` (`useColor`),
  `specs/0046-kobo-panes/notes/colors.md`
- **Depends**: None
- **Done when**:
  - `PrintStatus` takes whether to color. `kobo status` and `kobo
    status --watch` pass `useColor()`
  - With color: the header row is bold. The phase is red for `failed`,
    yellow for `building` and `verifying`, green for `verified` and
    `pull request open`, dim for `merged`, and plain for `planning` and
    `approved`. The pull request is green when open, magenta when
    merged, red when closed. The stopped and problem lines under the
    table are red (requirement 10)
  - Each column's width comes from the plain text of its cells, so the
    columns line up once the escape codes are taken out. It does not
    use `tabwriter.StripEscape` (requirement 11)
  - Without color the output is byte for byte what it is now. A test
    checks it against a table that today's `PrintStatus` prints
    (requirement 12)
  - Tests cover each color, and the alignment with colors on
- **Verify**: `go test ./internal/factory/... ./cmd/kobo/...`

### 4. Four panes in the work item's space
- **Status**: Done
- **Goal**: `worktree.sh open` makes `kobo status`, `kobo watch` and
  `shell` in the left column, and sizes them
- **Boundary**: `scripts/worktree.sh`, `scripts/scripts_test.go`
- **Key files**: `specs/0046-kobo-panes/notes/layout.md`
- **Depends**: None
- **Done when**:
  - `open_space` splits the top-left pane down for the watch pane, and
    the watch pane down for the shell. It names the panes `kobo
    status`, `kobo watch`, `shell` and `planner`. It labels their
    terminals `openkata.pane=status`, `watch`, `shell` and `planner`,
    each with `openkata.worktree=<dir>` (requirements 5 and 6)
  - `kobo status --watch` is typed into the status pane. Nothing is
    typed into the watch pane or the shell
  - Every `pane.resize` sends `px`, never `amount`. `resize_to` reads
    `cols` and `rows` from `hc get`, not `columns`. The left column
    gets at most 42% of the columns. Each left pane gets at least a
    quarter of the column's rows. The script steps `up` on the status
    pane, then `down` on the watch pane, and checks the sizes after
    each step. A failed resize warns, and the script goes on
    (requirement 7)
  - `worktree.sh new` still makes two panes (requirement 8)
  - The comment at the top of the script describes the four panes and
    their sizes
  - `bash -n scripts/worktree.sh` passes, and lines stay within 80
    characters
- **Verify**: `bash -n scripts/worktree.sh && go test ./scripts/...`

### 5. Docs and the planning skill
- **Status**: Done
- **Goal**: The docs describe the four panes, the warnings and the
  colors, and the planning skill names the `kobo watch` pane
- **Boundary**: `HERDR.md`, `web/docs/architecture/kobo.md`,
  `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`,
  `.changes/0046-kobo-panes.md` (new)
- **Key files**: `specs/0046-kobo-panes/spec.md`,
  `.changes/0044-kobo-watch.md`
- **Depends**: 1, 2, 3, 4
- **Done when**:
  - `HERDR.md` and the Kōbō page describe the four panes: `planner`,
    `kobo status`, `kobo watch` and `shell`. They say that kobo warns
    when it finds no planner or watch pane. The Kōbō page says that
    `kobo status` uses colors (requirement 13)
  - The `kobo-plan` skill says that the `kobo watch` pane follows the
    run, and its `CHANGELOG.md` says so under `[Unreleased]`
    (requirement 14)
  - `.changes/0046-kobo-panes.md` describes the fix, the layout and the
    colors, linking the Kōbō page as `.changes/0044-kobo-watch.md`
    does (requirement 15)
  - The `clear-writing` check passes on the changed lines
- **Verify**: `python3 .agents/skills/clear-writing/scripts/check.py
  --changed HEAD HERDR.md web/docs/architecture/kobo.md
  .agents/skills/kobo-plan/SKILL.md .changes/0046-kobo-panes.md`

### 6. Fix what the verifier found in round 1
- **Status**: Done
- **Goal**: Fix what the verifier found in round 1, in `specs/0046-kobo-panes/validation-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the verifier found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

### 7. Fix what the reviewer found in round 1
- **Status**: Done
- **Goal**: Fix what the reviewer found in round 1, in `specs/0046-kobo-panes/review-report.md`
- **Boundary**: `*`
- **Depends**: None
- **Done when**: Every problem that the reviewer found is fixed, or the report says why it is not one
- **Verify**: The tests of the packages you change

## Progress Log

- 2026-12-23, task 1: fix(herdr): find a pane by its labels with hc ls

- 2026-12-23, task 3: feat(kobo): color the table of kobo status

- 2026-12-23, task 2: fix(kobo): warn when kobo approve finds no watch pane

- 2026-12-23, task 4: fix(scripts): open four panes in the work item space

- 2026-12-23, task 5: docs(kobo): describe the four panes, warnings and colors

- 2026-12-23, task 6: docs(kobo): describe the status colors and warnings in the docs

- 2026-12-23, task 7: docs(kobo): say four panes in AGENTS.md and clarify two comments
