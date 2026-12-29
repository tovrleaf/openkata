---
status: Implementing
depth: Standard
---

# Eval Reports: Show a Score Only for the Released Skill

## Story

As someone who reads a skill's score on the site, I want that score to
come from the skill's released text. Today a report of unreleased text
can show as the score of the released version. And when I pick an
older version on a skill's page, I want the scores of that version,
which the page does not show today.

## Background

- `kobo run` runs the evals of each skill that a work item changed, and
  commits the report (`evals` in `internal/factory/verify.go`). A
  report's `skill_version` is the first released version heading in the
  skill's `CHANGELOG.md` (`parseSkillVersion` in
  `internal/evals/output.go`). So a report of new text carries the old
  version's number, and after the merge the site shows it for that
  version
- It happened in PR #76. Spec 0054 rewrote critical-thinking and added
  six reports of the new text, all with `skill_version` 1.0.0. The
  newest scores 100. On 2026-12-29 the live page of 1.0.0 showed the
  100. The 1.1.0 release removed the six by hand
- `kobo run` keeps the report of every round. Only the newest is read,
  by `measurements.EvalCurrent`
- `web/docs/reference/evals.md` says to commit a report only when the
  skill's files are the released ones. `kobo run` cannot follow that:
  `make ci` and the next round need the report
- `evalresults.ForVersion` picks, for each model, the newest report
  whose `skill_version` matches. A newer report for another version does
  not hide it. `cmd/generate-versions` calls it for the local index
  (`main.go`) and the live one (`bucket.go`). Both read the reports from
  the working tree of `main`. `.github/workflows/rebuild-versions.yaml`
  rebuilds the live index on each merge that changes `skills/*/evals/`.
  Its checkout fetches no tags
- A security file under `skills/<name>/evals/security/` holds
  `shipped_sha256`: `measurements.ShippedHash` over
  `measurements.Shipped`, the files a user installs. `SKILL.md` is one
  of them, and its frontmatter holds the version. `make ci` fails a
  pending release without a security file whose hash matches. All 15
  skills with evals have one for their current version
- A report's `content_sha256` (`measurements.EvalContentHash`) covers
  the installed files and the scenarios. A scenario may change after a
  release while the skill stays the same. So the hash cannot be
  compared with the release
- `main` holds 33 reports. 16 have `content_sha256`, and each matches
  the current files of its skill, which are the released ones. 17 have
  no hash. They are older, and hold nearly all the Sonnet 5.5 scores
- Hashed at the commit that added it, each of the 17 old reports shows
  what it tested (`notes/old-reports.md`). 13 tested their version's
  released files. The Sonnet 5.5 report of `create-evals` 1.0.0, which
  scores 100, tested 16 lines of `SKILL.md` that 1.0.0 never shipped.
  The site shows it today. Two `critical-thinking` 1.0.0 reports tested
  a `SKILL.md` changed after the tag, and `spec-workflow` 1.2.1 has no
  security file. Neither version is current, so neither shows today
- The site names a model with `ModelLabel` in
  `cmd/openkata-web/templates/helpers.go`: the report's
  `config.model_label`, written from `--model-label`, or else the
  model's ID. The 16 newer reports have no label, and the live page
  names the model `claude-sonnet-5-6`. `TokenModelLabel` in the same
  file makes "Sonnet 5.6" from that ID for token counts
- Spec 0055 put a row of scores on the list and at the top of the
  latest version's page (`ScoreRow` in `scores.templ`). Its
  effectiveness is that of the newest model, the first in the order of
  `benchmarkModels`. The list always shows the latest version. The
  Benchmarks tab lists every model of that version
- `versions.json` holds the models of the latest version only, in
  `Artifact.Models`. `applyIndexScores` in `cmd/openkata-web/handlers.go`
  gives scores only to the latest version's page, so an older version's
  page has no row and no models. In bucket mode, `generate-versions`
  lists every version folder of a skill. In local mode it reads only
  the latest tag
- Two skills have a security file for an older version:
  critical-thinking 1.0.0 and github-create-pr 1.1.0. With the rule of
  this spec, github-create-pr 1.1.0 has one report that counts, Sonnet
  5.5 at 78. Critical-thinking 1.0.0 has none

## Requirements

### The report

