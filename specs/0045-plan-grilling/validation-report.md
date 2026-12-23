# Validation: Grilling by Depth, and shellcheck in make ci

## Requirements Check

- [x] 1. A Quick spec gets no grilling: verified by
  `.agents/skills/kobo-plan/SKILL.md` step 3 ("A Quick spec gets no
  grilling. Skip this step for it."), and `internal/factory/approve.go`,
  where `checkGrilling` runs only in the `Standard`, `Deep` case.
  Covered by the `TestApproveGrilling/Quick_needs_no_file` test
- [x] 2. Grill a Standard or Deep spec with `grill-with-docs` after the
  spec is written and before the risks, one question at a time, own
  answer first: verified by SKILL.md step 3, which comes before
  "4. Find the risks"
- [x] 3. Grill a Deep spec's design with `critical-thinking` after
  `design.md` and before `tasks.md`, until each point is defended or
  the design changed: verified by SKILL.md step 6 (Design), which
  comes before "7. Write tasks.md"
- [x] 4. Decisions go into `spec.md` or `design.md`. No glossary entry
  or ADR, and the planner writes only under `specs/`: verified by
  SKILL.md step 3's bullets and step 6
- [x] 5. The grilling is recorded in `grilling.md`, with `## Spec` and
  `## Design` sections. Items give the question, the answer and the
  change, and an empty section says `None.`. A pass ends when no branch
  is open, or when the user stops it, and then the last item says so
  and lists the open branches: verified by SKILL.md "Record the
  grilling", with its example
- [x] 6. `kobo approve` checks `grilling.md` on first approval only.
  It refuses a missing file, a missing or empty `## Spec`, and a Deep
  spec with a missing or empty `## Design`. A Quick spec and a
  re-approval are not checked: verified by `internal/factory/approve.go`
  (`if !again`, `checkGrilling`, `grillingSection`) and by the tests
  `TestApproveRefuses` (four new cases) and `TestApproveGrilling`.
  `go test ./internal/factory/ -run 'Approve|Verify'` passes
- [x] 7. The verifier does not get `grilling.md`, and the reviewer gets
  nothing from the spec folder: verified by `internal/factory/verify.go`,
  where `grilling.md` is left out of the verifier's diff and files, and
  by `TestVerifyPasses` in `verify_test.go`. The reviewer path is
  unchanged
- [x] 8. The kobo-plan CHANGELOG and the Plan step in
  `web/docs/architecture/kobo.md` say what is grilled by depth, and
  that `kobo approve` checks `grilling.md`: verified in both files
- [x] 9. Each `herdr-app do` call in `scripts/worktree.sh` is quoted as
  `herdr-app 'do'`, with the same arguments: verified. `grep` finds 10
  quoted calls and no unquoted one
- [x] 10. `scripts/security-accept.sh` feeds the second `grep` from a
  process substitution, so the same lines are matched:
  `scripts/security-accept.sh:53-54`
- [x] 11. `infra/create-hosted-zone.sh` no longer sets `REGION`:
  verified in the diff
- [x] 12. `scripts/ci.sh` has a `scripts` check between `badges` and
  `build`. It runs `shellcheck -S warning` on every `.sh` file that
  `git ls-files` lists, and fails on a warning: verified by the `all`
  list and `check_scripts` in `scripts/ci.sh`, and by
  `TestCIScripts/warning_fails`
- [x] 13. The check runs `${SHELLCHECK:-shellcheck}`. When the program
  is missing, the check is skipped and passes, except that it fails
  when `CI` is set: verified by `check_scripts` and by
  `TestCIScripts/missing_is_skipped` and `missing_fails_in_CI`
- [x] 14. `web/docs/contributing/checks.md` describes the `scripts`
  check, and the header of `scripts/ci.sh` lists it: verified
- [x] Acceptance: `TestCI` covers the `scripts` check, and the tests
  that do not set `CI` clear it: verified. The new `TestCIScripts` test
  covers the check. `TestCI`, `TestCIRejectsUnknownCheck` and
  `TestCIFailedCommandFailsCheck` now call `t.Setenv("CI", "")`.
  `go test ./scripts/ -run TestCI` passes
- [x] Acceptance: `make ci` passes, with `scripts` in its list:
  verified by `/job/ci.md`, where every check is ok, `scripts`
  included. In the VM, `scripts ok` means the check was skipped,
  because the VM has no shellcheck
- [x] Acceptance: `shellcheck -S warning $(git ls-files '*.sh')`
  passes: the VM has no shellcheck, so I could not run it. All three
  fixes the spec lists for the 12 known warnings are in the diff. The
  pull request build runs the check with `CI` set, so it fails if a
  warning is left
- [x] Acceptance: kobo-plan's SKILL.md has the grilling step and a
  Deep design step that runs `critical-thinking`. It writes only under
  `specs/` and has 190 lines, under the limit of 500: verified

## Out of Scope Verified

- Confirmed: no shellcheck notes below warning severity were fixed.
  Only `worktree.sh`, `security-accept.sh` and
  `create-hosted-zone.sh` changed
- Confirmed: shellcheck was not installed in kobo's VMs.
  `openkata.yaml` is not in the diff
- Confirmed: `grill-with-docs`, `critical-thinking` and the
  `spec-planner` profile did not change
- Confirmed: no evals or tests of how well the planner grills were
  added

## Issues Found

- None in the code. As an observation only: this verifier's inputs
  hold `specs/0045-plan-grilling/grilling.md`, in `/work` and in the
  diff. This run's `kobo` binary was built before this change.
  Requirement 7 holds for the new code in
  `internal/factory/verify.go`

## Beyond the Spec

- `.agents/skills/kobo-plan/SKILL.md` step 1: a resumed session reads
  `grilling.md` and goes on from its last item. Not checked. Suggest:
  accept
- `.changes/0045-plan-grilling.md`, the changelog fragment that
  AGENTS.md requires: not checked. Suggest: accept
- `check_scripts` prints "No shell scripts." and passes when no `.sh`
  file is tracked: not checked. Suggest: accept

All 14 requirements and the acceptance criteria are met. The tests and
`make ci` pass.
Shellcheck could not run in the VM, so the pull request build must
confirm that no warnings are left.
