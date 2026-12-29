Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and
follow it.

The idea, in the user's words:

eval reports: show a score only for the released skill

Show an eval report on the site only when it tested the released skill.
Today a report of unreleased text can show as the score of the released
version. Agreed with the user on 2026-12-29.

## Why

`kobo run` runs the evals of each skill that a work item changed, and
commits the reports (`evals` in `internal/factory/verify.go`). A report's
`skill_version` is the last released version in the skill's
`CHANGELOG.md`. So a report of the new text carries the old version's
number. After the merge, the site can show it for that version.

It happened in PR #76. Spec 0054 rewrote critical-thinking and added six
reports of the new text, all with `skill_version` 1.0.0. The newest scores
100. The text of 1.0.0 scored about 94 to 98. On 2026-12-29 the live page
of 1.0.0 showed the 100. The 1.1.0 release removes
those six by hand.

It will happen for every skill that kobo changes, from the merge until the
release. `web/docs/reference/evals.md` says to commit a report only when the
skill's files are the released ones. `kobo run` cannot follow that: `make
ci` and the next round need the report.

## What exists now

- `ForVersion` in `internal/evalresults/evalresults.go` picks the newest
  report of each model whose `skill_version` matches. It looks at nothing
  else
- `cmd/generate-versions` calls it for the local index (`main.go:52`) and
  the live one (`bucket.go:76`). `.github/workflows/rebuild-versions.yaml`
  runs on each merge that changes `skills/*/evals/`
- A report's `content_sha256` covers the installed files and the scenarios
  (`EvalContentHash` in `internal/measurements/evals.go`). It cannot be
  compared with the release alone: a scenario may change after a release,
  while the skill stays the same
- 17 of the 38 reports have no hash. They are older, and hold nearly all
  the Sonnet 5.5 scores
- A security file holds `shipped_sha256`, one hash of all files a user
  installs. Each release has one, for its version

## The idea

1. The eval runner also writes `shipped_sha256` into the report, made the
   same way as for the security scan
2. For a version, a report counts only when its `shipped_sha256` is the
   one in that version's security file. `generate-versions` reads both
   from `main`. It needs no git tags, which the workflow's checkout does
   not fetch
3. A newer report that does not count must not hide an older one that does
4. A report without the hash counts as it does today, so no old score is
   lost
5. When the skill is released with the same files, its reports need the
   new version's number. The release runs the evals again after the
   version bump, so nothing changes there

6. Seen on the way: the live page names the model `claude-sonnet-5-6`, where
   it says "Sonnet 5.5" for the older one. The label comes from
   `--model-label`, which these reports lack. Make the label from the ID when
   it is missing, as `TokenModelLabel` in
   `cmd/openkata-web/templates/helpers.go` does for token counts

## Done when

- With a changed skill on `main` and a newer report of it, the index still
  shows the score of the released text. A test covers this for the local
  and the live index
- Old reports without the hash show as before
- A report added later for a released version, such as for a new model,
  still shows, also when a scenario has changed since
- A report without a label shows as "Sonnet 5.6" on the site
- `web/docs/reference/evals.md` and `scoring.md` say which reports count,
  and that `kobo run` commits reports of unreleased text

## Good to know

- `kobo run` and `make ci` use `content_sha256` to see whether a report is
  current. That stays as it is
- The board card "new model: measure evals, tokens and security for every
  skill" changes the reports and the index too. Do not build the two at the
  same time

## Open questions

- 21 reports have `content_sha256` but no `shipped_sha256`. Do they count
  as old reports, or is the new hash added to them once?
- What if a version has no security file? All 15 skills with evals have
  one today
- Do token counts and quality scores have the same fault? They hold a hash
  of `SKILL.md`, and `kobo run` does not write them
- Does `kobo run` keep a report for each round, or only the newest? PR #76
  added six, and only the last one is used
