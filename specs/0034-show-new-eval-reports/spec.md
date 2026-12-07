---
status: Draft
depth: Standard
---

# Show New Eval Reports for Released Skills

## Story

As a skill author, I want a merged report for a skill's current
version to show on the site. I don't want to release the skill again
for it. Then a new runner, harness or model can score released
skills, and their Benchmarks tabs stay current.

## Background

Checked in the code on 2026-12-07:

- The publish workflow runs when a tag is pushed. It uploads the
  artifact as it was at the tag (`git archive <tag>` in
  `.github/workflows/publish.yaml`), then rebuilds `versions.json`
  from the bucket
- The publish workflow runs `generate-versions` in a checkout of the
  tag, not of `main`
- `buildIndexFromBucket` (`cmd/generate-versions/bucket.go:32`) reads
  each skill's reports only from its newest uploaded version
  (`readEvalResults`, :106). `internal/evalresults.ForVersion` keeps
  the newest report of each model, and only if its `skill_version`
  is that version
- So a report committed after the tag never reaches the site. Spec
  0033 committed Sonnet 5.5 reports for 14 skills, each with the
  `skill_version` of the skill's newest tag. Only github-create-pr
  1.1.0 and spec-workflow 1.2.1 were tagged after them, so only those
  2 will show
- `versions.json` is rebuilt only when a tag is published. Merging a
  report to `main` does not rebuild it
- `make versions` (local mode, `loadEvalResults` in
  `cmd/generate-versions/main.go`) reads reports from the working
  tree, so locally every report shows. Local and live disagree

## Requirements

### Reports

- For each skill's current version, the site reads reports from both
  the published files and `skills/<name>/evals/results/` on `main`
- The rules of `evalresults.ForVersion` are unchanged: per model, the
  newest report counts, and only if its `skill_version` is the
  current version. A report for another version never shows
- When both places have a report for a model, the newer one counts
- Local mode and the bucket build give the same models for a skill
  when `main` and the bucket agree

### Rebuilding

- Merging a change to `skills/*/evals/results/` into `main` rebuilds
  `versions.json`, with no tag and no new release
- A merge that changes no report does not rebuild it
- Publishing a tag reads the reports on `main`, not those in the
  tag's tree. Publishing one skill never drops another skill's
  report that was added after that skill's tag
- Two rebuilds never run at the same time, so an older index cannot
  replace a newer one

### Docs

- `web/docs/contributing/release-artifact.md` and
  `web/docs/reference/evals.md` say that a report for the current
  version can be added after the release, and when it shows

### Results

- After this spec is merged, the Sonnet 5.5 reports from spec 0033
  show for all 14 skills

## Decisions

These were confirmed with the user on 2026-12-06.

- **The build reads `main` from git.** The workflow fetches `main`,
  and `generate-versions` reads `skills/*/evals/results/` from it.
  Nothing is added to the bucket
- **A new workflow does the rebuild.** It runs on a push to `main`
  that changes `skills/*/evals/results/**`. The site deploy and its
  release numbers are not involved

## Rejected Approaches

- **Uploading the reports to their own place in the bucket.** The
  bucket would hold a second copy of every report, and a workflow
  would have to keep that copy in step with `main`
- **A rebuild job in the deploy workflow.** It would tie the index to
  the release logic. Spec 0032 changes that logic so that a push with
  no release deploys nothing

## Out of Scope

- Reports for versions older than the current one
- Changing the publish workflow's upload, or what a tag contains
- Removing old reports, such as critical-thinking's Sonnet 4.6 one

## Verification

- With a report committed on `main` after a skill's tag, the rebuilt
  `versions.json` holds that model for the skill
- A report on `main` whose `skill_version` is not the current version
  does not show
- Publishing one skill's tag keeps another skill's report that is on
  `main` but not in that tag
- A merge that changes only a report rebuilds `versions.json`, and
  no tag is created
- `go test ./cmd/generate-versions/... ./internal/evalresults/...`
  passes
