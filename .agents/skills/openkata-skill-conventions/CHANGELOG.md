# Changelog

## [Unreleased]

### Added

- Rule to pin every version a skill runs or ships, and who updates
  the pins

### Changed

- The quality gate names `tessl review run`, tessl's current review
  command
- The review score is recorded with `make quality`

### Fixed

- Use --workspace openkata flag on tessl import to prevent local/ prefix
- Name the files that tessl skill import sets up as they are now
  created, in the conventions, the changelog rule and the boundaries
- Say that RATIONALE.md is left out of installs and archives, and
  that the ignore file lists the changelog and the evals folder

## 1.0.0 — 2026-04-28

### Added

- Companion skill for OpenKata-specific conventions
- Tessl import step for tile.json generation
- CHANGELOG.md creation as a required step
- Symlink step for distributable skills (optional, user-prompted)
- Quality check handoff to review-skill
- Versioning and changelog conventions per ADR 0005 and 0006
