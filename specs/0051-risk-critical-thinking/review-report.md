# Review

## Findings

None.

## Suggestions

- `profiles/spec-planner/spec-planner.md`: this profile is a
  distributable artifact, and it works with `spec-workflow`. That skill
  has no risk list and no risk tests, because those come from the local
  `kobo-plan` skill. Someone who installs the profile alone finds a
  companion note about things their workflow lacks. Consider a wording
  that `spec-workflow` users can follow, such as "to challenge the
  plan's assumptions and a Deep spec's design". The kobo-specific
  detail can stay in `kobo-plan` and `web/docs/architecture/kobo.md`
- `web/docs/architecture/kobo.md:49`: "It records all of it in
  `grilling.md`. `kobo approve` checks that file." can be read to mean
  that approve checks the new `## Risks` section too.
  `checkGrilling` in `internal/factory/approve.go` checks only
  `## Spec` and `## Design`, and `kobo-plan` step 3 says so. Either say
  that approve checks the spec and design sections, or add `## Risks`
  to `checkGrilling` if the record is meant to be enforced. Without
  that check, a planner can skip both risk challenges and approve still
  passes
- `.agents/skills/kobo-plan/SKILL.md:57`: step 3 says to grill "with
  the `grill-with-docs` skill" and then that "Grill" means every pass.
  The risk passes and the design pass use `critical-thinking`, not
  `grill-with-docs`, so the two sentences seem to disagree. Saying
  which skill each pass uses in that list would help
- `web/docs/architecture/kobo.md:400`: "a list that says `None.`." ends
  with two periods. "a list that says `None`" reads more cleanly

Docs-only change that adds two `critical-thinking` passes to planning;
no blocking findings, four suggestions.
