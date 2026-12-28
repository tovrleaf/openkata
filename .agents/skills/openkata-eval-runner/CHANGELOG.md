# Changelog

## [Unreleased]

### Added

- Steps for moving the evals to a new model: the agent model first,
  with the old judge, and the judge later on its own

### Changed

- Polishes a passing skill with `tessl review fix`, which replaces
  `tessl skill review --optimize`
- Runs evals with `make eval-local` and `kobo eval`, which replace
  `bin/openkata-eval`
- The gotchas describe microsandbox VMs and the `domains` key. They
  no longer mention Docker or the `sandbox` key

### Removed

- `scripts/eval-start.sh`. The skill runs `make eval-local` itself

## 1.0.0 — 2026-05-25

### Added

- Initial release of eval-runner skill
- Workflow: generate scenarios, run evals, report, fix and retry
