---
status: Implementing
depth: Standard
---

# Grilling by Depth, and shellcheck in make ci

## Story

As the maintainer, I want the planner to question a plan before I
approve it. How hard it questions depends on the depth. A Quick spec
is small and gets no grilling. A Standard spec is grilled with
`grill-with-docs`. A Deep spec is grilled with `grill-with-docs`, and
its design is grilled with `critical-thinking`. Grilling means both:
grilling the spec, and grilling a Deep spec's design. Only a Deep spec
has a design.

I also want `make ci` to run shellcheck, so a warning in a script fails
the build. The ten SC1010 warnings in `scripts/worktree.sh` show that
nothing checks the scripts today.

## Background

Checked on 2026-12-21, on branch `feature/0045-plan-grilling`:

- `kobo-plan` (`.agents/skills/kobo-plan/SKILL.md`) runs
  spec-workflow phases 1–3, finds the risks and runs a risk test for
  each. It never asks the user to defend the plan. Its boundary is
  `specs/` only
- `grill-with-docs` asks one question at a time, gives its own answer
  first, and writes glossary entries and ADRs as decisions are made.
  `critical-thinking` argues the single strongest point against a
  position until the user defends it with evidence or changes it. The
  `spec-planner` profile lists both as optional companions
- `shellcheck -S warning` on every tracked `.sh` file, with shellcheck
  0.12.0, finds 12 warnings:
  - `scripts/worktree.sh`: SC1010 on each of its 10 `herdr-app do`
    calls. shellcheck reads `do` as the keyword of a loop
  - `scripts/security-accept.sh` line 53: SC2337. Under `pipefail`,
    `grep -q` at the end of a pipe can exit before the first `grep`
    has written everything. The first `grep` then fails with SIGPIPE,
    and the pipe fails although the match was found
  - `infra/create-hosted-zone.sh` line 7: SC2034. `REGION` is never
    used, since Route 53 is global
- At the default severity, six files in `scripts/` also have notes,
  such as SC2086 and SC2329. They are not part of this change
- `kobo approve` refuses a Standard or Deep spec without a Risks
  section, and a risk whose note is missing
  (`internal/factory/approve.go`, `checkRisks`)
- The verifier gets the spec folder without `tasks.md` and `design.md`.
  The reviewer gets nothing from it (`internal/factory/verify.go`)
- `scripts/ci.sh` runs ten checks. `check_security` is skipped when
  `uv` is missing, except when `CI` is set. GitHub Actions sets `CI`
- The pull request build runs on `ubuntu-latest`, which is Ubuntu
  24.04 with shellcheck 0.9.0 (`notes/shellcheck-version.md`)
- kobo's VMs install only Go and templ (`openkata.yaml`, `toolchain`).
  They have no shellcheck

## Requirements

### Grilling in kobo-plan

1. A Quick spec gets no grilling
2. After the spec is written, and before the risks are found, the
   planner grills a Standard or Deep spec with `grill-with-docs`. It
   asks one question at a time and gives its own answer first, as that
   skill says
3. After `design.md` is written, and before `tasks.md`, the planner
   grills a Deep spec's design with `critical-thinking`. It goes on
   until the user has defended each point it raised or changed the
   design
4. What the grilling decides goes into `spec.md`, or into `design.md`
   for a Deep spec. The planner writes no glossary entry and no ADR:
   it still writes only under `specs/`
5. The planner records the grilling in `grilling.md` in the spec
   folder, as it goes. `## Spec` lists the questions on the spec, and
   a Deep spec's `## Design` lists the points raised against the
   design. Each list item gives the question or point, the answer, and
   what changed in the plan. A section with no item says `None.`
   Grilling the spec and grilling the design each end in the same way.
   A grilling ends when the planner has no open branch left, or when
   the user says to stop. When the user stops it, the last item says
   so and lists the branches still open
6. `kobo approve` checks `grilling.md` on a plan's first approval,
   while its spec is Draft. It refuses a Standard or Deep spec without
   the file, or whose `## Spec` section is missing or empty. It
   refuses a Deep spec whose `## Design` section is missing or empty.
   A Quick spec needs no `grilling.md`. Approving an Implementing
   spec again does not check it, so a work item approved before this
   change can still be approved again
