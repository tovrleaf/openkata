# Grilling: kobo status Fits a Work Item's Pane, and the Rows Get Sized

## Spec

- **Should plain `kobo status` print the title too?** Yes, in both
  forms and both views. Without it, the worktree's table says nothing
  of which work item it shows. Requirement 1 now covers plain `kobo
  status`
- **How long do the board lines stay on screen in `--watch`?** The
  board syncs once a minute. The lines of the last sync show after the
  table every round, until the next sync. Added requirement 6
- **How does the user hear that the resize failed?** The warning went
  to `kobo new`'s output in the main checkout's pane, unseen. The
  planner reads its brief before the resize ends, so it cannot look for
  a warning at the start. `worktree.sh` types each warning into the
  planner pane, as `kobo run` does with its result. The warning gives
  the sizes and says to drag the borders. Added requirements 10
  and 11. A `warnings.log` for a later retro was dropped: nothing reads
  it yet. The retro card on the board holds that question
- **What if the worktree view has more lines than the pane has
  rows?** A round of `--watch` ends with no newline, so 5 lines fit 5
  rows. Past 5 lines the title scrolls off. That takes a stop reason, a
  gh problem and a board line at once, and is out of scope. Added
  requirement 7
