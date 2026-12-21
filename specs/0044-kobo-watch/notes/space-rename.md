# Renaming the space

Run on 2026-12-21 on the test space of `layout.md`.

## What I ran

```bash
herdr-app do space.rename \
  '{"id":"<space>","name":"risk-test-0044-renamed"}'
herdr-app ls   # the space found by its folder, as worktree.sh does
herdr-app do space.close '{"id":"<space>","confirmed":true}'
```

## What came back

- `space.rename` answered `{"ok": true}`, and `herdr-app ls` showed the
  new name on the space whose `folder` is the test folder
- The space can be found by its folder, as `space_of` in
  `scripts/worktree.sh` does
- `space.close` closed the space and ended its terminals. The space
  still shows in the `recent` list of `herdr-app ls`, not in `spaces`

## What it means for the plan

`kobo number` can find the work item's space by its folder, the
worktree, and rename it to the numbered branch with `space.rename`.
