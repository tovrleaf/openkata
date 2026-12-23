# Grilling: Symbols in kobo run's Log

## Spec

- **Does the `▶` line shorten a long task title, as the brief's example
  ends with `…`?** No. It holds the whole title, and the pane wraps
  it: kobo run writes a file and does not know the pane's width. Added
  to requirement 1
- **Does the text line up when the plan has task 10 or more?** Yes.
  The number is padded to the widest task number of the plan. Added to
  requirement 1
- **Do kobo run's `warning: ` and `error: ` lines get symbols?** Yes,
  `⚠` and `✗`, in kobo run only. A flag error keeps `error: `, as in
  the other commands, and Paint still colors the words in lines of
  other packages. Added requirement 3
- **Does Paint still color a line without a symbol by its words, such
  as `failed` in the eval output?** No. Only the symbol, and `error:`
  or `warning:` at the start of a line. Requirement 6 and the rejected
  approach stand
- **Does kobo watch's last line, `The run ended: …`, get a symbol?**
  No. It is kobo watch's line, not the log's, and its color says the
  result. Requirement 9 stands
- **Where are the symbols explained?** In a `## The run's log` section
  of the Kōbō page, linked from the `kobo watch` row, and in a
  changelog fragment. Not in HERDR.md. Requirements 10 and 11
- **Which symbols for the skipped verification of a resumed run, and
  for the reviewer turned off?** `★` green and `⚠` yellow, as drafted.
  Nothing changed. No branch is left open
- **After round 3: what does `Removed N VMs a stopped run left.` get?**
  `⚠`, yellow. The spec gave it no symbol, but the docs said every line
  has one. So the fixes of rounds 2 and 3 went back and forth. A run
  that left VMs was killed, which is worth noticing. Requirement 2
  gives the line `⚠`, and requirement 4 no longer names it
