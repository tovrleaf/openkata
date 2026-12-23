# What hc ls and hc get print

Run on 2026-12-23 with `hc 0.1.23`, in the space of this work item.

## What I ran

```bash
hc ls --json
hc get "$HC_TERMINAL_ID" --json
hc ls --json --label openkata.pane=planner \
  --label "openkata.worktree=$PWD"
hc ls --json --label "openkata.worktree=$PWD"
hc ls --all --json
```

## What came back

`hc ls --json` is an object. The list is under `terminals`, and each
entry has these fields:

```json
{"hidden_finished":0,"terminals":[
  {"address":"t155","agent":"claude-code",
   "cwd":"/Users/.../.worktrees/kobo-panes","state":"live",
   "status":"working","turn":0,
   "where":"feature/kobo-panes / kobo-panes"}]}
```

- The id is `address`. There is no `id` or `terminal` field
- `state` is the string `"live"`. There is no `live` boolean. `hc ls`
  lists only live terminals. `--all` adds finished ones
- `hc ls` does not print labels. `hc get <t> --json` prints them under
  `labels`, with the `openkata.pane` and `openkata.worktree` that
  `worktree.sh` set
- `hc ls --label K=V` is repeatable and keeps only the terminals with
  all of these labels. With the planner's two labels it returned only
  `t155`, this planner. With the worktree label alone it returned the
  three terminals of this space: `t154`, `t155` and `t156`

## What it means for the plan

- `herdr.Terminal` reads `address` and `state`. Its id check finds
  `id` and `terminal` empty for every terminal, so it never found a
  pane. That is why `kobo run` sent nothing to the planner of 0045,
  and `kobo approve` did not switch the `kobo run` pane
- One `hc ls --json --label ... --label ...` call finds a pane. kobo
  no longer runs `hc get` on every terminal of the machine
- Spec 0044's risk test used a Python script that read the right
  fields. The Go code had tests only on a made-up shape. The tests of
  this spec use the output above as it came back
