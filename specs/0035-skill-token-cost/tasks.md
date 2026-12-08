# Tasks: Show the Token Cost of Each Skill

Tasks 1–5 add the measurement files and the commands that write and
check them, with no change to the index. Tasks 6 and 7 make the index
read every measurement from `main`. Tasks 8 and 9 move the existing
quality scores and remove `score` from `plugin.json`. Task 10 counts
every released skill. Task 11 shows the counts on the site, and
tasks 12 and 13 cover the docs and the changelog fragment.

## Tasks

### 1. Measurement files package
- **Status**: Done
- **Goal**: One package reads quality and token files and picks the
  one that counts for a version
- **Boundary**: `internal/measurements/` (new). It has:
  - the `Quality` and `Tokens` types, read from `evals/quality/` and
    `evals/tokens/`
  - `ForVersion`, which picks the newest file for the version
  - the `<time>.json` file name
  - `Hash`, the SHA-256 of a SKILL.md
  - `FrontmatterVersion`, the `metadata.version` of a SKILL.md
- **Key files**: `internal/evalresults/evalresults.go` for file
  selection, `cmd/openkata-eval/output.go` for the time format
- **Depends**: None
- **Done when**:
  - For a version, the newest file with that `skill_version` counts.
    A newer file for another version does not hide it
  - A file that does not parse is skipped. No file for the version
    gives none
  - `Hash` matches `shasum -a 256` of the file
- **Verify**: `go test ./internal/measurements/...`

### 2. The same selection for eval reports
- **Status**: Done
- **Goal**: Eval reports follow the rule of task 1: for each model,
  the newest report for the version counts
- **Boundary**: `internal/evalresults/evalresults.go` and its test.
  `Newest` stays for callers that still use it, until task 7
- **Key files**: Task 1's `ForVersion`
- **Depends**: 1
- **Done when**:
  - A report for an unreleased version, newer than the report for
    the current version, no longer hides it
  - Every other existing test passes unchanged
- **Verify**: `go test ./internal/evalresults/...`

### 3. `make quality`
- **Status**: Done
- **Goal**: The score of a review is recorded as a quality file
- **Boundary**: `cmd/measure/` (new) with the `quality` command,
  `mk/dev.mk` target `quality`
- **Key files**: `mk/dev.mk` (`eval-local` passes `skills/<name>`)
- **Depends**: 1
- **Done when**:
  - `make quality skills/<name> SCORE=97` writes
    `skills/<name>/evals/quality/<time>.json` with `skill_version`,
    the score and the SKILL.md hash
  - A missing or out-of-range `SCORE` (outside 0–100) is an error
    and writes nothing
- **Verify**: `go test ./cmd/measure/...`

### 4. `make tokens`
- **Status**: Done
- **Goal**: A skill's startup and activation tokens are counted with
  `claude -p` and recorded as a token file
- **Boundary**: `cmd/measure/` `tokens` command, `mk/dev.mk` target
  `tokens`
- **Key files**: spec Background for the subtraction method
- **Depends**: 1
- **Done when**:
  - It measures the overhead first, then counts the `name` and
    `description` (startup) and the whole SKILL.md (activation),
    with Sonnet 5.5
  - The token file holds `skill_version`, both counts, the model
    ID, the Claude Code version and the SKILL.md hash
  - `AT=<tag>` counts the SKILL.md of that tag and records its
    version
  - With no skill it counts every skill whose current SKILL.md has
    no token file with a matching hash
  - A failed or unparsable call stops with an error and writes
    nothing
  - Tests use a fake `claude` on `PATH`. No test calls a model
- **Verify**: `go test ./cmd/measure/...`

### 5. Release check in the pull request build
- **Status**: Done
- **Goal**: A pending release without fresh quality and token files
  fails the build
- **Boundary**: `cmd/measure/` `check` command,
  `.github/workflows/build.yaml`
- **Key files**: `cmd/generate-versions/main.go` (`latestTag`),
  `internal/gittest`
- **Depends**: 3, 4
- **Done when**:
  - A release is pending when a skill's frontmatter version has no
    tag. That version then needs a quality file and a token file.
    Each must hold the hash of the SKILL.md. Otherwise the check fails, naming the skill and the target
    to run
  - A skill whose frontmatter version is tagged is not checked
  - It needs no credentials and calls no model
  - The test package calls `gittest.Isolate` from `TestMain`
