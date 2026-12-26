### Changed
- `kobo status` prints a title first: `kobo status · 15:04:05` in the main checkout, and `kobo status · <branch> · 15:04:05` in a work item's worktree. The word `at` is gone.
- In a work item's worktree, the table has the columns PHASE, JOBS, TIME and TOKENS IN/OUT, so it fits the 5-row, 81-column status pane.
- The lines the board sync writes come after the table, and `--watch` keeps the last ones and prints them every round.

### Fixed
- The resize of the left panes in `kobo new` goes on past a step that leaves a pane's rows the same. It stops after three such steps in a row.
- `worktree.sh open` types each resize warning into the planner pane. The warning names the sizes the panes were left at.
