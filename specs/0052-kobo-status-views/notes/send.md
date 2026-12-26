# A warning typed into a busy planner

Run on 2026-12-26 with `hc`. The script, `send.sh`, is in the
scratchpad and is not kept. It made a throwaway space, `risk-send`, in
this worktree. Its right pane was Claude, model Haiku, started with a
brief as `split_args` gives it. It closed the space and showed the
user's space again.

## What I ran

1. The brief: "Do not use any tools. Write a 2500-word story about a
   lighthouse keeper, then stop."
2. 6 s after the split, while Claude was writing, `hc send` typed the
   warning of requirement 11 into its terminal
3. `hc read` printed the screen 2 s later, and again when the turn and
   the next one ended

A first try with a 400-word story did not test this: the turn ended in
7 s, before the send.

## What came back

- `hc get` gave the state `working` before the send, and `hc send`
  exited 0
- 2 s later, the warning stood in Claude's queue, under the story it
  was writing. `hc send` wraps the text as `<hc from="t16h">...</hc>`,
  naming the terminal that sent it
- The story went on to its end, in 30 s. The warning did not cut into
  it or stop the turn
- Then Claude took the warning as its next turn. It said the panes
  could not be sized, gave the sizes, and said to drag the borders. It
  changed nothing

## What it means for the plan

Requirement 12 holds. A warning typed into a planner that is still on
its brief waits for the turn to end, and the planner tells the user.
