# Which border `pane.resize` moves

Run on 2026-12-23 with `herdr-app` and `hc 0.1.23`. The script is in
the scratchpad and is not kept. It made a throwaway space,
`risk-borders`, with plain shells and no Claude, and closed it at the
end. The space the user had on screen was shown again.

## What I ran

1. `space.new` with `--focus false`, a `right` split for the planner,
   and two `down` splits for the watch and shell panes, as
   `scripts/worktree.sh open` makes them
2. `space.select` on the new space, then `pane.resize` steps of `px`
   40, one at a time. After each step, `hc get` read the rows of the
   three left terminals:

   ```bash
   herdr-app do pane.resize \
     '{"pane":"<p>","direction":"up","px":40}'
   ```

3. `space.close` with `confirmed: true`, then `space.select` back to
   the space the user was in

## What came back

Rows of status, watch and shell:

| Step | Rows |
|------|------|
| start | 27/12/12 |
| `up` on status | 25/14/12 |
| `down` on status | 27/12/12 |
| `up` on watch | 25/14/12 |
| `down` on watch | 25/17/9 |
| `up` on shell | 25/14/12 |
| `down` on shell | 25/17/9 |
| `down` on shell | 25/19/7 |

- A pane moves its border on the side the direction names, when it
  has one there. `up` on the watch pane moved its top border: the
  watch pane grew and the status pane shrank
- A pane with one border moves that border either way. The status
  pane moves its bottom border, `up` and `down`. The shell pane moves
  its top border, `up` and `down`
- Each step moved a border 2 or 3 rows

## What it means for the plan

- This is the bug. `resize_rows` steps `up` on the watch pane to shrink
  it, which grows it and shrinks the status pane, until the status
  pane cannot shrink. That gave 0047's space and this one a status
  pane of about 1 row
- Requirement 1 holds: the status pane moves the border between status
  and watch, and the shell pane the border between watch and shell.
  `up` on the shell pane grows the shell, `down` shrinks it
- A step of 2 or 3 rows can reach 30% to 37% of 51 rows (16 to 18)
- The fake Herdr of the tests moves borders as this table shows
