# Changelog

## [Unreleased]

### Added

- Pinned-versions check that blocks the review. Its script lists each
  tool run by `npx` without an exact version, and each loose eval
  fixture dependency

### Changed

- Uses tessl's current commands, `tessl review run` and
  `tessl review fix`, in place of `tessl skill review`
- Records the final score with `make quality`, as a quality file for
  the skill version

## 1.0.0 — 2026-04-25

### Added

- Tessl quality pipeline: lint, review, optimize, re-lint, report
- Improvement principles (generalize, find patterns, explain why,
  keep lean)
- Gotchas for interactive prompts, markdown links, and version sync