- **Verify**: `go test ./cmd/measure/...`, then
  `go run ./cmd/measure check` passes on this branch

### 6. Index reads quality and token files
- **Status**: Done
- **Goal**: `versions.json` gets the quality score and the token
  counts from `main`, in local mode and in the bucket build
- **Boundary**: `internal/versionindex/versionindex.go` (a `Tokens`
  field), `cmd/generate-versions/main.go` and `bucket.go`.
  `readTesslScore` keeps only the `private` flag
- **Key files**: `cmd/generate-versions/bucket_test.go`
- **Depends**: 1
- **Done when**:
  - `tessl_score` comes from the quality file for the current
    version, and never from `plugin.json`
  - A `tokens` entry holds startup, activation and the model
  - The bucket build reads them from the `-reports` checkout only
- **Verify**: `go test ./cmd/generate-versions/... ./internal/...`

### 7. Index reads eval reports only from `main`
- **Status**: Done
- **Goal**: No measurement is read from the bucket
- **Boundary**: `cmd/generate-versions/bucket.go`
  (`readEvalReports` removed), its tests, the `-reports` help text,
  `.github/workflows/rebuild-versions.yaml` (paths
  `skills/*/evals/**`), `Newest` in `internal/evalresults` if unused
- **Key files**: `.github/workflows/publish.yaml`
- **Depends**: 2, 6
- **Done when**:
  - Before the change, every report in each skill's latest tag is
    confirmed to be in `main`. The result goes in the progress log
  - The index has the same eval models for every skill as the live
    `versions.json`
- **Verify**: `go test ./cmd/generate-versions/...`

### 8. Quality files for the released skills
- **Status**: Done
- **Goal**: Every released skill keeps its quality score, and
  create-evals gets 97
- **Boundary**: `skills/*/evals/quality/` (new files only)
- **Key files**: each skill's latest tag (`plugin.json`, SKILL.md)
- **Depends**: 6
- **Done when**:
  - Each of the 15 released skills has one quality file for its
    current version. The score comes from its tag's `plugin.json`,
    and the hash from its tag's SKILL.md
  - create-evals has 97 for 1.0.0, from `4aa84ab`
  - `make versions` gives the scores the live site shows, plus 97
    for create-evals

### 9. Remove `score` from `plugin.json`
- **Status**: Done
- **Goal**: The quality file is the only copy of the score
- **Boundary**: `skills/*/.tessl-plugin/plugin.json`,
  `scripts/list-skills.sh`, `.agents/skills/openkata-review-skill/`,
  `.agents/skills/openkata-optimize-skills/`,
  `.agents/skills/openkata-skill-conventions/`,
  `.agents/prompts/optimize-skill.md`
- **Depends**: 3, 8
- **Done when**:
  - No `plugin.json` has `score`, and
    `grep -rn '"score"' skills/*/.tessl-plugin` finds nothing
  - `make skills list` shows the same scores as before
  - The review workflow records the score with `make quality`

### 10. Token files for the released skills
- **Status**: Done
- **Goal**: Every released skill has counts for its current version
- **Boundary**: `skills/*/evals/tokens/` (new files only)
- **Depends**: 4
- **Done when**:
  - Each of the 15 released skills has a token file for its current
    version. create-evals and critical-thinking are counted with
    `AT=<tag>`
  - clear-writing is within 5% of the counts of 2026-12-07
  - A second run of one skill gives the same counts
- **Note**: This runs `claude -p` on the maintainer's Team plan,
  about 30 calls. Ask before running it

### 11. Token counts on the site
- **Status**: Done
- **Goal**: The skill page and `/skills/` show the counts
- **Boundary**: `cmd/openkata-web/templates/types.go`,
  `skill_detail.templ`, `skills.templ`, `helpers.go`,
  `cmd/openkata-web/handlers.go`, their tests, `web/static/` styles
- **Key files**: how `TesslScore` is shown on both pages
- **Depends**: 6
- **Done when**:
  - The skill page shows "1.9k tokens on activation" and "~140
    tokens at startup". It names the model that counted them. It
    says that other files are read only when needed
  - Above 5,000 activation tokens the number is a warning
  - `/skills/` shows the activation count next to the two scores,
    in the same font
  - A skill with no counts shows none
- **Verify**: `templ generate ./cmd/openkata-web/templates/` and
  `go test ./cmd/openkata-web/...`

