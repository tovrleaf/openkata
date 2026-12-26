### Added
- `kobo number` reserves spec numbers on the `specs-index` branch,
  so it no longer scans every branch
- The board: with `factory.board` set, kobo keeps a card for each work
  item on a GitHub Projects board
- `kobo board add` puts an older spec on the board, and `kobo new
  --card` starts a work item from a Backlog card
- `kobo run` writes `usage.json` with the tokens and cost of the run
- The [Kōbō page](https://openkata.dev/docs/architecture/kobo/) explains
  the numbers branch, the board and the figures

### Changed
- `kobo number` pushes `specs-index`, not the work branch
