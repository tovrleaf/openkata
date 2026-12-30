# Changelog

## [Unreleased]

### Changed

- Ends the spec pass when no item is `Open.`, or when the user stops it, in place of "no open branch left"
- Marks each item of `## Spec` in `grilling.md` as `User:`, `Assumed:` or `Open.`, and resumes from the open ones
- Says that `kobo approve` refuses an item marked `Open.`
- Challenges the risk list and each risk test of a Standard or Deep spec with `critical-thinking`, and records it in `grilling.md` under `## Risks`
- Says that `kobo number` pushes `specs-index`, not the work branch
- Says that the `kobo watch` pane follows the run, not the `kobo run` pane

### Added

- Lists the open decisions before the first question of the spec pass, and asks only what needs the user
- Shows its assumptions together, shows progress, and checks in once after 10 questions
- Grills a Standard or Deep spec with `grill-with-docs`, and a Deep spec's design with `critical-thinking`. A Quick spec gets no grilling
- Records the grilling in `grilling.md`, which `kobo approve` checks for a Standard or Deep spec
- Plans a work item from its brief with spec-workflow phases 1–3
- Reserves the spec number with `kobo number`
- Runs a risk test for each risk of a Standard or Deep spec
- Says that `kobo number` pushes as the GitHub App
- Ends with `kobo approve` once the user approves the plan
- Says that the `kobo run` pane follows the run, and what to tell the user when the result arrives
