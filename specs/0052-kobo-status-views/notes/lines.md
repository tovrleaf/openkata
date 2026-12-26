# Five lines in a 5-row pane

Run on 2026-12-26, in the throwaway space of `resize.md`, after the
resize left the status pane at 5 rows and 81 columns.

## What I ran

`hc send` typed this into the status pane's shell, and 2 s later `hc
read` printed its screen, with no history:

```bash
clear; printf 'L1 title\nL2 head\nL3 row\nL4 stop\nL5 board'; sleep 30
```

## What came back

The screen held the five lines, `L1 title` to `L5 board`, and nothing
else. The cursor stayed at the end of the fifth line.

## What it means for the plan

Requirement 7 holds: with no newline after the last line, a round of
5 lines fits a 5-row pane, title included.
