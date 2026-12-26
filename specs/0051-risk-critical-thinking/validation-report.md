# Validation: Challenge the Risks and the Risk Tests with critical-thinking

## Requirements Check

- [x] 1. Step 4 challenges the written risk list with
  `critical-thinking`. It argues the strongest case for an unnamed
  assumption, stresses a `None.` list, goes on until the user defends
  the list or adds the risk, and gives an added risk a risk test:
  verified by `.agents/skills/kobo-plan/SKILL.md:121-127`
- [x] 2. Step 5 challenges each written result. It asks proof against
  friendly case, uses the spec 0038 example, and then runs a stronger
  test or writes what was not proved in the list item and the note:
  verified by `.agents/skills/kobo-plan/SKILL.md:145-152`
- [x] 3. Both challenges apply only to Standard and Deep specs, not
  Quick: verified by `.agents/skills/kobo-plan/SKILL.md:126-127` and
  `:151-152` ("Only a Standard or Deep spec has ..."), and step 3
  skips Quick specs (`:52`)
- [x] 4. Challenges are recorded in `grilling.md` under `## Risks`, one
  item per point with its answer and what changed, and `None.` when
  empty. Step 3 names the new section and the passes: verified by
  `.agents/skills/kobo-plan/SKILL.md:56-58` ("Grill" means every
  pass, steps 4 and 5 named), `:67-72` (`## Risks` description and
  the `None.` rule), and the `## Risks` example in the template
  (`:82-85`)
- [x] 5. The skill's `CHANGELOG.md` has an entry under
  `## [Unreleased]`: verified by `.agents/skills/kobo-plan/CHANGELOG.md`
  (under `### Changed`)
- [x] 6. The profile keeps `critical-thinking` optional and says what it
  is for (risk list, each risk test, Deep spec's design): verified by
  `profiles/spec-planner/spec-planner.md:28-29`
- [x] 7. The profile's `CHANGELOG.md` has an entry under
  `## [Unreleased]`, `### Changed`: verified by
  `profiles/spec-planner/CHANGELOG.md:10-14`
- [x] 8. The Kōbō page says the planner challenges the risk list and
  each risk test with `critical-thinking`, in both "The path"
  (`web/docs/architecture/kobo.md:48-50`) and "Risk tests" (`:399-402`).
  "The profiles" gives the skill's use (`:342-343`)
- [x] 9. Fragment `.changes/0051-risk-critical-thinking.md` exists and
  describes the change, in the same format as the other fragments
- [x] Acceptance: SKILL.md stays under 500 lines: `wc -l` gives 213
- [x] Acceptance: `kobo approve` code is unchanged: the diff touches no
  file under `internal/` or `cmd/`
- [x] Acceptance: the clear-writing check passes: `/job/ci.md` reports
  `writing ok` and `messages ok`
- [x] Acceptance: `make ci` passes: `/job/ci.md` reports every check ok

## Out of Scope Verified

- Confirmed: no new check in `kobo approve`. `internal/factory/` is
  not in the diff
- Confirmed: the profile was not released. Its CHANGELOG has no
  `[1.1.0]` section, and the commit log has no release commit
- Confirmed: the `critical-thinking` skill was not changed. No file
  under `skills/critical-thinking/` is in the diff
- Confirmed: Quick specs are not grilled. Step 3 still skips them,
  and both new passes say they apply only to Standard and Deep specs

## Issues Found

- None

Commit messages checked against the code: `220b429` (kobo-plan steps
3, 4 and 5, and the changelog) and `3fa5ced` (profile, profile
changelog, Kōbō page, fragment) both match the diff.

## Beyond the Spec

- `specs/0051-risk-critical-thinking/brief.md` and `spec.md`, added
  by the plan's approval commit `277e43c`: planning artifacts, not
  checked. Suggest: accept

All 9 requirements and every acceptance criterion pass, and no
out-of-scope item was built.
make ci passed. No issues were found, and the only extra changes are planning artifacts.
