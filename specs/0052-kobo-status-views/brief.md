Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Give kobo status a narrow view in a work item's worktree, with a dotted title in both views, and find why the left column's rows were not sized.

The user's words: "I like C, but let's have a small middle dot between kobo status, branch name and time. Drop 'at'." "We do not need pull request either in worktrees/branches, right?" "Yes, use the dot in main too."

1. In a work item's worktree, kobo status (and --watch) prints the branch in the title and drops the BRANCH and PULL REQUEST columns. The phase already says pull request open, merged, or failed for a closed one, and kobo run sends the URL to the planner pane. Mock the user approved:

   kobo status · 0051-risk-critical-thinking · 00:31:41
   PHASE     JOBS  TIME  TOKENS IN/OUT
   planning  0     0s    -

   The branch drops the "feature/" prefix. The dot is U+00B7 with a space on each side. Today the table is 86 columns and wraps in the 81-column status pane.

2. In the main checkout, the table keeps every column, and the title becomes "kobo status · 00:31:41", with no "at".

3. Lines that kobo status prints above the table, such as "no card for 0051: run kobo board add 0051", push the table out of a 5-row pane. In the worktree view, put them after the table or leave them out.

4. The rows of the left column were not sized. The space of feature/0051-risk-critical-thinking opened with the status, watch and shell panes at 20, 19 and 12 rows (81 columns, which is right). Spec 0048 wants 5 rows, 30-37% and the rest. resize_rows in scripts/worktree.sh seems to have stopped after a few steps, and its warning goes to kobo new's output. By hand from the planner, herdr-app pane.resize with 16 px and a 0.3 s wait gave every step: 15 up on the status pane, 18 up on the shell pane, to 5, 16 and 30. Find why the script stopped and fix it. Maybe also make the warning visible to the user.

Files to expect: internal/factory/status.go and its tests, cmd/kobo/status.go, scripts/worktree.sh and scripts/scripts_test.go, HERDR.md and web/docs/architecture/kobo.md. Follow AGENTS.md, HERDR.md and the kobo-plan skill.
