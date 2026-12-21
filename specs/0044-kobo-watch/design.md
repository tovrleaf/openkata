# Design: kobo watch and the Work Item's Herdr Space

## Architecture

### A new package: `internal/herdr`

Every Herdr call kobo makes goes through one small package, so tests
replace it and no test needs Herdr. It runs `hc` and `herdr-app` with
`os/exec`, through a runner that tests replace:

```go
// Runner runs a program and returns what it printed on stdout.
type Runner func(name string, args ...string) ([]byte, error)

type Herdr struct{ Run Runner }

// Available reports whether kobo runs inside the Herdr app: HC_TERMINAL_ID
// is set, and hc and herdr-app are on the PATH.
func Available() bool

// Terminal returns the terminal whose labels are openkata.pane=pane and
// openkata.worktree=worktree, or "" when there is none.
func (h Herdr) Terminal(worktree, pane string) (string, error)

// Send pastes text into the terminal and presses Enter (hc send).
func (h Herdr) Send(terminal, text string) error

// Interrupt presses ctrl+c in the terminal (hc interrupt). It does not
// read hc's outcome, which says "unknown" even when it worked.
func (h Herdr) Interrupt(terminal string) error

// RenameSpace renames the space whose folder is folder. No such space
// is not an error.
func (h Herdr) RenameSpace(folder, name string) error

// Notify sends text to the work item's planner pane. No planner pane
// is not an error: nothing is sent.
func (h Herdr) Notify(worktree, text string) error
```

`Terminal` runs `hc ls --json`, then `hc get <t> --json` on each live
terminal, since `hc ls` does not show labels (`notes/layout.md`).
`RenameSpace` reads `herdr-app ls`, finds the space by its `folder`, as
`space_of` in `scripts/worktree.sh` does, and runs `herdr-app do
space.rename`. The labels are named in one place:

```go
const (
	LabelPane     = "openkata.pane"
	LabelWorktree = "openkata.worktree"
	PanePlanner   = "planner"
	PaneRun       = "kobo-run"
	PaneShell     = "shell"
)
```

### The run's state

`Run` in `internal/factory/state.go` gets two fields:

```go
// LogOffset is the size of run.log when this run started. kobo watch
// reads the run's lines from there.
LogOffset int64 `json:"log_offset"`
// PullRequest is the URL of the pull request the run opened.
PullRequest string `json:"pull_request,omitempty"`
```

`Start` sets `LogOffset` from the size of `run.log` in the state
folder, or 0 when there is none. A run started by hand writes to its
terminal, not to `run.log`, so `kobo watch` then shows no lines, only
the result. The log's name moves to `factory.RunLog = "run.log"`, which
`cmd/kobo/approve.go` uses.

### `kobo watch`

`internal/factory/watch.go` (new):

```go
// Watch prints the current run's lines of run.log to out, then each new
// line, until no process runs the work item. Then it prints the result
// and returns the exit code: 0 for done, 1 otherwise. It reads every
// poll.
func Watch(ctx context.Context, state string, out io.Writer, color bool, poll time.Duration) (int, error)

// Paint returns line in the color of what it says, as spec requirement
// 2 lists, or line itself when color is false.
func Paint(line string, color bool) string

// Result is the text and exit code of a run that ended.
func Result(run *Run) (text string, code int)
```

- With no `run.json`, `Watch` prints `This work item has not run yet.`
  and returns 1
- It opens `run.log` and seeks to `LogOffset`. It prints only whole
  lines, and keeps a part line until its newline comes
- It checks `Running(state)` on each poll. Once it is false, it reads
  the rest of the log, reads `run.json` again, and prints the result
  line from `Result`
- `Result` gives `the pull request is open: <url>` for `done`, and
  `it failed: <stopped>` for `failed`. Any other stage, such as that of
  a run that was killed, gives `it stopped without a result (stage
  <stage>)`
- Ctx ends on ctrl+c. `Watch` then returns 130 and prints nothing more.
  It never signals the run, which runs in a session of its own

Colors are ANSI codes: red 31, green 32, yellow 33, bold 1. `Paint`
checks a line against ordered lists of words, and the first list that
matches wins, red first. So `task 3: a check failed; it runs again`
is red, not yellow.

`cmd/kobo/watch.go` (new) takes no flags and polls every 500 ms. It
turns on color when `NO_COLOR` is empty and stdout is a terminal. A
terminal has mode `ModeCharDevice` in `os.Stdout.Stat()`.

### `kobo status --watch`

`cmd/kobo/status.go` gets a `--watch` flag. A loop reads the status,
writes `\033[H\033[2J`, a line `kobo status at 15:04:05`, and the table,
then waits 10 seconds. The reader, the writer, the wait and a stop
context are the loop's arguments. A test then runs two rounds without
waiting.

