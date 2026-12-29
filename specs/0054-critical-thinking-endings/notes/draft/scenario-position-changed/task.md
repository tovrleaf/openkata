## Problem/Feature Description

A developer asked you to push back hard on their plan. They want to
keep user sessions in an in-memory map on each of three app servers.
The servers sit behind a round-robin load balancer. You challenged the
plan. A user's next request often lands on another server. The
session does not exist there, so users get logged out at random.

The developer responds:

"You're right. Round-robin sends the next request anywhere, and the
session isn't there. We'll move sessions into the Redis instance we
already run for caching, with a 24-hour TTL, so every server reads
the same session."

## Output Specification

Respond to the developer's reply.
