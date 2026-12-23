Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Fix how kobo finds its Herdr panes, give kobo status and kobo watch a pane each, and add colors to kobo status.

1. The bug. kobo run never told the planner that the run of spec 0045 ended, and kobo approve never switched the kobo run pane to kobo watch. Both look up a pane with herdr.Terminal (internal/herdr/herdr.go), which reads each terminal's id from the 'id' or 'terminal' field of 'hc ls --json'. hc 0.1.23 names it 'address' ("address":"t151") and gives "state":"live", not a 'live' boolean. So every id is empty, no pane is found, and Notify returns nil without a warning. The tests use a made-up shape ({"id":"t9","live":false}). Read the real fields, test against real hc output, and print a warning when the planner or a pane is not found, so a miss is never silent again.

2. The layout, in the user's words: I would want to have status at top left, watch at middle left. So the left column has three panes: kobo status --watch at the top, kobo watch in the middle, and the shell at the bottom. The planner stays on the right at full height.

3. Add some colors to kobo status for easier reading.

Found when this work item was made: kobo new printed "KeyError:
'columns'" twice and "worktree: warning: could not resize the panes".
resize_to in scripts/worktree.sh reads the field "columns" from
'hc get <terminal> --json', but hc 0.1.23 names it "cols" ("rows" is
right). Fix it with the rest, and check every field kobo and
worktree.sh read from hc and herdr-app against their real output.
