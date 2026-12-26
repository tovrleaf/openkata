# Why `resize_rows` stopped

Run on 2026-12-26 with `herdr-app` and `hc`, font size 13. The scripts
are in the scratchpad and are not kept. Each made a throwaway space,
`risk-rows`, with plain shells and no Claude, as
`scripts/worktree.sh open` splits it. It closed the space at the end
and showed the user's space again.

## What I ran

1. `rows.sh`: the splits of `open_space`, then `resize_cols` and
   `resize_rows` from `scripts/worktree.sh`. Its `step` logs each size
   it reads and the time it took
2. `probe.sh`: the same splits, then 22 `pane.resize` steps of 16 px,
   `up` on the status pane, 0.3 s apart. After each step, `hc get`
   read the rows of the three left terminals

## What came back

`rows.sh` ended at 20, 19 and 12 rows, as the spaces of 0051 and 0052
opened. The columns went from 91 to 81 in two steps. Seven `up` steps
on the status pane each took it one row down, in 0.2 s. The eighth
answered `{"ok":true}`, and the status pane stayed at 20 rows for 2.5 s.
`step` waits 1 s, so it failed, and `resize_rows` warned and stopped.

`probe.sh`, rows of status, watch and shell:

| Step | Rows |
|------|------|
| start | 27/12/12 |
| 1 to 6 | 26/13/12 ... 21/18/12 |
| 7 | 20/18/12 |
| 8 | 20/19/12 |
| 9 to 22 | 19/20/12 ... 6/33/12 |

- 22 steps of 16 px took the status pane down 21 rows. A row is about
  16.8 px, not 16
- So a step moves the border 16 px, but the row counts of the two
  panes round apart. Step 7 took a row from the status pane and gave
  the watch pane none. Step 8 gave the watch pane a row and took none
  from the status pane
- The next step after one that changed nothing works again
- A 0.3 s wait, as in the user's manual run, does not avoid it. The
  probe waited 0.3 s, and step 8 still changed nothing. A manual run sees
  only the end sizes, so a step that changes nothing goes unnoticed

## What it means for the plan

- `step` is wrong to fail when the size stays. A step that leaves the
  pane's size the same moved the border less than a row. The next step
  moves it
- A size that moves the other way is still a fault, and stops the
  resize
- Steps that change nothing, many in a row, mean the border cannot move.
  The resize must stop then too, so it stops after three in a row
- The fake Herdr of the tests moves one row per 16 px step. It hid the
  fault. It must keep the borders in pixels, with a row of 17 px, so
  some steps change nothing
