# The layout in a Herdr space

Run on 2026-12-21 with herdr-app and hc on the host, in a space named
`risk-test-0044` with the scratchpad as its folder. The space was
closed afterwards.

## What I ran

1. `herdr-app do space.new --name risk-test-0044 --tab work --folder
   <dir> --focus false`. It answered with the space, the tab and the
   terminal `t14v`, a login shell (`/bin/zsh -l`)
2. `pane.split` right of that pane, with `argv: ["claude"]`. It
   answered `{"pane": ..., "terminal": "t14w"}`
3. `pane.split` down of the first pane, with no argv. It answered
   `{"pane": ..., "terminal": "t14x"}`, a login shell
4. `pane.rename` on each pane: `kobo run`, `planner`, `shell`
5. `hc label <t> openkata.pane=<name>` on each terminal
6. `pane.resize` on the `kobo run` pane, and a screenshot with
   `herdr-app shot` after each step

## What came back

- The panes sit as planned: `kobo run` top left, `shell` below it,
  `planner` on the right at full height. The screenshot shows each
  pane's name in its title bar
- `herdr-app ls` does not show a pane's name: the terminal's `name`
  stays `null` after `pane.rename`. So a pane cannot be found by its
  name
- `hc label` sets labels. `hc get <t> --json` shows them beside
  Herdr's own, such as `herdr.space` with the space's ID. `hc ls
  --json` does not show labels, so a search by label runs `hc get` on
  each terminal
- `pane.resize` fails with `that pane isn't on screen` while the space
  is not shown. With the space shown by `space.select`, it works
- The direction says where the border moves. On the top-left pane,
  `left` by 200 px narrowed the left column to 69 of 163 columns, about
  42%. `down` by 200 px made the top pane 34 of 55 rows, about 62%
- `hc get` reports a terminal's columns and rows a moment after a
  resize, not at once. Right after the first resizes it still gave the
  old sizes
- Starting `claude` in a new folder can show a dialog first. In the
  planner pane, `worktree.sh` already marks the worktree as trusted

## What it means for the plan

- The layout can be built with `space.new` and two `pane.split` calls,
  in that order
- kobo finds its panes by labels it sets, `openkata.pane` and
  `openkata.worktree`, not by pane names. The names are for the user
- Resizing to 40% and 60% means showing the space for a moment, then
  showing the space the user was in again. The window's size is not
  known. So the resize moves the border in steps, and reads the sizes
  with `hc get` once they change after each step
