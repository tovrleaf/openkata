# Review

## Findings

None.

## Suggestions

- `internal/factory/verify.go`: `dropBranchReports` removes every
  report of the eval model that the branch added, except the newest.
  Suppose a branch adds a report of the released files on purpose and
  also edits the skill. The verifier's new report then deletes the
  released one, and after the merge that model has no score on the site
  until the next release. To avoid this, remove only the reports that
  earlier verifier rounds committed, or keep the reports whose
  `shipped_sha256` matches the version's security file.
- `web/docs/architecture/kobo.md`: the Verify step does not say that
  each new eval round deletes the reports of the earlier rounds and
  keeps one report per branch. A reader of the branch history will see
  those deletion commits, so one sentence explaining them would help.
- `internal/evals/output.go`: a report with a scenario that did not
  finish now has a `shipped_sha256`, and `TestWriteJSONOutputUnfinished`
  asserts it. On the site, such a report can count as the release's
  score. Older code counted these reports too, and `kobo run` stops on
  them. But a report written by hand with `make eval-local` could still
  show a partial score. Consider skipping unfinished reports in
  `evalresults.ForVersion`, or leaving their shipped hash empty.
- `cmd/generate-versions/main.go`: local mode calls `olderVersions`
  with no filter. So it lists every version below the latest that has a
  security file, even a version that was never tagged. The bucket mode
  checks the version list. Filtering by the tags `runLocal` already
  reads would make the two modes agree.
- `cmd/generate-versions/released_test.go`: the two local tests copy the
  same `git init`/`commit`/`tag` loop and the `runLocal` output setup.
  A small helper would shorten them.
- `internal/evalresults/evalresults_test.go`: the case "a new model
  counts after a scenario changed" checks model `m`, and its real check
  sits after the table loop. Moving that check into the case, or into a
  separate test, would make the test easier to read.

The branch builds, the tests of all changed packages pass, every
committed report has a `shipped_sha256`, and I found no blocking issues.
