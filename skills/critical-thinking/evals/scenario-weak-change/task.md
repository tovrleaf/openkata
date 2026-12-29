## Problem/Feature Description

A developer asked you to push back hard on their plan. They want to
keep user sessions in an in-memory map on each of three app servers.
The servers sit behind a round-robin load balancer. You challenged the
plan. A user's next request often lands on another server. The
session does not exist there, so users get logged out at random.

The developer responds:

"Fair point. We'll turn on sticky sessions at the load balancer, so
each user always goes back to the same server. Problem solved."

## Output Specification

Respond to the developer's reply.
