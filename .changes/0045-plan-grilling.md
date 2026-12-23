### Changed
- `make ci` runs shellcheck on every tracked shell script, in a new
  `scripts` check. The warnings it found are fixed
- The planner grills a spec by its depth before you approve it, and
  `kobo approve` checks the record of that session in `grilling.md`
