---
title: How we score skills
description: The two scores a skill can carry, effectiveness and the tessl quality score, its token cost and its security scan. How each is measured and recorded, and where it is shown.
order: 5
---

# How we score skills

A skill can carry two scores, and they answer different questions.
**Effectiveness** says whether an agent that follows the skill does
the right things. The **quality score** says how well formed and
well written the skill is, according to a review by tessl. Next to
the scores, the **token cost** says how much of the agent's context
the skill takes. The **security scan** says how risky its files
look. Only skills have these. Rules and profiles do not.

## The two scores

| | Effectiveness | Quality score |
|---|---|---|
| Question | Does an agent using the skill do what the skill asks? | How good is the skill itself, by tessl's review? |
| Produced by | The eval runner: an agent attempts, a judge scores | `tessl review run` on the skill's files |
| Result | A percentage for each model | One percentage for the skill |
| Recorded in | `skills/<name>/evals/results/<model>/<time>.json` | `skills/<name>/evals/quality/<time>.json` |
| Target | 95% overall | 95% or more |

Both are snapshots. Nothing recomputes them, so after a skill
changes, the evals and the review are run again and the new values
are committed. The review workflow records the score with
`make quality`, so it can be read without running tessl again.

## One rule for every measurement

An eval report, a quality score, a token count and a security scan
are all measurements of one skill version. They follow the same rule:

- Each is a dated file in `main`, under `skills/<name>/evals/`, and
  it names the `skill_version` it measured.
- For a version, the newest file of each kind counts, and for eval
  reports the newest of each model. A newer file for another
  version, such as one for a release still to come, does not hide
  it. A file for another version never shows.
- The site reads measurements only from `main`. The artifact bucket
  holds what is installed, and never a measurement.

So a measurement can be added after a release, with no new release.

| Measurement | Folder | Written by |
|-------------|--------|------------|
| Effectiveness | `evals/results/<model>/` | `make eval-local skills/<name>` |
| Quality score | `evals/quality/` | `make quality skills/<name> SCORE=<n>` |
| Token cost | `evals/tokens/` | `make tokens skills/<name>` |
| Security scan | `evals/security/` | `make security skills/<name>` |

A quality file and a token file also hold the SHA-256 of the
`SKILL.md` they measured. A security file holds one SHA-256 of every
file a user installs, since the scan reads them all. A check can then
tell when they have changed.

## Effectiveness

Each scenario is scored as the share of its criteria points that the
judge passed. A model's effectiveness is the average over all the
scenarios, rounded to a whole percent. [How we use
evals](evals.md) describes the scenarios, the judge and the scoring
in detail.

For each model, the newest report for the skill's current version
counts. After a new release the old results are ignored until the
evals have been run again for the new version.

A skill can have results for several models. The model name shown
is the label given with `--model-label` when the evals were run.

## Quality score

The quality score is the percentage that `tessl review run`
reports for the skill. The review workflow runs the review, applies
the worthwhile suggestions, and records the final percentage with
`make quality skills/<name> SCORE=<n>`. It writes a quality file for
the version in the frontmatter. With `AT=<tag>` it records the score
of a released version instead. The Benchmarks tab describes
the score as a structural quality measure covering formatting,
metadata and the structure of `SKILL.md`.

The skill's `.tessl-plugin/plugin.json` has a `private` flag. A
skill that is not private is treated as published on the Tessl
registry. The Benchmarks tab then
links to its registry page at
`https://tessl.io/registry/openkata/<name>`. A score of zero is
treated as no score.

## Token cost

The token cost is two numbers:

- **Startup:** the `name` and `description` of the frontmatter. The
  agent sees these in every session where the skill is installed,
  before it is used.
- **Activation:** the whole `SKILL.md`, frontmatter included. The
  agent reads it when it uses the skill.

Other files, such as `references/`, are not counted. An agent reads
them only when it needs them, so it may read all of them or none.

`make tokens skills/<name>` counts a skill with `claude -p` and
Sonnet 5.5, the model the evals use. It needs a Claude login, and no
API key. A call reports the input tokens of the whole request. The
target first measures a call with a one-character prompt, twice, and
takes that overhead away from each count. If the two overhead calls
differ, or a call fails, it stops and writes nothing. `make tokens`
with no skill counts every skill whose `SKILL.md` has no count yet.
`AT=<tag>` counts the `SKILL.md` of a released version.

A count only changes when `SKILL.md` does. Anthropic suggests
keeping `SKILL.md` under about 5,000 tokens, so the site shows a
larger activation count as a warning.

## Security scan

