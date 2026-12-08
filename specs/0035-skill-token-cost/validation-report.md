# Validation: Show the Token Cost of Each Skill

Checked on 2026-12-08 against `spec.md` alone, on branch
`feature/0035-skill-token-cost` (`git diff main...HEAD`, 18 commits).
No model and no network service was called.

Commands run:

- `go vet ./...`: clean
- `go test ./...`: every package passes
- `go run ./cmd/measure check`: passes, 0 pending releases
- `go run ./cmd/measure check -base main`: passes, 1 pending release.
  It is commit-conventions 1.4.0, whose tag is not in `main`
- `go run ./cmd/generate-versions --local -out <scratch>`: written
  without errors
- `make -n quality ...` and `make -n tokens ...`: dry runs of the new
  targets
- `scripts/list-skills.sh list`: shows a score for every released
  skill, create-evals 97 included
- A script that compares each quality and token file with
  `git show <tag>:skills/<name>/SKILL.md | shasum -a 256` and with the
  tag's `plugin.json`

## Requirements Check

### One rule for measurements

- [x] Eval reports, quality scores and token counts are all dated
  files under `skills/<name>/evals/` (`results/`, `quality/`,
  `tokens/`). Each names its `skill_version`
  (`internal/measurements/measurements.go`, `cmd/measure/`).
- [x] The newest file for the current version counts, and for eval
  reports the newest of each model. A file for another version never
  shows. `measurements.ForVersion` and `evalresults.ForVersion` both
  do this. Tests cover it, including a newer file for another version
  and a broken newest file.
- [x] The index never reads a measurement from the bucket.
  `readTesslScore` and `readEvalReports` are gone.
  `TestBuildIndexFromBucketReadsNoMeasurementFromBucket` fails if any
  key under `/evals/` is read from the bucket. The bucket gives only
  versions, description, tags and the `private` flag (`readPublic`).
- [x] A measurement can be added after a release. The index reads
  `main`, and the rebuild workflow runs on `skills/*/evals/**`.

### Counting

- [x] `make tokens skills/<name>` runs
  `go run ./cmd/measure tokens skills/<name>`, which calls
  `claude -p` (`mk/dev.mk`, `cmd/measure/tokens.go`).
- [x] `make tokens` with no skill counts every skill that has no
  token file with a matching hash (`uncounted`).
  `TestTokensAllCountsOnlyUncounted` covers it. See Issue 2 for one
  case where it counts the tag's SKILL.md, not the current one.
- [x] Startup counts `name: <name>\ndescription: <description>`, with
  a folded description joined into one line. Activation counts the
  whole SKILL.md, frontmatter included.
- [x] No other file is counted.
- [x] The model is `claude-sonnet-5-5` (`tokenModel`).
- [x] The overhead is measured on each run, by two calls with a
  one-character prompt. If the two differ, the run stops.
- [x] By default the working tree SKILL.md is counted, with the
  frontmatter version. `AT=<tag>` counts the tag's SKILL.md and
  records the tag's version. `TestTokensAtTag` covers it. See Issue 2
  for a case the default refuses.
- [x] A failed call stops with an error and writes no file. The tests
  cover a non-zero exit, `is_error`, output that is not JSON, and a
  changing overhead (`TestTokensFailures`). No path writes an
  estimate.

### Storage

- [x] Token files are at `evals/tokens/<time>.json`, with
  `skill_version`, `startup`, `activation`, `model`,
  `claude_code_version` and `skill_sha256`.
- [x] Quality files are at `evals/quality/<time>.json`, with
  `skill_version`, `score` and `skill_sha256`.
- [x] `make quality skills/<name> SCORE=<n>` writes a quality file. It
  rejects a score outside 0–100 and a path that is not a skill
  (`TestQualityRejects`). The review workflow
  (`.agents/skills/openkata-review-skill/SKILL.md`, step 7) calls it
  and says never to put a score in `plugin.json`.
- [x] `<time>` is UTC in the format `2006-01-02T150405`, such as
  `2026-12-08T101500` (`TestFileName`).
- [x] No `plugin.json` in the repository has a `score` field. No
  code, script, workflow or local skill reads one. The remaining
  `plugin.json` readers take `private` (`isPublic`, `readPublic`) and
  `name` (`list-skills.sh`, registry status).

### Checking

- [x] The build workflow runs `go run ./cmd/measure check -base HEAD^1`.
  A release is pending when the frontmatter version has no tag, or
  when its tag is not an ancestor of the base.
- [x] A pending release fails without a quality file or a token file,
  or when the newest one's hash does not match SKILL.md. Each message
  names the skill and the target to run, such as
  `demo 1.1.0: no token count. Run make tokens skills/demo`
  (`TestCheckPendingRelease`).
- [x] A skill whose release is in the base is not checked
  (`TestCheckTaggedVersionIsNotChecked`). On this branch,
  create-evals and critical-thinking have SKILL.md edits after their
  tags and the check passes.
