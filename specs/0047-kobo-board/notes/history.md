# Risk: Finding What Happened to an Old Spec

Tested on 2026-12-23, read-only, with `gh` on `tovrleaf/openkata`.
Result: **failed as planned, passed after a change**. The plan took the
Status from the pull request that brought the spec folder to main. That
does not work, so the Status now comes from the frontmatter and the
pull request from the branch name.

## What ran

1. The pull request of the commit that first added each
   `specs/NNNN-*/spec.md`, from `gh api repos/.../commits/<sha>/pulls`
2. The pull request of the last commit that changed each spec folder
3. The merged pull requests (`gh pr list --state merged --limit 200`,
   65 of them) whose branch is `<type>/NNNN-*`
4. The pull request of the commit that added `validation-report.md`

## What came back

- Rule 1 gives merged pull request #28 (`new-skill`) for 0019 and
  0022. 0019 is a Draft that was never built. 0022 was withdrawn. A spec
  reaches main as a draft in someone's pull request, so a merge says
  nothing about whether it was built
- Rule 2 gives #61 (`chore/spec-statuses`) for 0031 and 0038: a later
  chore touched many spec folders. It gives nothing for 0001
- Rule 3 is right each time it finds one: 23 specs, among them 0004,
  0014, 0023, 0038 and 0043–0046. It also finds 0032, a Draft whose
  spec was merged through `chore/0032-skip-empty-deploys`
- Rule 4 is wrong for some: 0009 and 0010 point to `fix/embed-images`,
  and 0027 points to 0024's pull request
- 0001–0003, 0007, 0011 and 0012 have no rule that finds their pull
  request. 0005 has no `spec.md`

## What it means for the plan

- The Status comes from the frontmatter on main. Done or Implementing
  is Done. A spec is Implementing only once it is approved, and it
  reaches main only when its pull request merges. Draft is
  Backlog. Withdrawn is archived
- The Pull request and Merged come from the merged pull request whose
  branch is `<type>/NNNN-*`, when there is one. Otherwise they stay
  empty, unless the user gives `--pr <number>`
- A folder without `spec.md` is refused, and `--dry-run` shows each
  card before the user lets it be written
