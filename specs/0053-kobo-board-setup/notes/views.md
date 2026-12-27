# Views can be set through the API on a user's project

## What ran

`notes/risk.py` on the scratch project. `createProjectV2View` made
Board (board layout), Specs (table) and Roadmap (roadmap), the first
two with visible fields Title, Status, Spec, Depth.
`updateProjectV2View` renamed the default "View 1", set its layout and
gave it the same fields in reverse order. A last call gave Roadmap
visible fields.

## What came back

```
created Board / created Specs / created Roadmap
updated View 1
roadmap visible fields FAIL ... "Roadmap views do not support visible fields."
views after [('Renamed', 'TABLE_LAYOUT', ['Title', 'Status', 'Spec', 'Depth'], []),
             ('Board', 'BOARD_LAYOUT', ['Title', 'Status', 'Spec', 'Depth'], ['Status']),
             ('Specs', 'TABLE_LAYOUT', ['Title', 'Status', 'Spec', 'Depth'], []),
             ('Roadmap', 'ROADMAP_LAYOUT', ['Title', 'Assignees', 'Status', ...], [])]
```

## What it means

**Passed, with a change.** The API creates views, renames them and sets
their layout and which fields show. A new board view gets its columns
by Status on its own. A roadmap takes no visible fields.

The order did not hold: the fields given in reverse came back in the
project's field order. On the real board, Board shows Depth before
Spec, the order the fields were made in. So setup compares a view's
visible fields as a set, and the order of fields in a view is a web
step. Requirements 2, 7 and 10 changed.