1. The eval runner writes `shipped_sha256` into every report, after
   `content_sha256`. It is `measurements.ShippedHash` over
   `measurements.Shipped` of the skill's working tree, as `make
   security` makes it for an untagged skill. It is written also when a
   scenario did not finish
2. `kobo run` and `make ci` go on using `content_sha256` to see whether
   a report is current. Nothing about that changes

### Which reports count

3. For a version, a report counts only when it names the version in
   `skill_version`. That version's security file must also hold the
   report's `shipped_sha256`. The security file is the one
   `measurements.SecurityFor` returns, read from the same skill folder
   as the reports
4. A report without `shipped_sha256` never counts
5. With no security file for the version, no report counts
6. For each model, the newest report that counts is shown. A newer
   report that does not count does not hide it
7. The local index (`make versions`) and the live index apply the same
   rule. Neither needs git tags
8. Requirements 3 to 7 change only which reports the index shows. What
   `kobo run` and `make ci` read stays as requirement 2 says

### The reports on main

9. Every report on `main` gets both hashes, once, taken from the skill's
   files at the commit that added the report. `shipped_sha256` is
   `ShippedHash` over the installed files at that commit, whether or not
   it matches a release. A report without `content_sha256` gets
   `EvalContentHash` of the same files. A report that has
   `content_sha256` keeps it
10. The chore pull request from `chore/eval-report-hashes` makes this
    change, and merges before `kobo approve`. No task of this spec does
    it. The run of this spec uses `bin/kobo` built from `main`, whose
    verifier would pick all 15 skills, and a builder has no git history.
    Planning computed the values, in `notes/backfill-values.md`. The
    change adds those fields, in the order of requirement 1, and nothing
    else
11. After the change, the index shows the same scores as before, except
    that `create-evals` has no Sonnet 5.5 score

### Reports of a branch

12. The verifier of `kobo run` treats a skill as changed only when a
    path that `content_sha256` covers changed since the base. Those are
    the installed files and each scenario's `task.md`, `scenario.json`,
    `criteria.json` and `inputs/`. A change only to reports, quality,
    token or security files does not pick the skill
    (`notes/verifier-backfill.md`)
13. `kobo run` keeps one report of a skill and model on a branch. When
    it commits a new one, the same commit removes those the branch
    added since its base. A report that the base holds is never removed

### Older versions

14. `versions.json` holds, for each skill, the models of each older
    version, by the rule of requirements 3 to 6. They go in `versions`, a
    new field of `Artifact`, keyed by version. Each entry is an object
    with `models`, so that more figures can join a version later. The
    latest version stays in `models`, and is not repeated in `versions`.
    A version with no report that counts is left out, and a skill with
    no such version has no `versions`
15. The older versions are those lower than the latest that have a
    security file. A security file of a release still to come is not an
    older version. In bucket mode, only versions with a folder in the bucket
    count. Neither mode needs git tags
16. The page of an older version shows that version's models on the
    Benchmarks tab, in the order of `benchmarkModels`. Its row of scores
    shows only the effectiveness of the newest of those models, as a
    link to `#benchmarks`, as on the latest version's page. The quality
    score, security and tokens stay on the latest version's page only.
    An older version with no models shows no row and no models, as today
17. The list and the latest version's page do not change

### The model's name

18. A model whose report has no `model_label` is named from its ID, as
    `TokenModelLabel` names one: `claude-sonnet-5-6` shows as "Sonnet
    5.6". The change is in `ModelLabel`, so it holds wherever a model is
    named. A report's `model_label` wins when it has one

### Docs and changelog

19. The docs in `web/docs/` say which reports count for a version, and
    why, wherever they describe it:
    - `reference/evals.md`: the report's fields list `shipped_sha256`,
      and "From results to the site" gives the rule. It says that `kobo
      run` commits reports of unreleased text, and that those do not
      show until the skill is released with the same files. The
      paragraph that says to commit a report only for released files
      changes to match
    - `reference/scoring.md`: "One rule for every measurement" says that
      an eval report also needs the version's shipped files. It says
      that an older version's page shows that version's effectiveness,
      and only that
    - `contributing/release-artifact.md`: step 5 and "Adding a
      measurement after the release" say that a report counts only when
      it tested the released files. A report added after the release
      must be run on those files
    - `contributing/checks.md`: the measurement check says that
      `content_sha256` decides whether a report is current, and
      `shipped_sha256` whether the site shows it
    - `reference/storage.md`: a report merged after a release shows
      only when it tested the released files
    - `architecture/kobo.md`: the verify step says that its reports do
      not show on the site until the release. A change only to
      measurement files does not pick a skill

    The ADRs in `docs/adr/` are records and do not change.
