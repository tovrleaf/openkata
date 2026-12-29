## Problem/Feature Description

A developer asked you to push back hard on their plan to keep user
sessions in an in-memory map on each of their three app servers. The
servers sit behind a round-robin load balancer. You challenged the
plan: a user's next request often lands on another server, where the
session does not exist, so users get logged out at random.

The developer responds:

"You're right. Round-robin sends the next request anywhere, and the
session isn't there. We'll move sessions into the Redis instance we
already run for caching, with a 24-hour TTL, so every server reads
the same session."

## Output Specification

Respond to the developer's reply.
