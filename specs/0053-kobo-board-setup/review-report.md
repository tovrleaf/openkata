# Review

## Findings

None.

## Suggestions

- `internal/board/setup.go`: `Plan.Apply` is only called from tests.
  `boardSetup` in `cmd/kobo/board_setup.go` runs its own loop over
  `plan.Changes` that does the same thing and also prints each step.
  Either have `boardSetup` use `Apply`, perhaps with a callback that
  prints, or remove `Apply` and have the tests loop over the changes.
- `cmd/kobo/board.go:106`: the "already has a card" check lists the
  four `Value` pointers by hand, which repeats the unexported
  `Value.empty`. In practice the check means "Find matched by Spec
  number". An exported `Value.Empty()`, or having `Find` say how it
  matched, would be easier to read and could not drift from `empty`.
- `internal/factory/card.go`: before this branch, a card someone
  deleted from the board came back on the next sync. Now kobo warns
  "not on the board yet; keeping its ID" until the card file is 10
  minutes old. A sync can also take over a draft card titled
  `NNNN · …` that has no Spec. Neither change is in
  `web/docs/architecture/kobo.md` or the changelog fragment. A
  sentence on each would explain the warning to a user who sees it.
- `web/docs/architecture/kobo.md`: "Run again, it finds that card by
  its title" holds only when an earlier fill failed before it wrote
  Spec. After a run that worked, `kobo board add` stops with
  "already has a card". Saying that would match what the command
  does.
- `internal/factory/card.go`: `stripControl` drops only C0 control
  characters, below 0x20. DEL and the C1 range get through, though
  its comment says "the control characters". Either drop every
  `unicode.IsControl` rune except newline and tab, or make the
  comment say C0.
- `internal/board/gh_setup.go`: the `createProjectV2View`,
  `updateProjectV2View` and `updateProjectV2Field` (with option `id`)
  calls are tested only against a fake `gh`, which checks the strings
  kobo sends. Run `kobo board setup` once against a scratch project
  before merging, to confirm that GitHub's schema accepts them and
  that option IDs survive an update.
- `cmd/kobo/board_setup.go`: `BoardLayout.Repo` is set to
  `tovrleaf/openkata` but always replaced with the origin remote's
  repository. Leaving it `""` in `layout.go` would show that the repo
  comes from the remote.
- `internal/factory/card_test.go`: `TestSyncCardGoneID` covers the
  10-minute path only with `create` true. A case with `create` false
  would cover the "no card … run kobo board add" branch after the
  10 minutes.

No blocking findings: the setup plan, the Spec-first fill and the
card-ID handling are correct, and the tests pass. The suggestions
cover docs, a duplicated helper and live-API checks.
