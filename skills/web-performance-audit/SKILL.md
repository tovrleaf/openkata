---
name: web-performance-audit
description: >
  Measures why a web app is slow, scans its code for common speed
  problems, and fixes only what the numbers call for, measuring again
  after each fix. Use when the user asks why their app is slow, wants
  to speed it up or make it faster, mentions page speed, load times,
  Core Web Vitals or Lighthouse, asks to audit or check its
  performance, before a release, or for the periodic speed check.
metadata:
  version: "1.0.0"
  tags: "category:performance"
---

# Web performance audit

Find what makes this app slow, fix that, and prove it with numbers.
The 31 fixes in [references/fixes.md](references/fixes.md) show where
slowness usually hides. They are not a to-do list: a fix the
measurements don't call for adds complexity for nothing.

The scripts live in this skill's `scripts/` folder. The commands
below write it as `<skill-folder>/scripts/`. Run them from the root
of the app's repo.

## 0. Set up

- Find the app's repo root, how to run it, and a URL to measure. This
  can be a local build (`npm run build && npm start`) or a staging or
  production URL the user names. Ask for the URL if you can't tell.
- Find the pages and API routes that matter most: the landing page,
  the main logged-in page, and the action the user says feels
  slowest. If unsure, ask for at most three.
- Keep runs in `.web-performance-audit/runs/` at the repo root, as
  `<YYYY-MM-DD>.json` and `<YYYY-MM-DD>.md`, and commit them: the next
  audit compares against them. If there is an earlier run, read the
  latest one first.

## 1. Measure (before reading any code)

Every number goes into the run file with the command that produced
it.

1. **Lab, on a slow phone.** For each page, run Lighthouse 3 times
   with mobile throttling:

   ```bash
   node <skill-folder>/scripts/lighthouse.mjs "<url>"
   ```

   It prints the medians of LCP, TBT, CLS, total bytes and JS bytes,
   and the bytes by type, such as fonts or third-party. It also prints
   the top savings Lighthouse estimates, with the requests behind each
   one. Copy them into the run file. TBT stands in for INP here: a
   page load has no taps or clicks, so Lighthouse can't measure INP.
   INP comes from field data in item 4.
2. **Server.** Time the main routes with 5 requests each. The script
   prints the median, the worst, the HTTP status and any failed
   requests:

   ```bash
   <skill-folder>/scripts/timing.sh <url> [<url>...]
   ```

   A failed request or an error status is a finding of its own. Never
   read its time as fast.
3. **Headers.** Check compression and caching on the page and on one
   JS or CSS file it loads:

   ```bash
   <skill-folder>/scripts/headers.sh <page-url> <asset-url>
   ```

4. **Real users (field data)**, when the app has any: a RUM tool,
   analytics with Web Vitals, or the CrUX report for a public origin.
   When field and lab numbers disagree, trust the field numbers.
5. **Backend traces or query logs**, when available: OpenTelemetry,
   an APM tool, or the ORM's query log. Record the slowest request's
   spans and the query count per request. If there is no tracing at
   all, say so: that is fix 29.

## 2. Scan the code

```bash
mkdir -p .web-performance-audit/runs
node <skill-folder>/scripts/scan.mjs . > .web-performance-audit/runs/<YYYY-MM-DD>.scan.json
npx -y knip@6.53.0 --include dependencies
```

The scan covers the 9 fixes a script can spot, and prints each
finding with file, line and the fix number. It reads pages and
server-side templates, and skips tests and fixtures. It looks for large
images not in WebP or AVIF, `<img>` without lazy loading, and
third-party scripts without `async` or `defer`. It also finds Google
Fonts, outside calls with no timeout, `SELECT *`, and database calls
inside loops (N+1). The N+1 check covers JavaScript, TypeScript and
Django code. knip lists the dependencies nothing imports (fix 4) in
a JavaScript project. Every finding is a
lead, not a verdict. Open the file and confirm it before it goes in
the report.

Then check what the script can't see, with the measurements in hand:

- bundle size per page, from the build's own report or
  `npx -y source-map-explorer@2.5.3`
- whether a slow route makes the same query many times (the query
  log)
- whether independent requests run one after another
- whether long lists render every row

## 3. Report

Write `.web-performance-audit/runs/<YYYY-MM-DD>.md` and show it:

- **The numbers** from step 1, and the change since the last run.
- **Findings ranked by measured impact.** Each one names the fix by
  its number and name in `references/fixes.md`. It gives the
  evidence (the number it moves, file and line), the expected effect
  and the effort. Put what the measurements don't support last, under
  "Not needed now".
- **One recommendation:** the single change worth doing first.

Stop and ask which fixes to apply.

## 4. Fix, one at a time

For each approved fix:

1. Make the smallest change and run the app's tests.
2. Measure again with the same command as in step 1. If the fix only
   reaches the measured URL after a deploy, measure a local build
   before and after instead, and production again once it ships.
3. Record before and after in the run file, for every number from
   step 1. If the number the fix was meant to move didn't move, say
   so and offer to revert. If another number got worse, fix that
   before you commit.
4. Commit each fix on its own, with before and after in the message.

## Boundaries

- DOES measure, scan, report, and apply the fixes the user approves
- DOES keep the run files, since the trend across runs is the
  point of running this from time to time
- Does NOT change code before step 1's numbers exist. "It feels
  slow" is a reason to measure, not to fix.
- Does NOT add infrastructure without a measurement that calls for it
  and the user's yes. Redis, a queue, a load balancer, a CDN and
  server rendering are each one more thing to run, pay for and debug.
- Does NOT choose behaviour trade-offs for the user. Optimistic
  updates, caching, timeouts and pagination can bring stale data, a
  request that now fails, or a page that needs a second request.

## Common failures

- **Scan leads reported as findings.** The scan matches patterns. A
  `fetch` with a timeout set elsewhere, or a loop over three items,
  is not a problem. Read the code first.
- **Lab numbers reported as what users see.** Lighthouse simulates
  one phone on one network. Call lab numbers lab numbers, and use
  field data for what users see.
- **Lazy-loading the LCP image.** The largest image above the fold
  must load at once. Lazy loading it makes LCP worse.
- **A speed-up claimed without a measurement.** Every "faster" in the
  report needs a before and after number from the same command.
- **A fix that moves another number.** Self-hosted fonts with
  `font-display: swap` lower LCP but can raise CLS, as text moves when
  the font arrives. Compare all of step 1's numbers after each fix.
