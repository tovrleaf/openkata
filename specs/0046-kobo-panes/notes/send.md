# hc send to a shell pane and to the planner

Run on 2026-12-23 with `hc 0.1.23`, in the space of this work item.

## What I ran

1. The `kobo run` pane, `t154`, ran `kobo status --watch`. As `kobo
   approve` does:

   ```bash
   hc interrupt t154
   sleep 1
   hc send t154 "echo RISK-A-OK"
   hc read t154 | tail -4
   ```

   Then `hc send t154 "<main checkout>/bin/kobo status --watch"` to
   start the status loop again
2. As `Notify` does, one line to this planner session, `t155`, while
   it was busy:

   ```bash
   hc send t155 "RISK-B: test line from hc send, no action needed"
   ```

## What came back

1. `hc interrupt` answered `{"key":"ctrl+c","outcome":"unknown"}` and
   stopped the loop. `hc send` answered
   `{"started":null,"status":null,"turn":0}`. The screen showed
   `echo RISK-A-OK` typed at the prompt and `RISK-A-OK` below it
2. `hc send` answered `{"started":true,"status":"working","turn":1}`.
   The line arrived in this Claude Code session as a message from the
   user, during the turn

## What it means for the plan

- Once kobo finds the pane, `hc interrupt` and `hc send` switch a
  shell pane to another command, as spec 0044 found
- `hc send` to a busy planner delivers the result message. The bug
  was only in finding the pane
- The watch pane is an idle shell until `kobo approve`. `hc interrupt`
  on an idle prompt only clears the line. So `kobo approve` can stop
  the pane and type into it in both cases. The pane may be new, or it
  may still run `kobo watch` from the last run
