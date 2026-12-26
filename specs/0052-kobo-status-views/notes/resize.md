# The fixed resize on real Herdr

Run on 2026-12-26 with `herdr-app` and `hc`, font size 13. The script,
`fixed.sh`, is in the scratchpad and is not kept. It made a throwaway
space, `risk-rows`, with plain shells, as `scripts/worktree.sh open`
splits it. It closed the space and showed the user's space again.

## What I ran

The splits of `open_space`, then `resize_cols` from
`scripts/worktree.sh`, and a `resize_rows` with the fix of
requirements 8 and 9:

- `step` returns 0 when the size moved the way it meant, and 2 when
  it stayed for 1 s. It returns 1 when the size moved the other way or
  a call failed
- `resize_rows` counts the steps in a row that return 2, and stops
  after three. A step that returns 0 sets the count back to 0. A step
  that returns 1 stops it at once

## What came back

| | Status | Watch | Shell | Left columns |
|-|--------|-------|-------|--------------|
| start | 27 | 12 | 12 | 91 |
| end | 5 | 18 | 27 | 81 |

- The watch pane ended with 36% of the rows, in 30% to 37%. No warning
- Of 23 steps on the status pane, one left it at 20 rows, at the same
  place as in `rows.md`. The next step moved it again
- Of 16 steps on the shell pane, one left it at 18 rows
- No two steps in a row changed nothing

## What it means for the plan

- The fix works as written. Requirements 8 and 9 stay
- Three steps in a row with no change is a safe limit: in 39 steps,
  no two in a row changed nothing
