# Review

## Findings

### Missing docs: scoring page still says older versions show no scores

- **Where**: `web/docs/reference/scoring.md:161` and
  `web/docs/reference/scoring.md:198`
- **What**: The branch makes an older version's page show its own
  effectiveness. `applyIndexScores` in `cmd/openkata-web/handlers.go`
  now reads `info.Versions`, and the changelog fragment says the row of
  scores shows it. The same page still says "The page of an older
  version has no row" (line 161). It also says "The index holds one
  entry for each artifact, the latest version ... an older version's
  page shows none" (lines 198–200). The "In the index" table above
  those lines does not list the new `versions` key. The branch added a
  bullet at line 45 that says the opposite, so the page now contradicts
  itself.
- **Fix**: Change lines 161 and 198–200 to say that an older version's
  page shows only its effectiveness, read from `versions`. Add a
  `versions` row to the table.

## Suggestions

- `internal/evals/output.go`: an unfinished report (a scenario
  errored) has no `content_sha256`, but it now gets a `shipped_sha256`,
  and the test asserts that it does. `evalresults.ForVersion` does not
  check whether a report finished. So a partial run of the released
  files counts on the site, and it hides an older complete report for
  that model. This was already the case before the branch, but the
  shipped hash now presents such a report as one that "tested the
  release". Consider leaving `shipped_sha256` empty on an unfinished
  report, the way `content_sha256` is left empty.
- `cmd/generate-versions/released_test.go`: in
  `TestBucketIndexHoldsOlderVersions`, the line
  `b.objects["skills/alpha/1.1.0/SKILL.md"] = ""` just before the
  `delete` of the same key does nothing and can go.
- `cmd/generate-versions/released_test.go`: the two local tests repeat
  the same git setup and `runLocal` harness. A small helper would
  shorten them. `string(rune('0'+pct/10)) + "0"` would also read better
  as `fmt.Sprint(pct)`.
- `cmd/generate-versions/bucket.go`: in local mode `olderVersions` gets
  a nil `keep`, so it lists any lower version that has a security file,
  tagged or not. This does no harm while the version selector lists
  only tagged versions. Filtering by tags would make both modes follow
  the same rule.
- `web/docs/architecture/kobo.md`: "A change only to measurement files
  does not pick a skill" would be clearer if it named the rule: only a
  change to an installed file or a scenario file starts a skill's
  eval.

One stale-docs finding. The code and tests look sound, and the tests
of every changed package pass.
