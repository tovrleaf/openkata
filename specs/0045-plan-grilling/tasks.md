# Tasks: Grilling by Depth, and shellcheck in make ci

Task 1 fixes the shellcheck warnings, so that task 2 can add the
`scripts` check without failing `make ci`. Task 3 changes the planning
skill, and task 5 makes `kobo approve` check its record. Both can run
beside tasks 1 and 2. Task 4 adds the changelog fragment last.

## Tasks

### 1. Fix the shellcheck warnings
- **Status**: Done
- **Goal**: `shellcheck -S warning` passes on every tracked `.sh` file
- **Boundary**: `scripts/worktree.sh`, `scripts/security-accept.sh`,
  `infra/create-hosted-zone.sh`
- **Key files**: `specs/0045-plan-grilling/notes/quote-do.md`,
  `specs/0045-plan-grilling/notes/grep-pipe.md`
- **Depends**: None
- **Done when**:
  - Each of the 10 `herdr-app do` calls in `scripts/worktree.sh` is
    `herdr-app 'do'`, and nothing else in the file changes
  - `scripts/security-accept.sh` uses the process substitution in
    `notes/grep-pipe.md` in place of the pipe
  - `infra/create-hosted-zone.sh` no longer has the `REGION` line
  - No line is over 80 characters
- **Verify**: `go test ./scripts/...`, and
  `shellcheck -S warning $(git ls-files '*.sh')` where shellcheck is
  installed

### 2. The `scripts` check in make ci
- **Status**: Done
- **Goal**: `make ci` fails on a shellcheck warning in any tracked
  `.sh` file
- **Boundary**: `scripts/ci.sh`, `scripts/scripts_test.go`,
  `web/docs/contributing/checks.md`
- **Key files**: `specs/0045-plan-grilling/spec.md` (requirements
  12–14), `scripts/ci.sh` (`check_security`)
- **Depends**: 1
- **Done when**:
  - `all` in `scripts/ci.sh` lists `scripts` between `badges` and
    `build`, and the comment at the top of the script names it
  - `check_scripts` runs `"${SHELLCHECK:-shellcheck}" -S warning` on the
    files `git ls-files -z '*.sh'` lists, and passes when there are
    none
  - When that program is not found, `check_scripts` prints
    `Skipped: shellcheck is not installed. The pull request build runs
    it.` and passes, unless `CI` is set. With `CI` set it fails
  - `TestCI`, or a test beside it, covers three cases. A fake
    `SHELLCHECK` that exits 1 fails `scripts`. A missing `SHELLCHECK` is
    skipped. A missing `SHELLCHECK` with `CI=true` fails. Each test
    that runs `ci.sh` sets `CI` itself, empty unless the case needs
    it, so the tests pass in the pull request build
  - `web/docs/contributing/checks.md` has a `### scripts` section after
    `### badges`, in the form of the others. It says what the check
    looks at, when it is skipped, what it runs and how to fix a
    warning
- **Verify**: `go test ./scripts/...`, then `make ci`

### 3. Grilling in kobo-plan
- **Status**: Done
- **Goal**: The planner grills a Standard or Deep spec, and a Deep
  spec's design, before the plan is approved
- **Boundary**: `.agents/skills/kobo-plan/SKILL.md`,
  `.agents/skills/kobo-plan/CHANGELOG.md`,
  `web/docs/architecture/kobo.md` (the Plan step)
- **Key files**: `specs/0045-plan-grilling/spec.md` (requirements
  1–8), `specs/0045-plan-grilling/grilling.md` (an example),
  `skills/grill-with-docs/SKILL.md`,
  `skills/critical-thinking/SKILL.md`
- **Depends**: None
- **Done when**:
  - SKILL.md has a step after Specify and before the risks. It grills
    a Standard or Deep spec with `grill-with-docs`, and says that a
    Quick spec gets no grilling
  - The Design step says that the planner then grills `design.md` with
    `critical-thinking` before writing `tasks.md`
  - SKILL.md uses "grill" for both passes, and says that only a Deep
    spec has a design to grill
  - SKILL.md says the grilling's decisions go into `spec.md` or
    `design.md`, and that the planner writes no glossary entry and no
    ADR. The Boundaries section still names only `specs/`
  - SKILL.md says how to record the grilling in `grilling.md`, as
    requirement 5 says, with a short example. It says when the
    grilling ends, and what to record when the user stops it. It says
    that `kobo approve` refuses a Standard or Deep spec without the
    file
  - Step 1 says that a resumed session reads `grilling.md`, and goes
    on from the last item it holds
  - The steps are numbered in order, and the text that names a step
    by its number still names the right one
  - CHANGELOG.md has an entry under `[Unreleased]` for the grilling
  - The Plan step in `web/docs/architecture/kobo.md` says the planner
    grills Standard and Deep specs, and grills a Deep spec's design.
    It says the planner records both in `grilling.md`, and that
    `kobo approve` checks that file
  - SKILL.md is under 500 lines
- **Verify**: `make ci ONLY=writing`, and
  `wc -l .agents/skills/kobo-plan/SKILL.md`

### 4. The changelog fragment
- **Status**: Done
- **Goal**: The release notes say that `make ci` runs shellcheck and
  that the planner grills specs by depth
- **Boundary**: `.changes/0045-plan-grilling.md` (new)
- **Key files**: `web/docs/contributing/conventions.md` (Changelog
  fragments)
- **Depends**: 2, 3, 5
- **Done when**: The fragment has a `### Changed` list with two
  entries. One is for the `scripts` check. The other is for the grilling
  and its check by `kobo approve`. The fragments check passes
- **Verify**: `make ci ONLY=fragments,writing`

### 5. kobo approve checks grilling.md
- **Status**: Done
- **Goal**: `kobo approve` refuses a Standard or Deep plan whose
  grilling was not recorded, and the verifier does not get the record
- **Boundary**: `internal/factory/approve.go` and its test,
  `internal/factory/verify.go` and its test
- **Key files**: `specs/0045-plan-grilling/spec.md` (requirements
  5–7), `specs/0045-plan-grilling/grilling.md` (an example),
  `internal/factory/approve.go` (`checkRisks`)
- **Depends**: None
- **Done when**:
  - A `checkGrilling` beside `checkRisks` reads `grilling.md` in the
    spec folder. For a Standard or Deep spec it reports a missing
    file. It also reports a `## Spec` section that is missing, or that
    has no list item and no `None.`. For a Deep spec it reports the
    same of `## Design`. Each problem says what to write
  - A Quick spec is not checked, and neither is an Implementing spec
    that is approved again
  - The fixtures of the existing approve tests that use a Standard or
    Deep spec gain a `grilling.md`, so they pass as before
  - Tests cover these cases:
    - a Standard spec with a good `grilling.md` passes
    - a missing file, a missing `## Spec` and an empty `## Spec` each
      fail
    - a `## Spec` that says `None.` passes
    - a Deep spec without `## Design` fails
    - a Quick spec without the file passes
    - an Implementing Standard spec without the file is approved again
  - The verifier's files and diff leave out `grilling.md`, as they
    leave out `tasks.md` and `design.md`, and a test shows it
- **Verify**: `go test ./internal/factory/...`

## Progress Log

- 2026-12-23, task 1: fix(scripts): fix the shellcheck warnings

- 2026-12-23, task 3: docs(kobo-plan): grill Standard and Deep specs before approval

- 2026-12-23, task 2: feat(ci): add the scripts check to make ci

- 2026-12-23, task 5: feat(kobo): check grilling.md in kobo approve

- 2026-12-23, task 4: docs(changelog): add the fragment for plan grilling
