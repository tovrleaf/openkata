# Validation: Show New Eval Reports for Released Skills

Checked the working tree of `feature/show-new-eval-reports`, including
uncommitted changes, against `spec.md` alone. Changes under
`cmd/openkata-web/`, `web/static/` (css, js, img) and specs 0035–0037
belong to other work and were not judged.

`go test ./cmd/generate-versions/... ./internal/evalresults/...` passes.
`go vet` is clean and `gofmt -l` lists no files.

## Requirements Check

### Reports

- [x] For each skill's current version, the site reads reports from
  both the published files and `skills/<name>/evals/results/` on
  `main`. `buildIndexFromBucket` reads the bucket reports
  (`cmd/generate-versions/bucket.go:79`). When `reportsDir` is set, it
  adds the reports from the checkout (`bucket.go:80-82`). Both
  workflows check out `main` (`.github/workflows/publish.yaml:77-79`,
  `.github/workflows/rebuild-versions.yaml:25-27`) and pass
  `-reports .` (`publish.yaml:91`, `rebuild-versions.yaml:39`). The
  flag is wired in `cmd/generate-versions/main.go:25,167`
- [x] The rules of `evalresults.ForVersion` are unchanged.
  `internal/evalresults/` has no diff against `main`. The combined list
  goes through `evalresults.ForVersion(files, latest)`
  (`bucket.go:83`), and the version still comes from the bucket's
  newest folder (`bucket.go:58-59`). Test:
  `TestBuildIndexFromBucketReadsReportsFromMain` (m4 for 1.9.0 is left
  out)
- [x] When both places have a report for a model, the newer one
  counts. `ForVersion` picks the file name that sorts last across both
  sets (`internal/evalresults/evalresults.go:46-59`). The tests
  `TestBuildIndexFromBucketReadsReportsFromMain` (main newer) and
  `TestBuildIndexFromBucketKeepsNewerBucketReport` (bucket newer)
  cover both orders. See issue 3 for one edge case
- [x] Local mode and the bucket build give the same models when `main`
  and the bucket agree. Both now use `readReportFiles` and
  `ForVersion` (`main.go:53`, `bucket.go:81-83`). Test:
  `TestLocalAndBucketAgree`

### Rebuilding

- [x] Merging a change to `skills/*/evals/results/` into `main`
  rebuilds `versions.json` with no tag and no new release. The new
  workflow runs on a push to `main` with the path filter
  `skills/*/evals/results/**` (`rebuild-versions.yaml:5-9`) and creates
  no tag. The deploy workflow also runs on that push. It makes a
  release only when `cmd`, `internal`, `web`, `go.mod` or `go.sum`
  change (`internal/changelog/git.go:38`), so a report-only merge gets
  no release tag. The OIDC trust policy allows
  `ref:refs/heads/main` (`infra/iam-ci-trust-policy.json`), so the
  role can be assumed from this push
- [x] A merge that changes no report does not rebuild it. The `paths`
  filter (`rebuild-versions.yaml:8-9`) stops other pushes. Tag
  publishes still rebuild through `publish.yaml`, as before
- [x] Publishing a tag reads the reports on `main`, not those in the
  tag's tree. The `index` job checks out `ref: main`
  (`publish.yaml:77-79`), separate from the `publish` job that uploads
  the tag's tree. Another skill's report on `main` is therefore read
  (`bucket.go:80-82`; test: skill `beta` in
  `TestBuildIndexFromBucketReadsReportsFromMain`)
- [x] Two rebuilds never run at the same time, so an older index cannot
  replace a newer one. Both index jobs use the job-level concurrency
  group `versions-index` with `cancel-in-progress: false`
  (`publish.yaml:73-75`, `rebuild-versions.yaml:21-23`). Concurrency
  groups apply across workflows in a repository, so at most one index
  job runs at a time.

  Pending-run replacement: GitHub keeps at most one running and one
  pending job per group, and a newly queued job cancels the pending
  one. The cancelled job is never older than the one that replaces it.
  Neither job snapshots inputs when it is queued. Each one reads the
  bucket and checks out the tip of `main` when it runs. The `index`
  job of `publish.yaml` runs only after its upload (`needs: publish`,
  `publish.yaml:71`). So the replacing job sees every upload and every
  commit the cancelled one would have seen. Jobs run one after another,
  so a later upload is always built from a later state than an earlier
  one. An older index cannot replace a newer one. The behaviour is
  described in the comment at `publish.yaml:65-69` and in
  `web/docs/reference/storage.md`

