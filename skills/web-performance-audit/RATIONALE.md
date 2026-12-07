# Rationale

web-performance-audit finds what makes a web app slow, fixes that, and proves
each fix with a number measured before and after.

## Why it measures before reading code

Code shows many things that could be slow. Only measurements show
which of them users wait for. An agent that reads code first fixes
what looks wrong, and often leaves the real cause alone. Numbers
taken first also give every later fix something to beat.

## Why the 31 fixes are a map, not a checklist

Every fix has a cost: more code, more moving parts, or a trade-off in
behaviour. A fix the numbers don't call for pays that cost for
nothing. Each fix in the list says what evidence it needs, so the
agent can tell when it applies and when it doesn't.

## Why a script scans and the agent confirms

A script finds patterns quickly and the same way every time. But a
pattern is not always a problem. A `fetch` can have its timeout set a
few lines further down, and a loop can run over three items. The script
reports leads, and the agent reads the code before any lead goes in
the report.

## Why the scripts have no dependencies

The skill runs on apps it has never seen, in any stack. The shell
scripts need only bash and curl, and the scan needs only Node.js. A
missing package would stop the audit before it starts.

## Why the tools are pinned

Lighthouse, knip and source-map-explorer run through `npx`. Without a
version, each run downloads and executes whatever npm has that day.
The pinned versions run the same code every time, and
`lighthouse.mjs` keeps reading the audit IDs it was written for. A
newer version comes in on purpose: bump the pin, run the audit once,
and release the skill with a changelog entry.

## Why failed requests are counted, not timed

A request that fails often fails fast. Timing it would make the
broken route look like the fastest one. The timing script shows
failures and error statuses in their own columns, and leaves them out
of the medians.

## Why it fixes one change at a time

When several fixes land together, nobody can tell which one moved the
number. Nobody can tell which one broke something either. One fix
per commit, measured before and after, keeps each change easy to
judge and to revert.

## Why infrastructure needs the user's yes

Redis, a queue, a CDN or server rendering can each fix a real problem.
Each is also one more thing to run, pay for and debug, for as long as
the app lives. That trade is the user's to make, and only once a
measurement shows the problem is there.

## Why runs are kept

One audit shows where the app stands. Several show whether it is
getting faster or slower, and which release changed it. The run files
make that trend visible without any extra tool. They are committed
with the code, so the next audit finds them on any clone. Each fix's
commit then sits next to the numbers that called for it.