7. The verifier does not get `grilling.md`, as it does not get
   `tasks.md` and `design.md`. The reviewer gets nothing from the spec
   folder, as before
8. `.agents/skills/kobo-plan/CHANGELOG.md` and the Plan step in
   `web/docs/architecture/kobo.md` say what the planner grills, by
   depth, and that `kobo approve` checks `grilling.md`

### shellcheck

9. Each `herdr-app do` call in `scripts/worktree.sh` quotes the `do`,
   as `herdr-app 'do'`. The arguments `herdr-app` gets do not change
10. `scripts/security-accept.sh` feeds the second `grep` from a process
    substitution instead of a pipe. It finds the same entries as before
11. `infra/create-hosted-zone.sh` no longer sets `REGION`
12. `scripts/ci.sh` has a check named `scripts`, which runs after
    `badges` and before `build`. It runs `shellcheck -S warning` on
    every `.sh` file that `git ls-files` lists, and fails on any
    warning or error
13. The `scripts` check runs the program that `SHELLCHECK` names, or
    `shellcheck` when it is not set. When that program is missing, the
    check prints that it was skipped and passes, unless `CI` is set.
    With `CI` set, a missing shellcheck fails the check
14. `web/docs/contributing/checks.md` describes the `scripts` check, and
    the list of checks at the top of `scripts/ci.sh` names it

## Out of Scope

- The shellcheck notes below warning, such as SC2086 or SC2329
- Installing shellcheck in kobo's VMs. Their `make ci` skips the
  check, and the pull request build runs it
- Changes to `grill-with-docs`, `critical-thinking` or the
  `spec-planner` profile
- A test of how well the planner grills. The skill has no evals

## Rejected Approaches

- **Letting `grill-with-docs` write the glossary and ADRs.** The
  planner's boundary is `specs/`, and a work item's docs are written
  by its tasks. The decisions go into the spec, and a task can turn
  them into docs
- **The grilling's record in `spec.md`.** The verifier checks the code
  against `spec.md`, and a list of questions and answers there reads
  like more requirements. Some answers name what was rejected. A file
  of its own keeps the spec a contract, as `design.md` and `tasks.md`
  do, and holds the Deep design's points too
- **Grilling the whole plan just before approval.** A change found
  then may undo the risk tests and the tasks. Grilling the spec comes
  before the risk tests, and grilling the design before the tasks
- **Checking at the default severity.** It would need edits to six
  more scripts for notes that point to no bug
- **Skipping the check whenever shellcheck is missing.** The pull
  request build would pass silently if its runner lost shellcheck

## Risks

- **shellcheck 0.9.0 in the pull request build**
  (`shellcheck-version.md`). The pull request build has shellcheck
  0.9.0, not 0.12.0. Once the fixes are in, 0.9.0 reports no warning
  that 0.12.0 does not. **Passed**. Before the fixes, 0.9.0 found 11
  of the 12 warnings 0.12.0 found, and nothing else. It lacks SC2337
- **Quoting `do`** (`quote-do.md`). `herdr-app 'do'` silences SC1010,
  and `herdr-app` gets the same arguments. **Passed**
- **The `grep` without a pipe** (`grep-pipe.md`). Feeding the second
  `grep` from a process substitution silences SC2337 and gives the
  same result as the pipe. **Passed**

## Acceptance Criteria

- `shellcheck -S warning $(git ls-files '*.sh')` passes
- `TestCI` in `scripts/scripts_test.go` covers the `scripts` check. It
  fails on a script with a warning. It is skipped when `SHELLCHECK`
  names a missing program, and fails then if `CI` is set. The tests
  that do not set `CI` clear it, so they pass in the pull request
  build too
- `make ci` passes, with `scripts` in its list of checks
- `kobo-plan`'s SKILL.md has a grilling step for Standard and Deep
  specs, and a design step that runs `critical-thinking` for Deep
  specs. It still writes only under `specs/`, and stays under 500
  lines

## Checked by Hand After the Merge

A VM has no Herdr and no shellcheck, so the verifier does not check
these:

- `scripts/worktree.sh` still opens a work item's space in Herdr, on
  the next `kobo new`
- The `scripts` check runs, and does not skip, in the pull request build
- The planner of the next Standard work item grills its spec
