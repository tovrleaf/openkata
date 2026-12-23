# Grilling: A Work Item's Panes Show Its Own Status, at Sizes That Fit

## Spec

- **At 76 columns, the columns before LAST COMMIT take 74. What should
  `kobo status` do when cutting LAST COMMIT cannot make the table
  fit?** The user does not need LAST COMMIT. The column goes, and with
  it the cutting and the terminal width. Requirements 6–10 on the width
  became one requirement that drops the column, and the width risk
  went
- **Which items should `kobo status` and `kobo watch` show?** In a
  work item's worktree, only its own item. In the main checkout, all
  of them. `kobo status` from main lists every item, as now.
  `kobo watch` from main follows every item, where it now says "This
  work item has not run yet." Added requirements for both
- **How does `kobo watch` in the main checkout follow every work
  item?** My answer was to follow the runs going when it starts and
  exit when they end. The user chose to keep watching until ctrl+c, and
  to pick up runs that start later. Added requirement 10 and a
  rejected approach
- **What does `kobo status` list in a worktree made by
  `scripts/worktree.sh new`, which is not a kobo work item?** Its own
  item, as in any worktree other than the main checkout: `workTrees`
  already counts every worktree on a branch as a work item. Requirement
  7 says so
- **Should the resize go on after a step that moved the wrong way?**
  No. A wrong step is how 0047's space lost its status pane, so
  `resize_rows` stops at once and warns. Requirement 3
- **What sizes should the panes get?** The user opened a demo space,
  dragged the panes and chose from the sizes read back
  (`notes/sizes.md`). The status pane gets a fixed 5 rows, the watch
  pane about a third and the shell the rest. The left column gets at
  least 78 columns, so this branch's table does not wrap. Changed
  requirements 2, 4 and 5, and added a risk. No branch is left open
