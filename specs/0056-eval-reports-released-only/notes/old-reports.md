# The old reports at the commit that added them

## What ran

For each report on `main` without `content_sha256` (17), `git log
--diff-filter=A` found the commit that added it. `git archive` of the
skill at that commit went to the scratchpad. A small program in a
scratch module, `github.com/tovrleaf/openkata/scratch` with a `replace`
to the worktree, called `measurements.Shipped(dir, "")`,
`ShippedHash` and `EvalContentHash` on it. It compared the shipped hash
with `measurements.SecurityFor` of the report's `skill_version`, read
from the current skill folder.

The same program checked the 16 reports with `content_sha256`. Each
matches `EvalContentHash` of today's files. Each of the 15 skills'
current files also match the `shipped_sha256` of its version's security
file.

## What came back

| Skill | Version | Commit | Matches the release |
|---|---|---|---|
| clear-writing | 1.0.0 | 80582ae | yes |
| commit-conventions | 1.4.0 | 80582ae | yes |
| create-adr | 1.2.1 | 80582ae | yes |
| create-evals | 1.0.0 | 80582ae | **no** |
| create-profile | 1.1.0 | 80582ae | yes |
| create-rule | 1.2.1 | 80582ae | yes |
| create-skill | 1.3.1 | 80582ae | yes |
| critical-thinking (4.6) | 1.0.0 | 34933a0 | **no** |
| critical-thinking (5.5) | 1.0.0 | 80582ae | **no** |
| git-worktree | 1.0.1 | 80582ae | yes |
| github-create-pr | 1.1.0 | 80582ae | yes |
| grill-me | 1.0.1 | 80582ae | yes |
| grill-with-docs | 1.0.0 | 80582ae | yes |
| makefile-conventions | 1.0.1 | 80582ae | yes |
| spec-workflow | 1.2.1 | 80582ae | no security file |
| spec-workflow | 1.3.0 | 6816d1a | yes |
| web-performance-audit | 1.0.0 | 550119e | yes |

- `create-evals`: at 80582ae, `SKILL.md` had 16 lines more than at
  `skills/create-evals/v1.0.0`. Commits e416d9c and 963ae9b removed them
  on 2026-12-28, so today's files match 1.0.0 again. The report scores
  100, and the site shows it as the Sonnet 5.5 score of 1.0.0
- `critical-thinking`: 34933a0 changed `SKILL.md` after the 1.0.0 tag.
  Both reports tested that text. 1.1.0 is current, so neither shows
- `spec-workflow` 1.2.1 has no security file. 1.3.0 is current

## What it means for the plan

Rebuilding both hashes from the commit that added a report works, and
it finds the fault in old reports too. With the new rule, the index
loses one score that shows today, the Sonnet 5.5 score of
`create-evals`, and no other.

Not proved: that each report tested the files as committed. A run on
uncommitted edits would give another hash. The Sonnet 5.5 reports ran
from 08:34 to 08:49 on 2026-12-06 and were committed at 10:50 that day.
