# Changelog

## [Unreleased]

### Changed

- Polishes a passing skill with `tessl review fix`, which replaces
  `tessl skill review --optimize`
- Runs evals with `make eval-local` and `kobo eval`, which replace
  `bin/openkata-eval`

### Removed

- `scripts/eval-start.sh`. The skill runs `make eval-local` itself

## 1.0.0 — 2026-05-25

### Added

- Initial release of eval-runner skill
- Workflow: generate scenarios, run evals, report, fix and retry
