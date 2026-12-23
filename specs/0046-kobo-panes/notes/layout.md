# Three panes in the left column

Run on 2026-12-23 with `herdr-app` and `hc 0.1.23`. The script is
in the scratchpad and is not kept. It made a throwaway space,
`risk-layout`, with plain shells and no Claude, and closed it at the
end.

## What I ran

1. `space.new` with `--focus false`, which gives the top-left terminal
2. `pane.split` right of it, for the planner
3. `pane.split` down from the top-left pane, for the watch pane
4. `pane.split` down from the watch pane, for the shell
5. `space.select` on the new space, then `pane.resize` steps:

   ```bash
   herdr-app do pane.resize \
     '{"pane":"<p>","direction":"up","amount":40}'
   herdr-app do pane.resize \
     '{"pane":"<p>","direction":"up","px":40}'
   ```

6. `space.close` with `confirmed: true`, then `space.select` back to the
   space the user was in. `herdr-app ls` no longer listed `risk-layout`

## What came back

- After the splits, the left terminals had 27, 12 and 12 rows, and the
  planner 59. Each `down` split halves the pane it splits. The left
  and right columns had 91 columns each
- `pane.resize` with `amount` failed, and Herdr listed the arguments
  it takes: `direction`, `pane` and `px`. `scripts/worktree.sh` sends
  `amount` now. So its resize fails every time, and spaces keep the
  even split. This space has 91 and 91 columns, not about 40/60
- `hc get` prints a terminal's size as `cols` and `rows`. `resize_to`
  reads `columns`, which is not there, so its width check also fails
- With `px` and the space not shown: `that pane isn't on screen`
- With `px` and the space shown, each step of 40 px moved a border:
  - `up` on the status pane: 27/12/12 rows became 25/14/12. The status
    pane gave rows to the watch pane
  - `down` on the watch pane: 25/14/12 became 25/17/9. The watch pane
    took rows from the shell
  - `left` on the status pane: the left column went from 91 to 86
    columns, and the planner from 91 to 96

## What it means for the plan

- Three panes in the left column work, made with two `down` splits
- `pane.resize` takes `px`, not `amount`, and the width is `cols`. The
  fixes are part of this spec, as the layout does not get its sizes
  without them
- One step moves a border about 2 rows or 5 columns. A loop that
  checks the sizes after each step, as `resize_to` does, can give each
  left pane about a third of the rows. It steps `up` on the status
  pane until that pane has about a third. Then it steps `down` on the
  watch pane until that pane has about half of what remains
- The resize still needs the space on screen. The script shows it, as
  now, and goes back to the space the user was in
