---
status: Implementing
depth: Quick
---

# Challenge the Risks and the Risk Tests with critical-thinking

## Story

As the maintainer, I want the planner to argue against its own risk
list and its own risk tests before I approve a plan. Today
`kobo-plan` uses the `critical-thinking` skill only in step 6, on a
Deep spec's design. A Standard spec never meets it, and neither do
the risk steps. A risk list that says `None.` and a risk test that
passed are the two places where the plan trusts itself most.

In spec 0038, a usage limit could not be reached, so its risk test
built one from the CLI's messages. That proved a friendly case of the
assumption, not the assumption.

## Background

- `kobo-plan` step 4 asks the user what the plan assumes that nobody
  has seen work. It lists each answer under `## Risks` in `spec.md`,
  or writes `None.`. Step 5 runs a risk test for each risk and writes
  its note under `notes/`
- Step 6 grills a Deep spec's `design.md` with `critical-thinking`
  and records it in `grilling.md` under `## Design`. Step 3 says
  "grill" means both passes
- `critical-thinking` picks the single strongest opposing point,
  holds it until the user gives new evidence, and repeats
- `kobo approve` checks `## Spec` in `grilling.md` for Standard and
  Deep specs, and `## Design` for Deep. It ignores other sections
  (`checkGrilling` in `internal/factory/approve.go`). It refuses a
  risk whose note is missing
- The distributable `spec-planner` profile lists `critical-thinking`
  as an optional companion, with no word on its use. Its last tag is
  `profiles/spec-planner/v1.0.0`
- The Kōbō page (`web/docs/architecture/kobo.md`) describes planning
  in "The path", the profile in "The profiles", and risk tests in
  "Risk tests"

## Requirements

### kobo-plan

1. Step 4: after the risk list is written, the planner challenges it
   with `critical-thinking`. It argues the strongest case that the
   plan assumes something the list does not name. This matters most
   when the list says `None.`. It goes on until the user has
   defended the list or added the risk. A risk added this way gets a
   risk test like any other
2. Step 5: after each risk test's result is written, the planner
   challenges it with `critical-thinking`. It asks whether the test
   proves the assumption, or only a friendly case of it, such as a
   limit built from messages rather than reached. When the challenge
   holds, the planner runs a stronger test. Or it writes what the
   test did not prove, in the risk's list item and in its note
3. Both challenges apply to Standard and Deep specs. A Quick spec has
   no Risks section and gets neither
4. The planner records both in `grilling.md` under a `## Risks`
   section: each point raised, the answer, and what changed in the
   plan. A section with no item says `None.` Step 3's description of
   `grilling.md` and of "grill" names the new section and passes
5. The skill's `CHANGELOG.md` gets an entry under `## [Unreleased]`

### spec-planner profile

6. `profiles/spec-planner/spec-planner.md` keeps `critical-thinking`
   optional, and says what it is for: challenging the risk list, each
   risk test and a Deep spec's design
7. The profile's `CHANGELOG.md` gets an entry under `## [Unreleased]`,
   under `### Changed`

### Docs

8. The Kōbō page says that the planner challenges the risk list and
   each risk test with `critical-thinking`. It says so in "The path"
   or in "Risk tests". "The profiles" gives the skill's use
9. A changelog fragment, `.changes/0051-risk-critical-thinking.md`,
   describes the change

## Out of Scope

- A new check in `kobo approve`. See Rejected Approaches
- Releasing the profile. The release commit and the tag
  `profiles/spec-planner/v1.1.0` come after the merge, by the release
  procedure
- Changes to the `critical-thinking` skill itself
- Grilling a Quick spec

## Rejected Approaches

- **`kobo approve` checks a `## Risks` section in `grilling.md`.** A
  planner that skips the challenge can write `None.` as easily as
  skip it, so the check would prove little. What the challenges
  change already lands in `spec.md` and in the notes, which `kobo
  approve` checks. The section is for a resumed session, and needs no
  code
- **Making `critical-thinking` a required companion of the profile.**
  The profile is distributable, and people use it without kobo. They
  would have to install a skill they may not use
- **Recording the challenges in `spec.md`.** The verifier reads
  `spec.md`, and the points would read as requirements. `grilling.md`
  already holds this kind of record

## Acceptance Criteria

- `.agents/skills/kobo-plan/SKILL.md` steps 3, 4 and 5 say what
  requirements 1 to 4 say, and the skill stays under 500 lines
- `profiles/spec-planner/spec-planner.md` and both changelogs say what
  requirements 5 to 7 say
- `web/docs/architecture/kobo.md` and the fragment say what
  requirements 8 and 9 say
- `kobo approve` code is unchanged
- The clear-writing check passes on the changed lines
- `make ci` passes
