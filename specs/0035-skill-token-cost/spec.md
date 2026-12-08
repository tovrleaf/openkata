---
status: Implementing
depth: Standard
---

# Show the Token Cost of Each Skill

## Story

As someone choosing a skill, I want to see how many tokens it costs.
I want to know what installing it adds to every session, and what
using it adds. Then I can compare skills before I install them.

As a maintainer, I want every number the site shows about a skill to
come from one place. Then a score can never be in `main` and still
be missing from the site.

## Background

Checked in the code on 2026-12-08:

- `versions.json` holds each skill's version, description, tags, eval
  models and Tessl score (`internal/versionindex/versionindex.go`).
  Nothing in it measures size
- Measurements are stored by two different rules today:
  - **Eval reports** are dated files in `main`, and each names the
    `skill_version` it measured. Since spec 0034 a report can be
    added after a release. The bucket build reads reports from the
    released version and from a checkout of `main` (`-reports .`).
    Only a model's newest report is looked at, so a newer report
    for another version hides one for the current version
  - **The quality score** is the `score` field of
    `.tessl-plugin/plugin.json`. It names no version. The bucket
    build reads it only from the released version (`readTesslScore`,
    `cmd/generate-versions/bucket.go:95`), so a score can reach the
    site only through a release
- create-evals shows why the second rule fails. Its tag v1.0.0 was
  made at 13:41 on 2026-06-13, and the score 97 was committed at
  18:03 the same day (`4aa84ab`). The SKILL.md is the same in both
  commits, so 97 is the score of v1.0.0. The site shows no quality
  score for it. The other 14 released skills have the same score in
  the tag and in `main`
- Our review workflow writes `score`, not tessl
  (`.agents/skills/openkata-review-skill/SKILL.md`, step 7).
  `scripts/list-skills.sh` and the optimize-skills workflow read it
- The site has no Anthropic API key, and the maintainer has none.
  The maintainer has a Claude Team plan. It runs `claude -p`, but it
  gives no API access, so `count_tokens` is not available
- `claude -p` reports the input tokens of a call. A call with the
  text minus a call with one character gives the text's count. On
  2026-12-07 with Sonnet 5.5, clear-writing's description alone gave
  138 tokens. Its SKILL.md body without the frontmatter gave 1,800.
  The overhead was the same on every run of that session
- A count from characters is not good enough. On clear-writing the
  estimate was 25–35% too low
- Every skill's frontmatter has only `name`, `description` and
  `metadata`

## Requirements

### One rule for measurements

- A measurement is a number about a skill version that is produced
  by running something: an eval report, a quality score or a token
  count
- Every measurement is a dated file in `main` under
  `skills/<name>/evals/`, and it names the `skill_version` it
  measured
- For each kind of measurement, and for each model where that
  applies, the newest file for the skill's current version counts.
  A file for another version never shows. Eval reports follow this
  rule too, so a newer report for another version no longer hides
  one for the current version
- The bucket holds what is installed, and facts about the artifact:
  its versions, description, tags and `private` flag. The index
  never reads a measurement from the bucket
- A measurement can be added after a release, without a new release

### Counting

- `make tokens skills/<name>` counts one skill on the author's
  machine with `claude -p` and the Team plan. `make tokens` with no
  skill counts every skill whose SKILL.md has no matching count. A
  skill without `metadata.version` is skipped with a warning
- It counts two numbers:
  - **Startup:** the frontmatter `name` and `description`, as the
    agent sees them before the skill is used
  - **Activation:** the whole SKILL.md, frontmatter included
- Other files, such as `references/`, are not counted. An agent may
  read all of them or none, so a total would mislead
- The count uses Sonnet 5.5, the model the effectiveness evals use
- The overhead is measured again on each run, because it changes
  with the Claude Code version
- By default it counts the SKILL.md in the working tree and records
  the version in its frontmatter. With `AT=<tag>` it counts the
  SKILL.md in that tag and records the tag's version. This is for
  counting a released version that `main` has changed since
- A SKILL.md that changed since the tag of its frontmatter version
  is never measured under that version. `make tokens` and
  `make quality` stop and name `AT=<tag>`. With no skill named,
  `make tokens` counts the SKILL.md of the tag instead
- A failed call stops the target with an error. It never writes an
  estimate

### Storage

- A token count goes in `skills/<name>/evals/tokens/<time>.json`. It
  holds `skill_version`, the two numbers, the model ID, the Claude
  Code version and the SHA-256 of the SKILL.md that was counted
- A quality score goes in `skills/<name>/evals/quality/<time>.json`.
  It holds `skill_version`, the score and the SHA-256 of the
  SKILL.md that was reviewed
- `make quality skills/<name> SCORE=<n>` writes a quality file from
  the score of a review. The review workflow calls it instead of
  editing `plugin.json`. `AT=<tag>` records the score of a released
  version, as for `make tokens`
- `<time>` has the format eval reports use, such as
  `2026-12-08T101500`
- The `score` field is removed from every `plugin.json`. Nothing
  writes it or reads it any more

### Checking

- The pull request build checks each skill with a pending release. A
  release is pending when the frontmatter version has no tag, or when
  its tag is not in `main` yet. A release is tagged on its branch and
  pushed before the merge, so the build usually sees the tag. It fails
  when that version has no token file or no quality file. It also
  fails when the newest one's hash does not match the released
  SKILL.md. That is the
  tag's SKILL.md once the version is tagged, and the working tree's
  before. The message names the skill and the target to run
- A skill whose release is in `main` is not checked. Edits to `main`
  between releases are measured at the next release
