# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.1.0] - 2026-11-27

### Added

- `release` commit type for the commit that releases an artifact
- `site` scope for `release`, for the commit that releases the site
- `!` in the header and a `BREAKING CHANGE:` footer mark a
  breaking change, also while the major version is 0
- `revert` commit type, for a commit that undoes an earlier one
- `version` in the frontmatter
- References to Conventional Commits and Semantic Versioning

### Changed

- Replace squash-merge guidance with a rule against
  squash-merging PRs
- The format names Conventional Commits 1.0.0 and links to it
- The scope is optional, and a given scope is not empty

## [1.0.0] - 2026-05-17

### Added

- Initial rule covering branch naming, commit message format,
  and Assisted-by trailer conventions
