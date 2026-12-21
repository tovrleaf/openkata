# Switching the program in the kobo run pane

Run on 2026-12-21 in the test space of `layout.md`, on the login shell
in the `kobo run` pane.

## What I ran

```bash
hc send t14v 'while true; do echo status-watch $(date +%s); sleep 1; done'
sleep 3
hc interrupt t14v
hc send t14v 'echo SWITCHED-TO-WATCH'
hc read t14v
```

## What came back

- `hc send` answered `{"started":null,"status":null,"turn":0}`. The
  loop ran and printed a line each second
- `hc interrupt` answered `{"key":"ctrl+c","outcome":"unknown"}`. The
  loop stopped all the same, and the shell showed `^C` and its prompt
- The second `hc send` ran at the prompt, and printed
  `SWITCHED-TO-WATCH`

## What it means for the plan

- The `kobo run` pane can be a shell that kobo types commands into.
  `kobo new` types `kobo status --watch`, and `kobo approve` stops it
  with ctrl+c and types `kobo watch`
- `hc interrupt` does not report whether the program stopped, so kobo
  must not depend on its `outcome`. kobo sends ctrl+c and then the
  command
- When `kobo watch` ends, the shell stays, so the user can run it
  again
