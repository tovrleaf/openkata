Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

Make kobo run fetch main and rebase the work item's branch onto origin/main before it opens the pull request, as best practice. Today kobo run never fetches main: the verifier and the pull request writer diff against the local main (internal/factory/verify.go:55, internal/factory/pr.go:112), so PR #68 (spec 0049) opened with conflicts after PR #67 merged into main during its run. Questions to settle: rebase before the verification rounds and again just before the pull request; what to do when main moved after verification (repeat a round, or only make ci); a rebase that conflicts (stop the run, or a fix task); the branch was pushed by kobo number, so pushing a rebased branch needs --force-with-lease as the GitHub App; and use origin/main after a fetch as the base of every diff.
