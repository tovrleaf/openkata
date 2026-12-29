# Retire the v1 Webhook Endpoint

## Summary

Partners post events to us at `/webhooks/v1` or `/webhooks/v2`. All
partners were asked to move to v2 by the end of last quarter. We want
to delete the v1 endpoint and its handler code, about 4,000 lines.

## Evidence that v1 is unused

We checked the last 7 days of access logs and saw no v1 traffic. Every
partner request in that window went to v2.

## What v1 handles

Partners send v1 events for refunds, disputes and the monthly
settlement report. v2 handles the same event types.

## Plan

1. Put the v1 handler behind the flag `wh_old_off`, set to on
2. Delete the endpoint and its code in the same sprint

## Communication

A line in the next changelog.
