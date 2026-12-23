Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Fix the left column of a kobo work item's Herdr space. kobo new opened the space for kobo-board with the kobo status pane at about 0 rows, so its table could not be seen; the user had to drag it open by hand. After that, hc get gave the left panes 6, 15 and 30 rows; spec 0046 aims for about a third each. The columns are right (76 left, 106 planner). The rows come from resize_rows in scripts/worktree.sh, which steps the status pane up while it has over 34% of the rows; it ran far past that, so the sizes it reads from hc get during the resize may not match. See specs/0046-kobo-panes/notes/layout.md. Also: at 76 columns the kobo status table wraps its LAST COMMIT column onto a second line; make it fit the pane. Colors seemed to work: the only item was in planning, which has no color.
