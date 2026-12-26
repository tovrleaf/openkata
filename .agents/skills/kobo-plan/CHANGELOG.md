# Changelog

## [Unreleased]

### Changed

- Challenges the risk list and each risk test of a Standard or Deep spec with `critical-thinking`, and records it in `grilling.md` under `## Risks`
- Says that `kobo number` pushes `specs-index`, not the work branch
- Says that the `kobo watch` pane follows the run, not the `kobo run` pane

### Added

- Grills a Standard or Deep spec with `grill-with-docs`, and a Deep spec's design with `critical-thinking`. A Quick spec gets no grilling
- Records the grilling in `grilling.md`, which `kobo approve` checks for a Standard or Deep spec
- Plans a work item from its brief with spec-workflow phases 1–3
- Reserves the spec number with `kobo number`
- Runs a risk test for each risk of a Standard or Deep spec
- Says that `kobo number` pushes as the GitHub App
- Ends with `kobo approve` once the user approves the plan
- Says that the `kobo run` pane follows the run, and what to tell the user when the result arrives