- [x] A tag that is not in the base keeps its skill checked
  (`TestCheckTagNotInBase`). On this branch, `-base main` checks
  commit-conventions 1.4.0, and its files match.
- [x] The check runs only `git` and reads files. It needs no
  credentials and calls no model.

### Index

- [x] `generate-versions` reads eval reports, quality files and token
  files from the skill folder of a checkout of `main`, through
  `addMeasurements` and `readReportFiles`. Local mode reads the
  working tree. The bucket build reads the folder given by
  `-reports`, which both workflows set to a checkout of `main`.
- [x] `readTesslScore` and the bucket read of eval reports are
  removed. The bucket build still reads `plugin.json` for `private`.
- [x] `rebuild-versions.yaml` runs on pushes to `main` that change
  `skills/*/evals/**`.
- [x] A version with no matching file gets no `tessl_score` and no
  `tokens`, and the templates show nothing for it
  (`TestSkillDetailTokens`, `TestBuildIndexFromBucket`).

### Moving the existing scores

- [x] All 15 released skills have one quality file for their current
  version. Each score equals the score in the tag's `plugin.json`,
  and each hash equals the SHA-256 of the tag's SKILL.md.
- [x] create-evals has 97 for 1.0.0. `4aa84ab` holds `"score": 97`.
  The SKILL.md in `4aa84ab` and in tag v1.0.0 have the same hash,
  which is the hash in the file.
- [x] All 15 released skills have one token file for their current
  version. Every hash matches the tag's SKILL.md. For create-evals
  and critical-thinking, the working tree SKILL.md differs from the
  tag, so these two counts were made from the tag, as `AT=<tag>`
  does. All files name `claude-sonnet-5-5` and Claude Code 2.1.337.
  The counts themselves were not re-run.
- [x] Every eval report in each skill's newest tag is in `main` with
  the same content, checked with `git ls-tree` and `git rev-parse`.
  The branch does not change `evals/results/`. Whether this was
  checked *before* the removal is a matter of process, and the code
  cannot show it.

### Site

- [x] The skill page shows "1.9k tokens on activation" and
  "~140 tokens at startup" for 1,900 and 140. Counts of 1,000 or more
  are rounded to one decimal with `k` (`TestFormatTokens`).
- [x] It says "Counted with Sonnet 5.5. Other files in the skill are
  read only when needed."
- [x] Above 5,000 activation tokens, the page adds a ⚠ sign, the
  hidden text "Warning:" and the red `--warn` class. The list uses the
  red class. 5,001 is tested on both pages.
- [x] `/skills/` shows the activation count (`1.9k tok`) between the
  quality and effectiveness scores. It uses the `artifact-score`
  class, so the font is the same (`TestSkillsListScores`).

### Docs and workflows

- [x] `scoring.md` states the one rule, lists the three kinds with
  their folders and targets, and explains startup and activation.
- [x] `tessl.md` says the score is kept in `evals/quality/`, not in
  `plugin.json`.
- [x] `evals.md` says reports are read only from `main`.
- [x] `release-artifact.md` adds step 6 (`make quality`,
  `make tokens`) and says why the build checks it. The section is now
  "Adding a measurement after the release" and covers all three kinds.
- [x] `storage.md` and `authoring.md` are updated. No old-rule text
  was found in `web/docs/`.
- [x] The review, optimize, release and skill-conventions workflows
  in `.agents/skills/` and `.agents/prompts/optimize-skill.md` use
  `make quality`. The optimize workflows find targets with
  `make skills list`, which reads the quality files.
- [x] `scripts/list-skills.sh` reads the score from the newest quality
  file for the version.

### Verification

- [ ] `make tokens skills/clear-writing` within 5% of 2026-12-07: NOT
  VERIFIED. It needs a model call. The committed file has 146 and
  2,003. The spec's 138 and 1,800 were for the description alone and
  for the body alone. This feature counts more text: the `name:` line
  plus the description, and the whole SKILL.md. So the numbers are
  5.8% and 11% higher, and the 5% test cannot be read literally. See
  Issue 1.
- [ ] Two runs give the same counts: NOT VERIFIED. It needs a model
  call. The code stops if the overhead changes between its two calls.
- [x] A version bump without files fails, and `make quality` plus
  `make tokens` fix it (`TestCheckPendingRelease`, with a fake
  `claude`).
- [x] A SKILL.md change without a bump passes the check.
- [x] The local index gives create-evals 97, and every other skill
  the score in its tag's `plugin.json`. The bucket build was not run,
  but its tests cover the same path.
- [ ] A file merged to `main` shows after the rebuild: NOT VERIFIED
  end to end. The workflow trigger and the read path were checked
  only by reading the code.
- [x] No `plugin.json` has `score`, and nothing reads one.
- [x] The index has the same eval models as before. The old rule
  takes the newest report and keeps it only if it matches. The new
  rule takes the newest report that matches. For every skill, both
  pick the same models from the reports in `main`.
- [x] `make versions` puts `tokens` in the index. The template tests
  show the counts on both pages. The site was not started.
