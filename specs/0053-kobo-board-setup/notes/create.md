# Writes go through right after Create

## What ran

`notes/risk.py` ran five times on the scratch project. Each time it
created a draft card with `addProjectV2DraftIssue` and read the item
list once. Then it wrote Spec and Status to the returned ID with
`updateProjectV2ItemFieldValue`. Then read the list every 0.5 s until
the item shows, for up to 2 minutes.

## What came back

```
item 0: create 0.7s, listed right after create: False, writes: ok by 3.0s, in Items at: 3.7s
item 1: create 0.8s, listed right after create: False, writes: ok by 3.0s, in Items at: 3.7s
item 2: create 0.6s, listed right after create: False, writes: ok by 2.5s, in Items at: 3.2s
item 3: create 0.7s, listed right after create: False, writes: ok by 2.7s, in Items at: 4.5s
item 4: create 0.8s, listed right after create: False, writes: ok by 3.1s, in Items at: 4.1s
```

Each card held its Spec and Status afterwards.

## What it means

**Passed.** No new card was in the list right after `Create`, which is
the bug. Writes to the new ID worked every time, before the list showed
it. The list showed each card 3 to 5 s after it was created, far below
the 10 minutes of requirement 13.

Not proved: the lag on a busy GitHub, or on a board with many more
items than five. The fix does not need the list. Only requirement
13's 10 minutes depends on the lag, with a wide margin.
