# Validation: Show New Eval Reports for Released Skills

Judged against `specs/0034-show-new-eval-reports/spec.md` only, from
`git diff main...HEAD` and the code on the branch. Unrelated work on
the branch (`cmd/openkata-web/`, `web/static/`, specs 0035 to 0037)
was not judged.

`go test ./cmd/generate-versions/... ./internal/evalresults/...`
passes. `go vet` on both packages is clean and `gofmt -l` lists no
files.

## Requirements Check

### Reports

- [x] The site reads a skill's reports from the published files and
  from `skills/<name>/evals/results/` on `main`. Verified by
  `cmd/generate-versions/bucket.go:79-83`, which appends
  `readReportFiles(reportsDir/skills/<name>)` to the bucket reports.
  Both workflows pass `-reports .` from a checkout of `main`
  (`.github/workflows/publish.yaml:77-91`,
  `.github/workflows/rebuild-versions.yaml:25-39`)
- [x] The rules of `evalresults.ForVersion` are unchanged.
  `internal/evalresults/evalresults.go` is not in the diff. The
  combined files go through `ForVersion(files, latest)`
  (`bucket.go:83`). A report for another version is left out, as the
  `m4` case of `TestBuildIndexFromBucketReadsReportsFromMain` shows
  (`cmd/generate-versions/bucket_test.go`)
- [x] When both places have a report for a model, the newer one
  counts. `ForVersion` takes the file name that sorts last across
  both sets (`evalresults.go:46-59`, `Newest` at :93-110). Tested both
  ways: main newer (`m1` = 95 in
  `TestBuildIndexFromBucketReadsReportsFromMain`) and bucket newer
  (`TestBuildIndexFromBucketKeepsNewerBucketReport`)
- [x] Local mode and the bucket build give the same models when
  `main` and the bucket agree. Both now call `readReportFiles` and
  `ForVersion` (`cmd/generate-versions/main.go:53`,
  `bucket.go:81-83`). Verified by `TestLocalAndBucketAgree`

### Rebuilding

- [x] Merging a change to `skills/*/evals/results/` into `main`
  rebuilds `versions.json` with no tag. Verified by the `push` trigger
  with `branches: [main]` and `paths: skills/*/evals/results/**`
  (`rebuild-versions.yaml:5-9`). The job runs only `generate-versions`
  and creates no tag. The CI role's trust policy allows
  `refs/heads/main` (`infra/iam-ci-trust-policy.json`), so the job can
  assume the role. A real run cannot be verified before merge
- [x] A merge that changes no report does not rebuild it. The `paths`
  filter limits the push trigger (`rebuild-versions.yaml:8-9`). The
  other trigger, `workflow_dispatch` (:10), runs only when someone
  starts it by hand
- [x] Publishing a tag reads the reports on `main`, and publishing one
  skill keeps another skill's later report. The index job checks out
  `ref: main` (`publish.yaml:77-79`) and runs with `-reports .` (:91).
  Its own skill's reports still come from the uploaded tag tree as
  well, which the first Reports requirement asks for
- [x] Two rebuilds never run at the same time, and an older index
  cannot replace a newer one. Both jobs use the concurrency group
  `versions-index` with `cancel-in-progress: false`
  (`publish.yaml:73-75`, `rebuild-versions.yaml:21-23`). Concurrency
  groups are repository-wide, so they apply across the two workflows.
  GitHub runs one job of a group at a time. It keeps at most one job
  pending, and it cancels an older pending job when a newer one
  queues. A running job is never cancelled. Each job reads its state
  when it runs: it checks out the tip of `main` (`ref: main`, not a
  fixed SHA) and then lists the bucket. So the job that runs later
  always reads state that is at least as new. A pending publish index
  job that is cancelled loses nothing. It queues only after its
  upload has finished (`needs: publish`, `publish.yaml:71`), so the
  newer job that replaces it reads that upload. `deploy.yaml` does not
  write `versions.json`, and the site reads it from the bucket on each
  request (`cmd/openkata-web/handlers.go:272-299`)

### Docs

- [x] `web/docs/contributing/release-artifact.md` says a report for
  the current version can be added after the release, and when it
  shows. See step 5's new note and the new section "Adding a report
  after the release", which says it shows when the rebuild workflow
  has finished
- [x] `web/docs/reference/evals.md` says the same, with a link to
  that section. `web/docs/reference/storage.md` was also updated. The
  removed text about a workflow that re-pushes tags described a
  workflow that does not exist on `main`: `.github/workflows/` on
  `main` holds only `build.yaml`, `deploy.yaml` and `publish.yaml`

### Results

- [ ] After this spec is merged, the Sonnet 5.5 reports from spec
  0033 show for all 14 skills. Cannot be verified before merge, and
  the merge itself does not cause it. The data is right: all 14
  `skills/*/evals/results/claude-sonnet-5-5/` newest reports have a
  `skill_version` equal to the skill's newest local tag. But the diff
  changes no file under `skills/*/evals/results/`, so merging it does
  not start `rebuild-versions.yaml`. The reports show only after a
  manual `workflow_dispatch` run of that workflow, the next tag
  publish, or the next report merge. The diff documents no such step

## Verification

- [x] A report committed on `main` after a skill's tag puts that
  model in the rebuilt index. Covered by the `m3` and `beta` cases of
  `TestBuildIndexFromBucketReadsReportsFromMain`
- [x] A report on `main` with another `skill_version` does not show.
  Covered by the `m4` case of the same test
- [x] Publishing one skill's tag keeps another skill's report that is
  on `main` but not in that tag. Covered in code by the index job's
  `main` checkout (`publish.yaml:77-91`) and by the `beta` case of
  the test. A real publish run cannot be verified before merge
- [ ] A merge that changes only a report rebuilds `versions.json`,
  and no tag is created. The workflow is configured for this
  (`rebuild-versions.yaml:5-9`, :38-39) but cannot be verified before
  merge
- [x] `go test ./cmd/generate-versions/... ./internal/evalresults/...`
  passes

## Out of Scope Verified

- Confirmed: no work on reports for versions older than the current
  one. `ForVersion` still drops them
- Confirmed: the publish job's upload and what a tag contains are
  unchanged (`publish.yaml:52-63`). Only the index step moved into a
  new job
- Confirmed: no report files were removed. The diff touches no file
  under `skills/*/evals/results/`
- Confirmed: nothing is added to the bucket besides `versions.json`,
  and the deploy workflow is not involved, as the Decisions ask

## Issues Found

- The Results requirement is not met by the merge alone. This branch
  changes no report, so merging it does not start
  `rebuild-versions.yaml` (`.github/workflows/rebuild-versions.yaml:5-10`).
  Until someone runs it by hand, publishes a tag or merges a report,
  the live index stays as it is. After the merge, someone must start
  the workflow, for example with `gh workflow run rebuild-versions.yaml`.
  Neither the docs nor the changelog fragment mention this step
- Minor: when a bucket report cannot be downloaded,
  `readEvalReports` skips it, and an older report of that model on
  `main` can then count (`cmd/generate-versions/bucket.go:117-119`,
  :135-139). This is documented in the code. It departs a little
  from "per model, the newest report counts", but the older report
  still has to be for the current version
- Note: a report removed from `main` still counts if the released
  version in the bucket has it, because both sets are read
  (`bucket.go:79-83`). Removing old reports is out of scope, so this
  is not a failure
- Note: a publish run can end as cancelled when its pending index job
  is replaced by a newer one (`publish.yaml:65-75`). This is expected
  and documented in `web/docs/contributing/release-artifact.md`
