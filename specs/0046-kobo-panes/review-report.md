# Review

## Findings

### Missing docs: AGENTS.md still says three Herdr panes

- **Where**: `AGENTS.md:69`
- **What**: The branch makes `kobo new` open four panes (`kobo status`,
  `kobo watch`, `shell` and `planner`). `HERDR.md`, `worktree.sh` and
  `web/docs/architecture/kobo.md` now say four. The factory section of
  `AGENTS.md` still says "a worktree with three Herdr panes", so an
  agent that reads only `AGENTS.md` gets the old layout.
- **Fix**: Change "three Herdr panes" to "four Herdr panes" in the
  factory section of `AGENTS.md`.

## Suggestions

- `cmd/kobo/approve.go:83`: the doc comment of the approve flow still
  says it "points the kobo run pane at kobo watch". Say the kobo watch
  pane, with the `kobo-run` pane as the fallback for older work items.
- `internal/herdr/herdr.go:18`: `PaneStatus` is not used in Go code.
  `worktree.sh` writes the `status` label itself. Drop the constant, or
  keep it with a comment that names the script that uses it.
- `cmd/kobo/approve_test.go:116`: the comment points to
  `notes/hc-ls.md`, which sits in the spec folder and is not near the
  code. Name the full path, or describe the `hc ls --json` shape in the
  comment.
- `internal/herdr/herdr.go`: `Terminal` now reads only the `address`
  and `state` fields of `hc ls --json`, and it drops the old fallbacks
  for `id`, `terminal` and `live`. If a Herdr version prints the old
  shape, every lookup returns no pane and gives only the new "no pane"
  warnings. A short note in the code on the Herdr version this shape
  comes from would help the next reader.
- `scripts/worktree.sh`: `resize_rows` has no test of its stepping
  logic. The new test's fake `hc` always reports 10 rows, so `step`
  fails on its first call. A fake whose sizes change with each
  `pane.resize` would cover the up and down branches.
- `scripts/worktree.sh:16`: the header says each left pane keeps "at
  least a quarter of its rows". `resize_rows` never checks that. It
  aims for status at or under 34% and watch between 30% and 37%. Say
  that in the header, or check the floor.
- `cmd/kobo/run_test.go:135`: the variadic `noPlanner ...bool` flag on
  `fakePlannerHerdr` is a hidden option. A plain `bool` parameter, or
  a second helper, reads more clearly.

One finding: `AGENTS.md` still describes three Herdr panes. The code,
the color output and the pane fallback look correct, and the tests
pass.