- A tag that never reached `main` keeps its skill checked. This was
  the case for commit-conventions 1.4.0 on 2026-12-08
- The check needs no credentials and calls no model

### Index

- `generate-versions` reads eval reports, quality files and token
  files from a checkout of `main`, in local mode and in the bucket
  build. It never reads them from the bucket
- `readTesslScore` and the bucket read of eval reports are removed.
  The bucket build still reads `plugin.json` from the bucket for the
  `private` flag
- The rebuild workflow runs on every push to `main` that changes
  `skills/*/evals/**`, so a quality or token file shows without a
  release
- A version with no matching file has no number for that kind. The
  site then shows none

### Moving the existing scores

- Each released skill gets a quality file for its current version.
  The score comes from the tag's `plugin.json` and the hash from the
  tag's SKILL.md
- create-evals gets 97 for 1.0.0, from `4aa84ab`, with the hash of
  the SKILL.md in tag v1.0.0
- Each released skill gets a token file for its current version.
  Skills whose SKILL.md changed after the tag (create-evals and
  critical-thinking) are counted with `AT=<tag>`
- Before the bucket read of eval reports is removed, every report in
  a released tag is checked to be in `main` too

### Site

- The skill page shows activation and startup tokens, for example
  "1.9k tokens on activation" and "~140 tokens at startup". Counts
  of 1,000 or more are rounded to one decimal with a `k`
- It says which model counted them, and that other files are read
  only when needed
- Above 5,000 activation tokens, the number is shown as a warning.
  Anthropic suggests keeping SKILL.md under about 5,000 tokens
- `/skills/` shows the activation count next to the quality and
  effectiveness scores, in the same font

### Docs and workflows

- `web/docs/reference/scoring.md` states the one rule, lists the
  three kinds of measurement and where each file goes, and explains
  what the two token numbers count
- `web/docs/reference/tessl.md` says the score is recorded in
  `evals/quality/`, not in `plugin.json`
- `web/docs/reference/evals.md` says reports are read only from
  `main`
- `web/docs/contributing/release-artifact.md` adds the steps to run
  `make quality` and `make tokens` before a release, and says why
  the build checks them. "Adding a report after the release" covers
  all three kinds
- `web/docs/reference/storage.md` and
  `web/docs/contributing/authoring.md` are checked for the old rule
- The local review, optimize and release workflows in
  `.agents/skills/` and `.agents/prompts/` use `make quality` and
  read scores from the quality files
- `scripts/list-skills.sh` reads the score from the quality files

## Decisions

These were confirmed with the user on 2026-12-08.

- **Counts are made locally with the Team plan, not in CI.** A
  version's count only changes when its SKILL.md changes. The author
  can count it once and commit it
- **CI checks the hash, not the count.** A forgotten recount fails
  the build, and CI needs no secret
- **Measurements live in `main`, keyed by version. The bucket holds
  what is installed.** It is the rule spec 0034 chose for eval
  reports. One rule for all three kinds means no fallback between
  `main` and the bucket

## Rejected Approaches

- **Falling back to `main` when the released version has no
  score.** It fixes create-evals, but it keeps two rules and adds a
  third path between them
- **A patch release of create-evals.** It puts the score in the
  bucket without a code change. It would ship SKILL.md edits that
  the score did not measure. It would also hide the Sonnet 5.5
  report, which is for 1.0.0
- **Keeping measurements in the released copy, with a release
  check.** Every new review or count would need a patch release.
  Spec 0034 removed that cost for eval reports
- **One token file per skill, as the first draft had.** A recount
  for unreleased edits would replace the count of the released
  version, and the site would lose it until the next release
- **`count_tokens` in the publish workflow with an API key.** The
  counts would be exact and automatic. It needs a Console account and
  a GitHub secret, which the project does not have
- **`claude -p` in CI with a login token from the Team plan.** It
  ties publishing to one person's seat and uses their limits. The
  token can expire and stop publishing
- **Amazon Bedrock with the CI role.** The role would need Bedrock
  access. Bedrock's token counting does not support current models,
  so it needs the same subtraction trick
- **Counting from characters.** It was 25–35% off for clear-writing

## Out of Scope

- Counts for rules and profiles
- Counts for other model families
- Counts for versions older than a skill's current version
- Counting files other than SKILL.md
- Detecting a quality score made stale by edits to `references/` or
  `scripts/`. The hash covers only SKILL.md
- Running the evals of web-performance-audit. It has no report for
  any version, so it shows no effectiveness until someone runs them

## Verification

- `make tokens skills/clear-writing` writes a token file whose
  counts are within 5% of 146 at startup and 2,003 on activation.
  These were measured on 2026-12-08. They are above the counts of
  2026-12-07, which left out the `name:` and `description:` lines
  and the frontmatter
- `make skills list` shows the score for the version in the
  frontmatter
- Running it twice with no change gives the same counts
- A pull request that bumps a skill's version without new quality
  and token files fails for that skill. `make quality` and
  `make tokens` for that skill fix it
- A pull request that changes a SKILL.md without a version bump
  passes the check
- After the move, `versions.json` gives create-evals the quality
  score 97, and every other released skill the score it shows now
- A quality or token file merged to `main` for a released version
  shows on the site after the rebuild workflow, with no release
- No `plugin.json` has a `score` field, and nothing in the repo
  reads one
- The index has the same eval models for every skill as before
- `make versions` puts the counts in `versions.json`, and the skill
  page and `/skills/` show them
- A skill with 5,001 activation tokens shows the warning
- `go test ./cmd/generate-versions/... ./cmd/openkata-web/...`
  passes
