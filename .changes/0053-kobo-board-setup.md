### Added
- `kobo board setup [--dry-run]` sets up the board's fields and views
  from kobo's layout. It asks before it deletes, and prints the web
  steps left
- A Run time (minutes) field on the card, the sum of the jobs' time

### Fixed
- A new card is no longer left without its fields or made twice, and
  `kobo board add` no longer makes a second card