- [x] 5,001 activation tokens shows the warning.
- [x] `go test ./cmd/generate-versions/... ./cmd/openkata-web/...`
  passes, as does `go test ./...`.

## Out of Scope Verified

- Confirmed: rules and profiles get no counts. A test puts quality
  and report files under `rules/` and checks that they are ignored.
- Confirmed: only `claude-sonnet-5-5` is used, and there are no other
  model families.
- Confirmed: the site shows counts only for the current version.
  `applyIndexScores` gives an older version's page none. `AT=<tag>`
  can record a count for an older tag, but the index never shows it.
- Confirmed: no file other than SKILL.md is counted.
- Confirmed: there is no staleness check for `references/` or
  `scripts/`.
- Confirmed: no web-performance-audit eval reports were added.

## Issues Found

1. **The 5% check against 2026-12-07 does not compare like with
   like.** The spec's 138 and 1,800 counted the description alone and
   the body alone. The requirements define startup as name plus
   description, and activation as the whole SKILL.md. The committed
   clear-writing counts are 146 (+5.8%) and 2,003 (+11%). The gap fits
   the extra text, but the verification item fails as written. The
   spec should restate the baseline, or someone should count the same
   texts again.
2. **The default mode refuses one case the spec says it handles.**
   The spec says that by default `make tokens` counts the working tree
   SKILL.md and records the frontmatter version. When that version is
   tagged and SKILL.md has changed since the tag, `loadSkill` stops
   with "changed since v… Add AT=v…". `make quality` does the same.
   With no skill named, `make tokens` counts the tag's SKILL.md in
   this case, not the current one. The spec says it counts "every
   skill whose current SKILL.md has no matching count". This guard
   keeps a released version from getting the hash of unreleased text.
   But the spec does not describe it.
3. **The spec says eval reports already follow the one rule, but
   they did not.** Before this branch, `evalresults.ForVersion` used
   only the newest report of each model, and dropped the model if
   that report was for another version. The branch changes it to the
   newest report for the version. This matches the rule the spec
   states, and today it changes no model in the index. But it is a
   change in behavior that the spec calls existing behavior.
4. **`list-skills.sh` looks up the score of the tagged version, not
   the frontmatter version.** During a pending release, the list shows
   the old version's score while `make quality` has written one for
   the new version. This is minor, and the spec only says the script
   "reads the score from the quality files".
5. **One failure in `make tokens` with no skill stops the whole
   run.** A skill under `skills/` with no `metadata.version` makes
   `uncounted` fail before anything is counted. Every skill has a
   version today.

## Beyond the Spec

Each change below is not covered by a requirement and was not
checked against one. The spec is no longer Draft (it is
Implementing), so **Add to the spec** means changing a spec that is
already under way.

- **Mobile layout of the skills list.** In `style.css`,
  `.artifact-summary-right` moves to its own row and wraps. Not
  checked. Suggest: **Accept**. The changelog fragment covers it:
  "On phones, the skills list no longer runs wider than the
  screen". It still needs a code review and a look on a phone.
- **`changedSinceTagError` guard in `make tokens` and
  `make quality`** (Issue 2). Not checked against a requirement.
  Suggest: **Add to the spec**, since it changes what the default
  mode does.
- **`AT=<tag>` for `make quality`.** The spec names `AT` only for
  `make tokens`, but `cmd/measure`, `mk/dev.mk`, `scoring.md` and
  `release-artifact.md` support it for quality too. Not checked.
  Suggest: **Add to the spec**, next to Issue 2.
- **The check also fails a skill whose SKILL.md has no
  `metadata.version`** (`TestCheckNoVersion`). Not checked. Suggest:
  **Accept**.
- **`evalresults.ForVersion` rule change and removal of
  `evalresults.Newest`** (Issue 3). The "One rule" requirement implies
  it, but the spec calls it existing behavior. Not checked as a
  change. Suggest: **Add to the spec**, a line in Background that says
  eval reports move to the new rule.
- **Bucket test helpers removed.** This covers paging in
  `fakeBucket`, `listKeys`, and the paging and failure tests. They go with the bucket
  reads that were removed. Suggest: **Accept**.
- **`published` is now set only when a checkout of `main` is given**
  (`readPublic` runs inside `if mainDir != ""`). Both workflows pass
  one, so nothing changes in practice. Not checked. Suggest:
  **Accept**, after a code review.
- **New help lines in `Makefile`** for `quality` and `tokens`.
  Suggest: **Accept**.
- **Comments in `publish.yaml`, and `Unreleased` entries in the
  changelogs of four local `.agents/skills/`.** Suggest: **Accept**.
- **`specs/0034-show-new-eval-reports/spec.md` status changed from
  Draft to Done.** It has nothing to do with this feature. Suggest:
  **Split out**, or accept as a one-line housekeeping change, which
  the changelog fragment does not cover.
- **The `spec.md` rewrite and the new `tasks.md` for 0035** are spec
  documents and were not validated as code.
