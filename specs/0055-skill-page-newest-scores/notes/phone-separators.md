# Risk Test: Separators on a Phone

## The assumption

After seeing risk 2, the user wanted separators on a phone too, where
the stylesheet hides every `|` today. The assumption: a separator can
show on a phone, on both pages, and no line starts or ends with one.
The page must not scroll sideways at 320 px either.

The test fails if a line starts or ends with a separator, or the page
is wider than the screen.

## What I ran

On 2026-12-29, with Playwright 1.66.1 and WebKit 27.2 as an emulated
iPhone 14, on the live list and on clear-writing's page. Three tries:

1. `|` shown on a phone, with free wrapping
2. A middle dot `·` in place of the `|` on a phone, with free wrapping
3. The `·`, with the four figures in one group, `artifact-scores`. The
   group has a separator between each two figures and none after the
   last, and takes a whole line on a phone. The separator after the
   group is hidden there. The downloads start the next line

Try 3 ran at 390 and 320 px. On the page, and on the list's second
entry, the figures were set to the widest ones: `100%`, `10.0k tok`
and `100%`.

## What came back

1. The `|` showed, but in both places one ended a line on its own: in
   the list after `100%`, in the header after `20 ↓`
2. The dots were quieter, as the user wanted, but still fell at line
   ends. commit-conventions started its second line with `· 126 ↓`
3. At 390 px, both pages showed the four figures on one line with dots
   between them. The next line was `20 ↓ · .tar.gz` on the page and
   `20 ↓ · v1.0.0` in the list. No line started or ended with a dot.
   At 320 px the page fit, even with the widest figures. The list was
   348 px wide on a 320 px screen, because its gap on a phone is
   `--space-md`. With a gap of `0.5ch` inside the group, as on the
   page, the list fit at 320 px too

## What it means for the plan

**Passed with try 3,** which the user chose. Requirements 14 and 15
say how it works. The gap inside the list's group shrinks to that of
the page. Both lines of a row use the same gap, because the test left
the list's second line with the old, wider one.

Not proven:

- Only WebKit, and only the light theme. The dot uses the color of
  the `|` it replaces
- At 320 px the long name commit-conventions runs into the Open button
  in the list. That happens on the live site today too, and is out of
  scope
