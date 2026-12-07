# The 31 fixes

Where slowness usually hides, in five groups. Each says how to tell it
applies: the evidence the audit needs before recommending it. `scan`
marks what `scripts/scan.mjs` looks for.

## What the page loads

1. **Save images as WebP or AVIF.** Applies when: Lighthouse lists
   "Improve image delivery", or large PNG/JPEG files ship (scan). Files
   are usually 25–35% smaller.
2. **Serve static files from a CDN.** Applies when: assets come from the
   app server, far from users (high TTFB on assets in `headers.sh`).
3. **Compress with Brotli or Gzip.** Applies when: no `content-encoding:
   br` or `gzip` on HTML, JS or CSS (`headers.sh`). Large text files
   shrink by up to 70–90%.
4. **Remove packages you don't use.** Applies when: dependencies
   nothing imports (`npx -y knip@6.53.0 --include dependencies`), or a
   large library for one function.
5. **Load third-party scripts async.** Applies when: a `<script src>`
   from another origin has no `async` or `defer` (scan), or Lighthouse's
   "3rd parties" or "Render-blocking requests".
6. **Ship only each page's JavaScript.** Applies when: one large bundle
   on every page, Lighthouse's "Reduce unused JavaScript".
7. **Let the browser keep static files.** Applies when: hashed assets
   lack a long `cache-control: max-age` (`headers.sh`, or Lighthouse's
   "Use efficient cache lifetimes").
8. **Self-host fewer fonts.** Applies when: fonts load from
   fonts.googleapis.com (scan), or many font files or weights load.
   Self-hosted fonts load faster. Serve only the subsets the pages
   use, and preload the body font so text doesn't move (CLS).

## What the user sees

9. **Show skeletons while data loads.** Applies when: a blank or
   spinner-only screen while data loads, layout shifts (CLS) when it
   arrives.
10. **Search only once typing stops (debounce).** Applies when: a
    request per keystroke in search or autocomplete (scan: fetch in
    `onChange`/`onInput` handlers).
11. **Stream AI answers as they come.** Applies when: the app waits for
    a whole model reply before showing it.
12. **Show edits before the server OKs (optimistic UI).** Applies when:
    a like, toggle or edit waits for the round trip. Trade-off: roll
    back on failure.
13. **Load images as users scroll (lazy loading).** Applies when:
    below-the-fold `<img>` without `loading="lazy"` (scan). Never
    lazy-load the LCP image.
14. **Render on the server or at build.** Applies when: client-side
    rendering with a slow LCP on content that doesn't change per
    request. A trade-off, not a sure win.
15. **In long lists, draw visible rows (virtualization).** Applies when:
    lists of hundreds of rows rendered at once, slow scrolling, a high
    INP.
16. **Don't redraw what didn't change.** Applies when: the React
    Profiler shows components re-rendering with the same props, a high
    INP. `memo` is an optimization, not a guarantee.

## Server and API

17. **Don't fetch the same data twice.** Applies when: the same request
    twice per page load (the network panel, the server's access log).
18. **Send big results a page at a time.** Applies when: a list endpoint
    returns everything, or a large JSON response.
19. **Run slow jobs in the background.** Applies when: a request waits
    on email, image processing, reports or third-party calls the user
    doesn't need the answer of.
20. **Time out every outside API call.** Applies when: `fetch` or
    `axios` calls to other services without a timeout (scan). It caps
    the worst case, and is mostly about not hanging.
21. **Send independent calls together.** Applies when: sequential
    `await`s whose calls don't depend on each other (a trace shows them
    back to back). Use `Promise.all`.
22. **Load-balance across app copies.** Applies when: one instance runs
    out of CPU or memory under real traffic. Needs stateless processes
    first.

## Database

23. **One query per list, not per row (N+1).** Applies when: the query
    log shows the same query once per row, or a database call inside a
    loop (scan).
24. **Keep your most-read data in Redis.** Applies when: the same
    expensive read repeats for many users and can be a little stale.
    Trade-off: invalidation.
25. **Index the columns you filter on.** Applies when: `EXPLAIN` shows a
    sequential scan on a large table for a frequent query. Indexes slow
    writes.
26. **Run servers next to your database.** Applies when: each query
    costs a cross-region round trip (app and database in different
    regions).
27. **Select only the columns you use.** Applies when: `SELECT *` or
    full-row ORM loads on wide tables (scan).
28. **Reuse database connections (pooling).** Applies when: a new
    connection per request, connection errors under load, serverless
    functions without a pooler.

## Measure (first, and after every fix)

29. **Trace requests with OpenTelemetry.** Shows which step of a slow
    request takes the time. With no tracing at all, a `Server-Timing`
    header with the slow calls and a cold-start mark is a first step.
30. **Measure speed on your real users.** Field data: real devices,
    networks and places.
31. **Test on slow phones and networks.** Lighthouse's mobile
    throttling, DevTools' CPU and network throttling.
