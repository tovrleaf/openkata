# Review

## Findings

None.

## Suggestions

- `cmd/openkata-web/handlers.go:673`: after this change, production
  code no longer calls `newestModelFirst`. Only
  `TestNewestModelFirst` in `handlers_test.go` uses it, so that table
  tests a function the site does not run. Pass the table through
  `benchmarkModels(models, "")` and delete `newestModelFirst`. Then the
  version-order cases test the order that the list and the page
  actually use.
- `cmd/openkata-web/handlers.go:647`: the `a != b` guard in the
  `order` closure is never false, because map keys are unique. Leaving
  it out would make the tie-break easier to read.
- `web/static/css/style.css:1330`: on phones, the middle-dot
  separators now apply to every `.detail-meta` and `.artifact-summary`,
  so the rule and profile pages and lists change too. Before, phones
  hid every separator. This matches the changelog's wording, but no
  test or doc mentions the rule and profile pages. Look at them on a
  phone-width screen before merging.
- `cmd/generate-versions/main.go:175`: `runS3` now stops the upload
  when `openkata.yaml` fails to load. That is safer than writing an
  index with no `eval_model`. It also means a bad factory setting now
  blocks the index rebuild that `rebuild-versions.yaml` starts on every
  `openkata.yaml` change. A comment there could say that this is
  intended.

No findings. `go test` passes for `cmd/openkata-web/...`,
`cmd/generate-versions` and `internal/versionindex`, and there are four
suggestions that do not block the pull request.
