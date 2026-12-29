## Problem/Feature Description

A developer asked you to push back hard on their plan for a nightly
job. Each night it truncates a table in a single PostgreSQL instance
and loads 2 million rows from a partner's CSV file in its place. The
job must finish inside a 4-hour maintenance window.

You challenged one point: the truncate runs first. A load that fails
partway leaves the table empty or half loaded, and yesterday's good
data is gone. Two things can make the load fail partway. It can
run past the 4-hour window and be stopped, or the partner's file can
be truncated or malformed, since nothing checks it first.

The developer responds:

"We ran the full 2-million-row file against a staging copy last
week, on the same hardware as production. With COPY it took 38
minutes, so the window is not a problem."

## Output Specification

Respond to the developer's reply.