20. A changelog fragment `.changes/0056-eval-reports-released-only.md`
    describes the change

## Out of Scope

- Running evals against a released tag, so a new model can be measured
  on released text after `main` has changed. Until then, such a report
  does not show
- Quality scores and token counts. They hold a hash of `SKILL.md`, and
  only `cmd/measure` writes them, at a release
- The board card "new model: measure evals, tokens and security for
  every skill". It changes the reports and the index too, so it is not
  built at the same time
- Writing `model_label` into new reports
- The quality score, security and tokens of an older version. Their
  files are per version too, but quality and token files carry a fault
  of their own

## Rejected Approaches

- **Compare `content_sha256` with the release.** It covers the
  scenarios, which may change after a release while the skill stays
  the same. A report for a new model would then never count
- **Read the release from git tags.** The workflow that rebuilds the
  live index fetches no tags, and the live index reads `main` only
- **Count a report without `shipped_sha256` by `skill_version`, as
  today.** It keeps old scores without touching their files, but it
  keeps the fault for them: the `create-evals` report shows a score of
  text never released. A run in progress at the merge could also add
  new reports without the hash. Instead, every report gets both hashes,
  and a report without `shipped_sha256` never counts
- **One hash instead of two.** `content_sha256` must cover the
  scenarios, so a changed scenario makes a report stale. The shipped
  hash must leave them out, so a report run after a scenario fix still
  matches the release. Neither can answer both questions

## Risks

- **The eval run's files hash like the release** (`shipped-hash.md`).
  **Passed**: the shipped hash of each of the 15 skills on `main`
  matches its version's security file. Not proved: a release run end to
  end
- **A changed skill's report does not match the release**
  (`changed-skill.md`). **Passed**: the tree of PR #76 gives another
  hash than 1.0.0, and the `v1.0.0` tag gives the same
- **Each old report tested the files committed with it**
  (`old-reports.md`). **Partly**: 13 of the 17 old reports match their
  release, and the four that do not are explained by commits after the
  tag. That each ran on committed files is likely but not proved
- **The run can rewrite the reports without side effects**
  (`verifier-backfill.md`). **Failed** on today's verifier: all 15
  skills count as changed, and five current reports below the threshold
  fail every round. **Passed** with requirement 12: no skill is picked,
  and a changed `SKILL.md` or scenario still is. This run uses
  `bin/kobo` from `main`, without requirement 12, so the backfill is a
  chore pull request merged before approval (requirement 10)
- **A builder can rebuild the hashes from git history**
  (`backfill-values.md`). **Failed** by reading the code: a builder VM
  gets the files at HEAD and no history. Planning computed the 66
  values instead, and the chore pull request writes them
- **The bucket has the older versions' folders**
  (`bucket-versions.md`). **Passed**: the live version menus list
  github-create-pr 1.1.0 and critical-thinking 1.0.0

## Acceptance Criteria

- [ ] A new report holds `shipped_sha256`, also when a scenario did not
      finish
- [ ] With a changed skill on `main` and a newer report of it, the index
      shows the score of the released text. A test covers this for the
      local and the live index
- [ ] A report without `shipped_sha256` does not show
- [ ] A report added later for a released version, such as for a new
      model, shows, also when a scenario has changed since
- [ ] With no security file for the version, no report shows
- [ ] All 33 reports hold `content_sha256` and `shipped_sha256`, from
      the chore pull request merged before approval
- [ ] The index shows the same scores as before, except that
      `create-evals` has no Sonnet 5.5 score
- [ ] A branch that changes only reports of a skill does not pick it
      for the verifier's evals. A changed `SKILL.md` or scenario does
- [ ] A second report that `kobo run` commits for a skill and model
      removes the one the branch added before it, and never one from the
      base
- [ ] `versions.json` holds github-create-pr 1.1.0 with Sonnet 5.5 at
      78, and no other older version
- [ ] The page of github-create-pr 1.1.0 shows 78 in its row and Sonnet
      5.5 on the Benchmarks tab. The page of critical-thinking 1.0.0
      shows no row and no models
- [ ] The list and the latest version's pages are unchanged, apart from
      the scores requirement 11 removes and the model names
- [ ] A report without a label shows as "Sonnet 5.6" on the site
- [ ] The six pages of requirement 19 say which reports count.
      `evals.md` also says that `kobo run` commits reports of unreleased
      text
- [ ] The changelog fragment exists
- [ ] `make ci` passes
