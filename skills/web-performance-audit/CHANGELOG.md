# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-07

### Added

- Workflow that measures a web app before reading its code, then
  reports speed problems ranked by those numbers
- Fixes only the problems the user approves, and measures each fix
  again
- Map of 31 common fixes, each with the evidence that shows it
  applies
- Scan script that lists leads with file, line and evidence, with
  no dependencies beyond Node.js. It reads pages and server-side
  templates, and skips tests and fixtures
- Script that runs Lighthouse 3 times and prints only the medians,
  the bytes by type, and the top savings with the requests behind
  them
- Scripts that time routes and check compression and caching
  headers
- Run files in `.web-performance-audit/runs/`, committed, so each audit
  compares with the last one
- Tools that run through `npx` are pinned to exact versions:
  Lighthouse 13.7.0, knip 6.53.0 and source-map-explorer 2.5.3
