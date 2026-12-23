# Colors in a tabwriter table

Run on 2026-12-23 with the Go that `go.mod` names, in the scratchpad.

## What I ran

A small Go program printed a table with `text/tabwriter`, as
`PrintStatus` does. Two cells held ANSI colors, `\x1b[31m` and
`\x1b[32m`, each wrapped in `tabwriter.Escape` (`\xff`). It printed the
table twice: once with no flags, once with `tabwriter.StripEscape`.
The last column was `|`, to show where columns end. I read the raw
output with `cat -v`.

## What came back

```text
BRANCH         PHASE            PR                |
a              ^[[31mfailed^[[0m  ^[[32m#1 open^[[0m  |
longer-branch  planning         -                 |
```

That is the `StripEscape` table. The column widths count the escape
codes as text: `^[[31mfailed^[[0m` counts as 15 characters, so the
column is 17 wide. A terminal shows `failed` as 6 characters, so the
`|` of the colored row is 9 columns to the left of the others. Without
`StripEscape` the `\xff` bytes are printed too.

## What it means for the plan

- `tabwriter` cannot line up colored cells. **Failed**, and the plan
  changed. `PrintStatus` works out each column's width from the plain
  text. It pads each cell to that width and colors the padded text.
  The padding may sit inside or outside the color codes, as long as it
  is counted from the plain text
- The table without color must stay as it is now, byte for byte, so
  the tests of `kobo status` and of piped output do not change
