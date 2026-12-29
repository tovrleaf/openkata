# Grilling: Eval Reports: Show a Score Only for the Released Skill

## Spec

- **What are `content_sha256` and `shipped_sha256`?** The first covers
  the installed files and the scenarios, and says whether a report is
  current. The second covers only the installed files, as the security
  file records them for each release, and says whether a report tested
  a release. Added both to the Background
- **Why two hashes, not one?** They answer two questions. A changed
  scenario must make a report stale, but must not stop a report from
  matching the release. A hash cannot be split later. Kept both, and
  added "One hash instead of two" to the rejected approaches
- **With the backfill, should a report with `content_sha256` but no
  `shipped_sha256` still count?** The user went further: every report
  gets both hashes, rebuilt from the commit that added it, and a report
  without `shipped_sha256` never counts. A check of the 17 old reports
  found a fault that shows today. The Sonnet 5.5 report of
  `create-evals` 1.0.0 tested text never released. Rewrote requirements 3 to 11, and
  replaced the rejected approach "Leave the 16 hashed reports without
  `shipped_sha256`" with "Count a report without `shipped_sha256` by
  `skill_version`"
- **Which docs change?** The user asked for the docs too. Requirement 14
  now names six pages in `web/docs/`. The ADRs in `docs/adr/` are
  records and stay
- **`create-evals` loses its Sonnet 5.5 score of 100. Accept it?** The
  user wants history: each version shows the results run against it.
  The report tested text that no version shipped, so it shows nowhere.
  Its file stays in git. Nothing changed in requirement 11
- **Does `main` already show the newest model's score on the list and
  the page?** Rebased onto `main`: spec 0055 did both, for the latest
  version. It left out an older version's scores, and `ModelLabel`
  still falls back to the ID. The user put the older versions in this
  spec. Added requirements 13 to 16, and moved the name fix to
  `ModelLabel` (requirement 17)
- **What does the row of an older version show?** Only the
  effectiveness. Quality, security and tokens stay on the latest
  version. Added to requirement 15 and to the out of scope list

## Risks

- **Does rewriting 33 reports have side effects?** Yes: the verifier
  picks every skill with a changed file, and five current reports below
  the threshold would fail each round. The user chose to ignore
  report-only changes. Added requirement 12 and the risk test in
  `verifier-backfill.md`
- **Can a builder rebuild the hashes from the commits?** No: a builder
  VM gets the files at HEAD without history. Planning computed the
  values into `backfill-values.md`, and requirement 10 has the task copy
  them. Added the risk
- **Does requirement 12 protect this spec's own run?** No. `kobo
  approve` builds `bin/kobo` from `main`, so the run uses today's
  verifier. The backfill would then fail five reports each round. The
  backfill cannot wait until after the merge either, since a report
  without `shipped_sha256` never counts. The user chose a chore pull
  request, `chore/eval-report-hashes`, merged before approval. Changed
  requirement 10, the risk and the acceptance criteria
