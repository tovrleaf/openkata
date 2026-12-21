# The run's result in the planner pane

Run on 2026-12-21 in the test space of `layout.md`. The planner pane
ran a fresh Claude Code session.

## What I ran

A Python script that forks, calls `setsid` as `kobo approve` does
for `kobo run`, then:

1. Lists the terminals with `hc ls --json` and runs `hc get` on each,
   to find the one with the labels `openkata.pane=planner` and
   `herdr.space=<the test space>`
2. Runs `hc send <terminal> "<message>"`

I ran it twice:

- With the planner idle, sending `kobo run ended: failed (test 1,
  idle). Reply with OK only.`
- With the planner busy on `sleep 25` in Bash, sending `kobo run
  ended: done (test 2, busy). Reply with OK2 only.`

## What came back

- The detached process had a session of its own, found the planner
  (`t14w`) by its labels, and reached hc
- Idle: `hc send` answered `{"started":true,"status":"idle"}`. The
  message arrived as a prompt, and Claude replied `OK`
- Busy: `hc send` answered `{"started":true,"status":"working"}`. The
  message waited in Claude Code's queue and was taken while the sleep
  ran. Claude replied `OK2`, and `DONE` once the sleep ended
- hc wraps the text in `<hc from="t14t">...</hc>`. `t14t` was the
  terminal the script was started from, which the process inherits
  in `HC_TERMINAL_ID`

## What it means for the plan

- `kobo run`, started in the background by `kobo approve`, can send its
  result to the planner with `hc send`, whether the planner is busy or
  idle
- The `from` tag will name the planner's own terminal, since the
  planner runs `kobo approve`. That is harmless, and the message says
  that it comes from kobo run
- `hc send` waits while the user has an unfinished draft in the pane.
  It types into a dialog only with `--force`, which kobo does not use
