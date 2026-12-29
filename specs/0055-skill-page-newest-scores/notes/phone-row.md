# Risk Test: The Header Row on a Phone, as Links

## The assumption

The list's four figures, each wrapped in `<a href="#benchmarks">`, fit
in the skill page's header. On a 390 px phone they take their own
full-width row, wrap between figures, and keep their colors in light
and dark mode. The list only ever rendered them as spans, so the
site's link color, hover and focus styles had never applied to them.

The test fails if any of these happens:

- the page scrolls sideways
- a figure breaks across lines
- the row overlaps another part of the header
- a figure takes the link color in place of its own

## What I ran

On 2026-12-29, with Playwright in Chromium, on the live
<https://openkata.dev/skills/clear-writing/>, in the `japandi` (light)
and `indigo` (dark) themes, set through `localStorage.theme`:

1. Fetched `/skills/` and took clear-writing's
   `.artifact-summary-right`. Put each `.artifact-score` in an
   `<a href="#benchmarks" class="detail-score-link">`. Then put the
   links, each with its separator, at the start of `.detail-meta`
2. Added this CSS:

   ```css
   .detail-meta { display: flex; flex-wrap: wrap; align-items: center;
                  column-gap: 0.5ch; }
   .detail-score-link { text-decoration: none; white-space: nowrap; }
   .detail-score-link:hover .artifact-score { text-decoration: underline; }
   @media (max-width: 768px) {
     .detail-meta { grid-row: 4; grid-column: 1 / -1;
                    justify-content: flex-start; text-align: left;
                    gap: var(--space-xs) var(--space-md); }
     .detail-header .artifact-tags { grid-row: 5; }
   }
   ```

3. At 390 × 844, read the page width, each link's line count and the
   computed colors. Then focused the first link, hovered the third and
   took screenshots, and took one more at 1280 px

## What came back

| | Light | Dark |
|---|---|---|
| Page width / viewport | 390 / 390 | 390 / 390 |
| Lines per link | 1, 1, 1, 1 | 1, 1, 1, 1 |
| Color of the `<a>` | `rgb(212, 43, 30)` | `rgb(212, 43, 30)` |
| Color of each figure | `rgb(107, 107, 107)` | `rgb(160, 160, 160)` |
| Shield color | `rgb(245, 224, 59)` | `rgb(255, 241, 118)` |
| Focus outline | `auto 1px` | `auto 1px` |

- The first try put the row in grid row 4 without moving the tags, and
  the two overlapped. With the tags in row 5, the row sits between the
  version menu and the tags: `98%  [shield]  2.0k tok  100%  20 ↓` on
  one line, `.tar.gz` on the next
- The `<a>` has the link red, but each figure's own class sets its
  color, so no figure shows red. The shield keeps its band color, as
  the list shows it in each theme
- Hover underlines the figure, and keyboard focus draws an outline
- At 1280 px the row stays on one line under the name, with the `|`
  separators, followed by the downloads and `.tar.gz`

## Again in WebKit

The same injection and CSS, in Playwright 1.66.1 with WebKit 27.2, as
an emulated iPhone 14 (390 px, touch). This run also checked the
token warning. It added `artifact-tokens--warn` to the token figure
inside its link. Then it compared that color with a warning span
outside any link.

| | Light | Dark |
|---|---|---|
| Page width / viewport | 390 / 390 | 390 / 390 |
| Lines per link | 1, 1, 1, 1 | 1, 1, 1, 1 |
| Color of each figure | `rgb(107, 107, 107)` | `rgb(160, 160, 160)` |
| Shield color | `rgb(245, 224, 59)` | `rgb(255, 241, 118)` |
| Warning, inside a link | `rgb(212, 43, 30)` | `rgb(255, 107, 107)` |
| Warning, outside a link | `rgb(212, 43, 30)` | `rgb(255, 107, 107)` |
| Row bottom / tags top | 331 / 343 | 331 / 343 |

The numbers match Chromium's. The warning keeps its color inside a
link. In the dark theme its color differs from the link red, so the
figure's class wins over the link. The row ends 12 px above the tags,
so they do not overlap.

## What it means for the plan

**Passed after one change, in Chromium and WebKit.** On a phone the
tags move to grid row 5, under the row of figures. Requirement 16 says
so. The token warning keeps its color inside a link, as long as the
class stays on the figure's own span. Requirement 20 tests that.

Not proven:

- Only clear-writing, which has all four figures and short ones
- Firefox was not tested
- The CSS here is a sketch. The build writes its own, so the built
  page needs a look on a phone, in both themes, before the merge
