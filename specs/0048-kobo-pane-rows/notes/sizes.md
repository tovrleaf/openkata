# The sizes the user chose, and one-row steps

Run on 2026-12-23 with `herdr-app` and `hc 0.1.23`, in a throwaway
space, `demo-0048`. The scratchpad script made it as `kobo new` would,
with plain shells and no Claude. It sized the rows by requirement 1 as
first planned: each left pane 30% to 37%.

## What I ran

1. The script sized the space: 76 columns left and 106 for the
   planner, and 18, 17 and 17 rows. The status pane showed a mock of
   the new table: this branch's row, without LAST COMMIT
2. The user dragged the borders, and `hc get` read the sizes
3. With the space shown, `pane.resize` steps of 8, 16, 24 and 40 px on
   the status pane, each undone by a step the other way

## What came back

- At 76 columns, the header wrapped: `TOKENS IN/OUT` broke after
  `IN/O`. With this branch, the header and the row are 78 columns
- After the drag: status 78 × 5, watch 78 × 16, shell 78 × 29, and the
  planner 105 × 59. That is 10%, 32% and 58% of the 50 rows, and 43%
  of the 183 columns
- The user closed the shell's terminal at some point, and the pane got
  a new one. `hc get` on the old one still answered, with 200 × 120
- Steps of 16 px moved the border one row each time: 5, 6, 7, 6, 5.
  24 px moved 2 rows and 40 px 3. 8 px moved one row once and was not
  tried again
- With the space not shown, every step failed, as `notes/layout.md` of
  0046 says

## What it means for the plan

- The status pane gets 5 rows: the line with the time, the header and
  its one item, with room for one line under the table
- The watch pane gets about a third of the column's rows, and the
  shell the rest
- The left column gets at least 78 columns, so the table of a branch
  like this one does not wrap. The 42% cap goes
- Steps of 16 px reach 5 rows exactly. `resize_rows` steps by 16 px
- The script reads the terminals it made a moment before, so a closed
  terminal is not a risk for it