### 12. Docs
- **Status**: Done
- **Goal**: The docs state the one rule and the new steps
- **Boundary**: `web/docs/reference/scoring.md`, `tessl.md`,
  `evals.md`, `storage.md`, `web/docs/contributing/release-artifact.md`,
  `authoring.md`, `.agents/skills/openkata-ryu-release/` if it lists
  release steps
- **Depends**: 5, 7, 9
- **Done when**: Every item under "Docs and workflows" in the spec is
  covered, and the clear-writing check passes on the changed lines

### 13. Changelog fragment
- **Status**: Done
- **Goal**: The release notes describe the change
- **Boundary**: `.changes/0035-skill-token-cost.md`
- **Key files**: `web/docs/contributing/conventions.md`
  (changelog fragments)
- **Depends**: 11, 12
- **Done when**: `go run ./cmd/changelog check` passes

## Progress Log

### 2026-12-08: Tasks 1–7

Task 10 is deferred: the user chose to build only the framework in
this branch, with no model calls. The clear-writing check of
`make tokens` against the counts of 2026-12-07 waits for it too.

Task 2 changed two cases of `internal/evalresults`. A newer report
for another version no longer hides a report for the version. Nor
does a newest report that does not parse.

`make tokens` cannot use `claude --bare`, which refuses the OAuth
login of the Team plan. It runs from an empty folder with a fixed
system prompt. Tools, slash commands and MCP servers are off. It
checks that two overhead calls agree.

Task 7: the latest tag of each skill holds 3 reports, and all 3 are
on `origin/main` with the same content. With the bucket read removed,
`make versions` gives the same eval models for all 15 skills as the
live `versions.json` of 2026-12-08. `evalresults.Newest` had no
callers left and was removed.

### 2026-12-08: Task 8

Each quality file was written with `measure quality -at <tag>`, from
the score in the tag's `plugin.json`. The 97 of create-evals came from
`4aa84ab`. Its SKILL.md there is the same as in the tag. `make versions` now gives every skill the score the live site
shows, and 97 for create-evals.

In local mode commit-conventions also gets `published: true`. Its
working tree `plugin.json` is public, but the one in its tag is
private. The bucket build reads the tag's file, so the live site
does not change. This was so before this spec.

### 2026-12-08: Tasks 9 and 11

Task 11 was checked in a local server with sample counts for two
skills. At 375 pixels the rows of `/skills/` were already wider than
the screen, and the token count made them wider still. On phones the
scores now take their own row under the tags, and it wraps. No row
overflows now. This layout change goes beyond the spec.

The token counts sit in the Overview tab of the skill page, under the
description, since the header has no room for them on phones.

### 2026-12-08: Tasks 12 and 13

The docs and the local release skill name `make quality` and
`make tokens`. The section "Adding a report after the release" is now
"Adding a measurement after the release", and the link from
`evals.md` follows it. The pre-push checks pass: `templ generate`
changes nothing, `go vet` and `go test ./...` pass, the README badges
are current, and `go run ./cmd/measure check` finds no pending
release. Next: `/validate-spec` in a fresh session. Task 10 and the
clear-writing count stay open until the user asks for a run.

### 2026-12-08: Validation fixes and task 10

The first validation found that the release check skipped every
release. A release is tagged on its branch and pushed before the
merge, so the pull request build already sees the tag. The check now
takes `-base`, and CI passes `HEAD^1`, which is `main`. The tag of
commit-conventions 1.4.0 points at `ace2483`, which never reached
`main`, so that skill stays checked.

Measuring a SKILL.md that changed since the tag its version names is
now an error. With no skill named, `make tokens` counts the released
text. create-evals and critical-thinking were counted this way, and
their hashes match their tags.

The user asked for the counts. The counts for clear-writing were 146
tokens at startup and 2,003 on activation. Two runs with Claude Code
2.1.337 gave the same. On 2026-12-07 it gave 138 for the description and 1,800
for the body. The 8 extra startup tokens are the `name:` and
`description:` lines. The activation count also holds the
frontmatter, so the two cannot be compared within 5%. No skill is
above 5,000 activation tokens.

### 2026-12-08: Second validation

The second validation passed every requirement section and listed
five minor issues. The user asked to fix all five. Three were spec
wording, and the spec now matches the build. `make skills list`
looks up the score of the frontmatter version. `make tokens` with no
skill skips a skill without a version. A real run of `make tokens`
with no skill found nothing to count and called no model.
