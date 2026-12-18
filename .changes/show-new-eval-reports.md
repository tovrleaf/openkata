### Added
- An eval report merged to `main` for a skill's current version shows on
  the site without a new release. Merging it rebuilds the index
- Publishing a skill reads the reports on `main` too, so it keeps the
  reports added to other skills after their release

### Changed
- The newest model comes first in a skill's benchmarks and in the
  [skills list](https://openkata.dev/skills/)
- Each model's scenarios are in a tab of their own on the Benchmarks
  tab. The newest model's tab is open when the page loads
- The
  [quality score](https://openkata.dev/docs/reference/scoring/#quality-score)
  is in a table like the effectiveness scores, with the Tessl logo before
  its name
- Claude models have the Claude icon before their name
- The [skills list](https://openkata.dev/skills/) shows each skill's
  quality score and its best effectiveness score before the download
  count, each with the logo of its source. Hover a score to see what it
  measures

### Fixed
- The search reads the live index, so it lists every released skill. It
  read a copy built into the site, which was out of date and left out
  [clear-writing](https://openkata.dev/skills/clear-writing/)
