# Risk Test: A Link to #benchmarks Opens the Tab

## The assumption

A plain `<a href="#benchmarks">` in the header opens the Benchmarks
tab. `web/static/js/detail.js` opens the tab that the hash names on
load and on `popstate`. It has no click handler for links and no
`hashchange` listener. Nobody had seen a same-page fragment link fire
`popstate` there.

The test fails if the click changes the address but leaves the
Overview tab open, or scrolls the page.

## What I ran

On 2026-12-29, with Playwright in Chromium, on the live
<https://openkata.dev/skills/clear-writing/>:

1. Put `<a href="#benchmarks" id="risk1">` at the start of
   `.detail-meta`
2. Read the active tab and the scroll position, clicked the link, and
   read them again
3. Went back in the history and read the active tab

## What came back

```json
{"before": "overview", "y0": 0,
 "after": {"tab": "benchmarks", "panel": "panel-benchmarks",
           "url": "https://openkata.dev/skills/clear-writing/#benchmarks",
           "y": 0},
 "back": {"tab": "benchmarks",
          "url": "https://openkata.dev/skills/clear-writing/"}}
```

- The click opened Benchmarks and set the address to `#benchmarks`
- The page did not scroll, because no element has the id `benchmarks`.
  The panel's id is `panel-benchmarks`
- Back changed the address to no hash, but Benchmarks stayed open.
  `openFromHash` returns on an empty hash. A click on a tab followed
  by Back does the same today, so this is not new

## Again in WebKit

The challenge in `grilling.md` pointed out that every browser on an
iPhone runs on WebKit. So I ran the test again in Playwright 1.66.1
with WebKit 27.2, as an emulated iPhone 14 with touch, in both themes.
The script tapped the link in place of clicking it. It also tapped the
third figure link of the row from `phone-row.md`.

```json
{"before": {"tab": "overview", "y": 0},
 "after": {"tab": "benchmarks", "panel": "panel-benchmarks",
           "url": "https://openkata.dev/skills/clear-writing/#benchmarks",
           "y": 0},
 "figureTap": {"tab": "benchmarks", "url": "#benchmarks"}}
```

Both themes gave the same result. A tap on a plain link, and on a
figure link, opened Benchmarks without a scroll.

## What it means for the plan

**Passed in Chromium and WebKit.** The figures can be plain links, and
`detail.js` needs no change. Requirement 5 holds as written.

Not proven: Firefox was not tested. Back to an empty hash leaving the
tab open is out of scope.
