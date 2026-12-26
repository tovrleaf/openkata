# Herdr

Follow this file only inside the Herdr app. Check first:

```bash
test -n "${HC_TERMINAL_ID:-}"
```

If the check fails, ignore this file and work as usual.

## New branches

Each new branch gets its own worktree under `.worktrees/` and its own
Herdr space. The right pane is a new Claude session that does the
work. A feature started with `kobo` gets more panes on the left, as
below. Other work gets one shell pane for the user.

How a branch starts depends on whether the work gets a spec:

- **A new feature** gets a spec, and starts with `kobo`. The
  [`spec-workflow`](skills/spec-workflow/SKILL.md) skill says when a
  change gets a spec: it touches three or more files, adds
  dependencies, changes infrastructure or needs a trade-off decision.
- **Other work**, such as a quick fix, a docs change or a chore, needs
  no spec. It starts with `scripts/worktree.sh`.

Inside a worktree, do not create another one.

### A new feature

1. Build `kobo` in the main checkout, if `bin/kobo` is missing or
   older than main. `kobo approve` builds it again for the run:

   ```bash
   go build -o bin/kobo ./cmd/kobo/
   ```

2. From the main checkout, run:

   ```bash
   bin/kobo new "<idea>"
   ```

   Give the idea in the user's words. It makes the branch
   `feature/<slug>` and `.worktrees/<slug>` from main, and writes a
   brief from the idea. It opens the space with Claude started on the
   brief, which plans the work with the `kobo-plan` skill. Add
   `--slug <slug>` to choose the name.
3. Tell the user the space's name, which is the branch. Planning goes
   on in that session. Do not do it in this one too.

The space has four panes. The planner is on the right. The left
column has three panes, from the top:

- `kobo status` runs `kobo status --watch`. It lists only this work
  item.
- `kobo watch` follows the run. `kobo approve` starts it there.
- `shell` is for the user: never type into it.

The left column is at least 78 columns wide. The status pane has 5
rows, the watch pane about a third, and the shell pane the rest.

In the main checkout, `kobo status` lists every work item and `kobo
watch` follows every run until ctrl+c. In a work item's worktree,
`kobo status` lists only that item and `kobo watch` follows its run.

`kobo status` prints a title first: `kobo status · 15:04:05` in the
main checkout, and `kobo status · 0051-some-slug · 15:04:05` in a work
item's worktree. The branch loses its type and the slash. In the main
checkout the table has the columns BRANCH, PHASE, PULL REQUEST,
JOBS, TIME and TOKENS IN/OUT. In a work item's worktree it has the columns PHASE, JOBS, TIME and
TOKENS IN/OUT. The lines the board sync writes come after the table.

kobo warns when it finds no planner or watch pane.

`worktree.sh` types each resize warning into the planner pane, as well
as printing it. When one comes into your pane, tell the user. It names
the sizes the panes were left at, and the user drags the borders.

On a terminal, `kobo status` colors its table when `NO_COLOR` is
empty. The header is bold. A failed phase is red, building and
verifying are yellow, verified and pull request open are green, and
merged is dim. A pull request is green when open, magenta when merged
and red when closed. The lines under the table are red.

After the user approves the plan with `kobo approve`, which builds
`bin/kobo` and starts the run, `kobo run`
builds the work and opens the pull request. When the run ends, it
sends its result to the planner pane. Tell the user the result and
what to do next.
The [Kōbō](web/docs/architecture/kobo.md) page describes each step.

### Other work

1. Name the branch as
   [`rules/git-naming/RULE.md`](rules/git-naming/RULE.md) says.
2. Write a short brief to the scratchpad. Give the task in the user's
   words, what you already know, and the skills or commands to use.
   The new session does the research.
3. From the main checkout, run:

   ```bash
   scripts/worktree.sh new <type/name> <brief-file>
   ```

   It makes `.worktrees/<name>` from main, links in the local files git
   doesn't keep, and opens the space with Claude started on the brief.
4. Tell the user the space's name. The work goes on in that session.
   Do not do it in this one too.

## Removing a worktree

When the branch is merged into main, and only when the user asks, run
this from the main checkout:

```bash
scripts/worktree.sh remove <type/name>
```

It removes the worktree, deletes the branch and closes the space. It
stops if the worktree has uncommitted changes or the branch isn't
merged. For a feature started with `kobo`, give the branch's name
after `kobo number` renamed it, such as `feature/NNNN-<slug>`.

## The result of a run

When `kobo run` ends, it types its result into the planner pane and
presses Enter. If you are typing in that pane at that moment, the
result mixes with your text. Wait for the run to end before you type.
