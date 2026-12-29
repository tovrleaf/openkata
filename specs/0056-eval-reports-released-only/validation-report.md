# Validation: Eval Reports: Show a Score Only for the Released Skill

## Requirements Check

### The report

- [x] R1: the runner writes `shipped_sha256` right after
  `content_sha256`. It is `measurements.ShippedHash` over
  `measurements.Shipped(skillPath, "")` of the working tree, and it is
  written also when a scenario did not finish: verified by
  `internal/evals/output.go:57-60,144-152`, `TestWriteJSONOutput` and
  `TestWriteJSONOutputUnfinished`
- [x] R2: `content_sha256` still decides whether a report is current.
  `EvalCurrent` is unchanged. `EvalContentHash` now calls `EvalCovers`,
  which holds the same condition as before: verified by
  `internal/measurements/evals.go:128,146-151`

### Which reports count

- [x] R3: a report counts only when `skill_version` is the version and
  `shipped_sha256` equals the hash in the security file that
  `measurements.SecurityFor` returns from the same skill folder:
  verified by `internal/evalresults/evalresults.go:71` and `shippedHash`
  in `cmd/generate-versions/bucket.go:95-104`
- [x] R4: a report without `shipped_sha256` never counts: verified by
  `TestForVersionShippedHash`, case "a report without the hash does not
  count"
- [x] R5: with no security file, `ForVersion` gets "" and returns nil:
  verified by `evalresults.go:51-53` and the case "with no security file
  no report counts"
- [x] R6: a newer report that does not count does not hide an older one
  that does: verified by the case "a newer report of unreleased text
  leaves the older one"
- [x] R7: the local index (`main.go:57-58`) and the live index
  (`bucket.go:78`) both use `shippedHash`, which reads no git tag:
  verified by `TestLocalIndexCountsOnlyReleasedReports` and
  `TestBucketIndexCountsOnlyReleasedReports`
- [x] R8: only the index code reads `shipped_sha256`. `kobo run` and
  `make ci` still read `content_sha256` through `EvalCurrent`: verified
  by reading `internal/factory/verify.go` and
  `internal/measurements/evals.go`

### The reports on main

- [x] R9/R10: all 33 reports under `skills/*/evals/results/` hold both
  `content_sha256` and `shipped_sha256`. The diff touches no report, so
  no task of this spec made the change: verified by a script over
  `/work/skills` and the file list of `/job/diff.patch`
- [x] R11: in a scratch copy, I computed each skill's scores on the real
  reports under the new rule (`ForVersion` with `shippedHash`) and under
  the old rule (`skill_version` alone). All 15 skills match, except
  `create-evals` 1.0.0, which loses only its Sonnet 5.5 score of 100

### Reports of a branch

- [x] R12: the verifier skips a changed path unless `EvalCovers` covers
  it, which means the installed files plus each scenario's `task.md`,
  `scenario.json`, `criteria.json` and `inputs/`. `exclude.FromInstall`
  excludes everything under `evals/`, so report, quality, token and
  security files do not pick a skill: verified by `verify.go:273`,
  `TestEvalCovers`, `TestVerifyEvalSkipsMeasurementFiles` and
  `TestVerifyEvalKeepsOneReport`. In the last test a changed `SKILL.md`
  still picks the skill
- [x] R13: `dropBranchReports` removes the eval model's reports that the
  branch added since base (`git diff --diff-filter=A`), except the
  newest. It runs before `commitPaths`, whose `git add` stages the
  removals in the same commit. A base report is never in the added
  list: verified by `verify.go:309-311,323-346` and
  `TestVerifyEvalKeepsOneReport`

### Older versions

- [x] R14: `Artifact.Versions` (`json:"versions,omitempty"`) maps each
  version to `Version{Models}`. The latest version stays in `models`.
  A version with no model is left out, and an empty map is not written:
  verified by `internal/versionindex/versionindex.go:34,41-45`,
  `TestVersionsRoundTrip` and `olderVersions` in `bucket.go:110-134`.
  On the real reports, the only older version is github-create-pr 1.1.0,
  with Sonnet 5.5 at 78 (scratch run above)
- [x] R15: older versions come from security files whose version is
  lower than the latest (`Compare(v, latest) >= 0` is skipped). In
  bucket mode, a version also needs a folder in the bucket. Neither mode
  reads tags: verified by `TestBucketIndexHoldsOlderVersions` and
  `TestLocalIndexHoldsOlderVersions`
- [x] R16: an older version's page gets only
  `benchmarkModels(older.Models, evalModel)`. `detailScores` then sets
  `Newest` from the first model, and quality, security and tokens stay
  empty. With no entry, the page gets no models and no row: verified by
  `cmd/openkata-web/handlers.go:597-601`, `templates/helpers.go:317-323`
  and `TestApplyIndexScoresOlderVersion`
