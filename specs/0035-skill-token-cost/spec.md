---
status: Draft
depth: Standard
---

# Show the Token Cost of Each Skill

## Story

As someone choosing a skill, I want to see how many tokens it costs.
I want to know what installing it adds to every session, and what
using it adds. Then I can compare skills before I install them.

## Background

Checked in the code on 2026-12-08:

- `versions.json` holds each skill's version, description, tags, eval
  models and Tessl score (`internal/versionindex/versionindex.go`).
  Nothing in it measures size
- The Tessl score comes from a file inside the skill,
  `.tessl-plugin/plugin.json`. Local mode reads it from the working
  tree (`cmd/generate-versions/main.go`), and the bucket build reads
  it from the uploaded version (`readTesslScore`,
  `cmd/generate-versions/bucket.go:86`). A token count can travel
  the same way
- The site has no Anthropic API key, and the maintainer has none.
  The maintainer has a Claude Team plan. It runs `claude -p`, but it
  gives no API access, so `count_tokens` is not available
- `claude -p` reports the input tokens of a call. A call with the
  text minus a call with one character gives the text's count. On
  2026-12-07 this gave clear-writing 138 tokens for its description
  and 1,800 for its SKILL.md body, with Sonnet 5.5. The overhead was
  the same on every run of that session
- A count from characters is not good enough. On clear-writing the
  estimate was 25–35% too low
- Every skill's frontmatter has only `name`, `description` and
  `metadata`

## Requirements

### Counting

- `make tokens skills/<name>` counts one skill on the author's
  machine with `claude -p` and the Team plan. `make tokens` with no
  skill counts every skill whose count is missing or stale
- It counts two numbers:
  - **Startup:** the frontmatter `name` and `description`, as the
    agent sees them before the skill is used
  - **Activation:** the whole SKILL.md, frontmatter included
- Other files, such as `references/`, are not counted. An agent may
  read all of them or none, so a total would mislead
- The count uses Sonnet 5.5, the model the effectiveness evals use
- The overhead is measured again on each run, because it changes
  with the Claude Code version
- A failed call stops the target with an error. It never writes an
  estimate

### Storage

- The counts go in `skills/<name>/evals/tokens.json`, committed with
  the skill. It holds the two numbers, the model ID, the Claude Code
  version and the SHA-256 of the SKILL.md that was counted
- The file is part of the tag, so the publish workflow uploads it
  with the version, like `.tessl-plugin/plugin.json`

### Checking

- The pull request build fails when a skill's `tokens.json` is
  missing, or its hash does not match its SKILL.md. The message
  names the skill and says to run `make tokens skills/<name>`
- The check needs no credentials and calls no model

### Index

- `generate-versions` reads `tokens.json` in local mode and in the
  bucket build, and adds the counts and the model to the skill's
  entry in `versions.json`
- The bucket build also reads `tokens.json` from `main`, as spec
  0034 does for eval reports. A count from `main` is used only when
  its hash matches the released version's SKILL.md. Then skills
  released before this spec get counts without a new release
- A version with no matching `tokens.json` in either place has no
  counts. The site then shows none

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

### Docs

- `web/docs/contributing/release-artifact.md` says to run
  `make tokens` before a release, and why the build checks it
- `web/docs/reference/` explains what the two numbers count

## Decisions

These were confirmed with the user on 2026-12-08.

- **Counts are made locally with the Team plan, not in CI.** A
  version's count only changes when its SKILL.md changes. The author
  can count it once and commit it
- **CI checks the hash, not the count.** A forgotten recount fails
  the build, and CI needs no secret

## Rejected Approaches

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

## Verification

- `make tokens skills/clear-writing` writes a `tokens.json` whose
  counts are within 5% of the counts measured on 2026-12-07
- Running it twice with no change gives the same counts
- Changing one word in a SKILL.md makes the pull request build fail
  for that skill, and `make tokens` for that skill fixes it
- The bucket build gives counts to a released skill whose
  `tokens.json` was added on `main` after its tag
- `make versions` puts the counts in `versions.json`, and the skill
  page and `/skills/` show them
- A skill with 5,001 activation tokens shows the warning
- `go test ./cmd/generate-versions/... ./cmd/openkata-web/...`
  passes