### Docs

- [x] `web/docs/contributing/release-artifact.md` says that a report
  can be added after the release, and when it shows: step 5 note
  (lines 74-76), the publish paragraph (lines 135-138), and the new
  section "Adding a report after the release" (lines 196-209). The
  section says that the report shows when the workflow finishes and
  only if its `skill_version` is the current version
- [x] `web/docs/reference/evals.md` says the same (lines 276-288) and
  links to that section. `web/docs/reference/storage.md` is updated
  too (lines 76-83, 98-101, 113-116)

### Results

- [ ] After this spec is merged, the Sonnet 5.5 reports from spec 0033
  show for all 14 skills. CANNOT BE VERIFIED BEFORE MERGE, and AT RISK
  (issue 1). The code side holds: all 14 `claude-sonnet-5-5` reports
  on `main` have a `skill_version` equal to the skill's newest
  `skills/<name>/v*` tag. The local index (`web/static/versions.json`)
  holds `claude-sonnet-5-5` for 14 skills. But merging this branch
  changes no file under `skills/*/evals/results/`, so it does not start
  `rebuild-versions.yaml`. The live index stays as it is until the
  workflow is started by hand, a report is merged or a tag is
  published

## Verification

- [x] With a report committed on `main` after a skill's tag, the
  rebuilt `versions.json` holds that model:
  `TestBuildIndexFromBucketReadsReportsFromMain` (m3 for alpha, m1 for
  beta)
- [x] A report on `main` whose `skill_version` is not the current
  version does not show: the same test, m4
- [x] Publishing one skill's tag keeps another skill's report that is
  on `main` but not in that tag. The `index` job checks out `main`
  (`publish.yaml:77-79`), and the test shows reports on `main` being
  read for a skill whose bucket folder lacks them (beta). The end-to-end
  run in CI cannot be verified before merge
- [ ] A merge that changes only a report rebuilds `versions.json`, and
  no tag is created. CANNOT BE VERIFIED BEFORE MERGE. Statically met
  (see Rebuilding above)
- [x] `go test ./cmd/generate-versions/... ./internal/evalresults/...`
  passes

## Out of Scope Verified

- Reports for older versions: no change. `ForVersion` still drops
  them, and the test with m4 confirms it
- The publish workflow's upload and what a tag contains: the `publish`
  job (`publish.yaml:20-63`) is unchanged apart from moving the index
  step into its own job
- Removing old reports: nothing under `skills/` differs from `main`
- No reports were copied to the bucket, and the deploy workflow was not
  changed, as the Decisions require

## Issues Found

1. **The merge does not start the rebuild, so the Results requirement
   is not met by the merge alone.** `rebuild-versions.yaml:5-9`
   triggers only on changes to `skills/*/evals/results/**`, and this
   branch changes none. After the merge, the live index stays as it is
   until someone runs the workflow by hand (`workflow_dispatch`,
   `rebuild-versions.yaml:10`), merges a report or publishes a tag.
   Neither the docs nor `.changes/show-new-eval-reports.md` mention a
   one-off manual run
2. **A cancelled pending index job marks its publish run as cancelled.**
   When a newer index job replaces a pending one from `publish.yaml`,
   that publish run ends as cancelled even though its upload succeeded
   (`publish.yaml:70-75`). This is correct for the index, but someone
   checking a release may read it as a failed publish. The comment at
   `publish.yaml:65-69` explains it, but
   `web/docs/contributing/release-artifact.md` ("Check that releases
   went out") does not
3. **Minor: a bucket read error can show an older report.**
   `readEvalReports` skips a newest bucket report that fails to
   download (`bucket.go:131-135`). If `main` holds an older report of
   the same model for the current version, that older report then
   counts, where before the model would have been left out. This
   happens only on a failed S3 read, and the error goes to stderr
4. **Style: a docs line over 80 characters.**
   `web/docs/reference/evals.md:278` is 92 characters long, which breaks
   the markdown wrap rule