- [x] R17: the list (from `Artifact.Models`) and the latest version's
  path through `applyIndexScores` are unchanged: verified by
  `handlers.go` and the latest-version case of
  `TestApplyIndexScoresOlderVersion`

### The model's name

- [x] R18: `ModelLabel` returns `TokenModelLabel(m.ID)` when the report
  has no label, and the label when it has one: verified by
  `templates/helpers.go:178-185` and `TestModelLabelFromID`

### Docs and changelog

- [x] R19 `reference/evals.md`: the field list has `shipped_sha256`.
  "From results to the site" gives the rule and says `kobo run` commits
  reports of unreleased text, which show only after a release with the
  same files. The paragraph about committing reports only for released
  files was rewritten
- [x] R19 `reference/scoring.md`: "One rule for every measurement" adds
  the shipped-files condition and says an older version's page shows
  only its effectiveness. The round 1 review finding is fixed: lines
  161 and 200-203 now agree, and the index table has a `versions` row
- [x] R19 `contributing/release-artifact.md`: step 5 and "Adding a
  measurement after the release" say a report counts only when it
  tested the released files, and must be run on them
- [x] R19 `contributing/checks.md`: the measurement check says
  `content_sha256` decides whether a report is current, and
  `shipped_sha256` whether the site shows it
- [x] R19 `reference/storage.md`: a report merged after a release shows
  only when it tested the released files
- [x] R19 `architecture/kobo.md`: the verify step says its reports do
  not show until the release, and that a change only to measurement
  files does not pick a skill
- [x] R19: no ADR under `docs/adr/` changed (diff file list)
- [x] R20: `.changes/0056-eval-reports-released-only.md` exists and
  describes the change

### Acceptance criteria

- [x] A new report holds `shipped_sha256`, also when a scenario did not
  finish (R1)
- [x] A changed skill with a newer report shows the released score, and
  tests cover the local and live index (R7)
- [x] A report without `shipped_sha256` does not show (R4)
- [x] A later report for a released version shows after a scenario
  changed: the case "a new model counts after a scenario changed"
- [x] With no security file, no report shows (R5)
- [x] All 33 reports hold both hashes (R9)
- [x] The index shows the same scores, except `create-evals` Sonnet 5.5
  (R11, scratch run)
- [x] A branch that changes only reports does not pick the skill, and a
  changed `SKILL.md` does (R12)
- [x] A second report removes the branch's earlier one, never one from
  the base (R13)
- [x] `versions.json` holds github-create-pr 1.1.0 with Sonnet 5.5 at
  78, and no other older version (R14, scratch run)
- [x] The github-create-pr 1.1.0 page shows 78 and Sonnet 5.5. The
  critical-thinking 1.0.0 page has no entry, so it shows no row and no
  models (R16)
- [x] The list and the latest version's pages are unchanged, apart from
  R11 and the model names (R17, R18)
- [x] A report without a label shows as "Sonnet 5.6" (R18)
- [x] The six doc pages say which reports count (R19)
- [x] The changelog fragment exists (R20)
- [x] `make ci` passes: `/job/ci.md` lists every check as ok. The tests
  of every changed package also pass when run again

### Commit messages

Each of the eight commit messages since `main` matches the code it
describes. That includes `1efd29e`, which fixes `scoring.md` and drops
a line in `released_test.go` that did nothing.

## Out of Scope Verified

- Confirmed: evals are not run against a released tag. The runner
  calls `Shipped(skillPath, "")` on the working tree only
- Confirmed: quality scores and token counts were not changed.
  `cmd/measure` and the quality and token readers are not in the diff
- Confirmed: the "new model" re-measurement was not built. No report or
  index file under `skills/` is in the diff
- Confirmed: no `model_label` is written into new reports.
  `JSONOutputConfig.ModelLabel` still comes from `cfg.ModelLabel`
- Confirmed: an older version gets no quality score, security or
  tokens. `versionindex.Version` holds only `Models`

## Issues Found

- None

## Beyond the Spec

- `cmd/generate-versions/main.go:59-63`: local mode now writes each
  skill's entry back to the index even when it has no models. The
  visible output does not change. Not checked. Suggest: accept
- `cmd/openkata-web/templates/skill_detail_test.go:33`: the expected tab
  text changed from `claude-sonnet-4.6` to `Sonnet 4.6`, which follows
  from R18. Suggest: accept
- Existing fixtures in `bucket_test.go` and `evalresults_test.go` gained
  `shipped_sha256` and security files, so they pass under the new rule.
  Suggest: accept
- `specs/0056-eval-reports-released-only/brief.md`, `grilling.md`,
  `notes/*.md`, and the round 1 `review-report.md` and
  `validation-report.md`: planning and factory files. Suggest: accept

Result: all 20 requirements and 16 acceptance criteria pass, and
`make ci` passed.
The round 1 review finding on `scoring.md` is fixed, and no issues remain.