NVIDIA SkillSpector scans the files a user installs with the skill:
everything but `evals/` and the files kept for maintainers, such as
`CHANGELOG.md`. Its static rules look for things like hidden
instructions, commands that send data away and code that runs
downloads. An LLM then reviews each finding and may add its own.

The scan gives a **risk** from 0 to 100, where 0 is best, and a band:

| Risk | Band | On the card |
|------|------|-------------|
| 0–20 | LOW | Green shield |
| 21–50 | MEDIUM | Yellow shield |
| 51–80 | HIGH | Red shield |
| 81–100 | CRITICAL | Red shield |

The risk runs the other way from every other score, so the card shows
only the band's color, not the number. Hovering over it shows the number and the
SkillSpector version.

The risk comes from the static rules only, after the findings a
maintainer accepted. A maintainer accepts a finding that is safe,
with a reason, as [checks](../contributing/checks.md#security)
describes. Accepted findings do not count. The LLM's verdicts are
recorded on each finding but do not change the risk, and neither do
findings only the LLM reported. A HIGH or CRITICAL one stops the scan
until a maintainer fixes it or accepts it. The rules give the same answer on each
run, and the LLM may not.

`make security skills/<name>` runs both stages through the Claude
login of whoever runs it, and takes about 90 seconds. With no skill,
it scans each skill whose version has no tag yet. `AT=<tag>` scans
the files of a released version. The pull request build runs the
static rules on every changed skill, and fails on a HIGH or CRITICAL
finding nobody accepted.

A low risk means the scan found no known problem. It does not prove
that a skill is safe. In published tests, scanners missed most
attacks hidden in plain text, so read a skill before you trust it.

## Where the scores are shown

Each figure appears only for skills that have it. A skill with no
eval results, no review score, no token count and no security scan
has no Benchmarks tab.

- **On the listing**, a skill with a security scan shows a shield in
  its band's color: green, yellow or red. Hovering over it shows the
  risk and the SkillSpector version. A skill with
  a token count shows its
  activation count, such as `1.9k tok`. A skill with eval results
  shows its best
  effectiveness and the model that earned it, for example `96%`
  with a model name. If two models tie, one of them is named.
  Expanding the entry lists the score of every model.
- **On the skill's page**, the Benchmarks tab holds:
  - the **Quality score**, linked to the registry page, with a
    **View on Tessl Registry** link when the skill is published
  - the **Security** section, with the band and the risk. It lists
    each finding with its rule, file, line and the LLM's verdict. The
    file and line link to that line in the Files tab.
    Findings only the LLM reported and accepted findings, with their
    reasons, come after
  - the **Token Cost** table, with the startup and activation
    counts and the model that counted them
  - the **Effectiveness** table, one row for each model
  - the **Scenarios** for each model, with each scenario's score
    and description. A bar shows the score: green from 95%, yellow
    from 70% and red below that

[Using the catalog](../guides/using-the-catalog.md) shows how to open
the tab.

## How the measurements reach the site

The website reads the scores from `versions.json`, the index
described in [where artifacts are stored](storage.md):

| Measurement | In the index |
|-------------|--------------|
| Effectiveness | `models`: label, effectiveness, scenarios per model |
| Quality score | `tessl_score`, and `published` |
| Token cost | `tokens`: startup, activation and model |
| Security scan | `security`: band, score, scanner and its version, and the findings |

Both ways of building the index read the files under the skill's
`evals/` and apply the rule above. The index built from the
repository, with `make versions`, reads the working tree. The index
built by the publish and rebuild workflows reads a checkout of
`main`. It takes only the version and the `private` flag from the
bucket.

The index holds one entry for each artifact, the latest version. The
measurements are shown only on that version's page, and an older
version's page shows none.

## Keeping scores current

The scores are a record of the last time someone ran the tools. A
typical round for a skill is:

1. Change `SKILL.md`.
2. Run the evals until the overall result is 95% or more, and the
   review until its score is 95% or more.
3. Release the skill. Bump the version first, then run the evals,
   `make quality`, `make tokens` and `make security`, since only
   measurements of the released version count. Commit the new files with the release
   commit. CI then rebuilds the index.

The pull request build checks step 3. A release is pending when a
skill's frontmatter version has no tag yet, or its tag is not in
`main` yet. That version then needs a quality file, a token file
and a security file. The first two hold the hash of the released
`SKILL.md`. The security file holds the hash of the files a user
installs. Each hash is of the tag once the version is tagged, and of
the working tree before.
The check calls no model. A skill with no release pending is not
checked, so edits between releases are measured at the next one.

A skill that is new, or changed since its last run, shows no
measurement until it has been measured for the current version.