### `kobo approve`

`cmd/kobo/approve.go`, after `factory.Approve`, unless `--no-run`:

1. Finds the main checkout, the folder above `git rev-parse
   --path-format=absolute --git-common-dir`
2. Runs `go build -o bin/kobo ./cmd/kobo/` there. On failure it prints
   Go's output, then `The plan is approved and committed. Start the
   build with: kobo run`, and returns 1
3. Starts `<main checkout>/bin/kobo run` as `startRun` does now, with
   `setsid` and the output appended to `run.log`
4. Polls `factory.Running(state)` every 100 ms for up to 10 seconds.
   If the run has not taken its lock by then, it warns and goes on
5. If `herdr.Available()` and the worktree has a `kobo-run` terminal:
   `Interrupt`, a pause of 300 ms, then `Send` with `<main
   checkout>/bin/kobo watch`, quoted by `shellQuote`. It prints
   `Following the run in the kobo run pane.` Otherwise, or when a
   Herdr call fails, it prints `Follow it with: kobo watch`, with the
   error as a warning when there was one

The build and the start are function fields. A test checks that a
failed build starts nothing. Another checks that the run starts with
the main checkout's binary.

### `kobo run`

In `build`, once `factory.Start` has made the run, a deferred call
sends the result. Errors before `Start`, such as a spec that is not
approved or a run in progress, send nothing.

```go
defer func() { notifyPlanner(hd, root, spec.Dir, state, stdout) }()
```

`notifyPlanner` loads `run.json`, builds the text from
`factory.Result`, and calls `Notify` when `herdr.Available()`. The
text is one line:

```text
kobo run of specs/0044-kobo-watch ended: the pull request is open: https://github.com/.../pull/63. Log: <git dir>/kobo/run.log
kobo run of specs/0044-kobo-watch ended: it failed: task 3 failed its last try. Log: <git dir>/kobo/run.log
```

A failed send prints `warning: sending the result to the planner:
<err>` to the run's output. `verifyAndOpen` stores the URL that
`PullRequest.Open` returns in `run.PullRequest` before it saves the
`done` stage.

### `kobo number`

After `factory.Reserve`, when `herdr.Available()`, `cmd/kobo/number.go`
calls `RenameSpace(<worktree>, <new branch>)`. A failure prints a
warning to stderr. The number stays the last line of stdout.

### `scripts/worktree.sh open`

`open` gets the work item layout. `new` keeps the two panes, so the
shared part of `open_space`, the links and the trust, moves into a
function both call.

1. Read the space on screen now: `herdr-app status`, field `space`
2. `space.new --name <branch> --tab <name> --folder <dir> --focus
   false`, with no argv, so its terminal is a login shell. This is the
   `kobo run` pane
3. `pane.split` right of it with Claude on the brief, as now: the
   `planner`
4. `pane.split` down of the first pane, with no argv: the `shell`
5. `pane.rename` the three panes `kobo run`, `planner` and `shell`
6. `hc label` each terminal with `openkata.pane` and
   `openkata.worktree=<dir>`
7. `hc send` `<root>/bin/kobo status --watch` to the `kobo run`
   terminal. The terminal holds typed input until the shell's prompt
   is ready
8. Resize: `space.select` the new space. Move the `kobo run` pane's
   border `left` by 40 px at a time until its columns are at most 42%
   of its columns plus the planner's. Then move it `down` by 40 px at a
   time until its rows are at least 58% of its rows plus the shell's.
   After each step, wait up to 1 second for `hc get` to report the new
   size. Stop after 30 steps each. Then `space.select` the space from
   step 1
9. A failed step 5, 6, 7 or 8 prints a warning and goes on. A failed
   step 2, 3 or 4 stops, as now

The window's size is unknown, so measuring after each step is the only
way to reach a ratio (`notes/layout.md`).

## Decisions

- **Labels, not names.** Herdr shows the names to the user, but `ls`
  does not report them. kobo sets both: names for the user, labels to
  find the panes
- **The run sends the result, not the watcher.** The run knows when it
  ends, and a closed pane cannot stop the message
- **The `kobo run` pane is a shell.** kobo types commands into it.
  When a command ends, the shell stays for the user
- **The main checkout's `bin/kobo`.** `kobo new`, the pane's commands
  and the run all use one binary, the one `kobo approve` just built
- **`LogOffset` in `run.json`.** The log keeps every run, and `Start`
  is the one place that knows where this run begins
- **No new settings.** The poll times, the 10-second refresh and the
  40/60 split are constants. Nobody asked to change them

## Dependencies

None new. `hc` and `herdr-app` are needed only inside Herdr, and kobo
works without them as before.
