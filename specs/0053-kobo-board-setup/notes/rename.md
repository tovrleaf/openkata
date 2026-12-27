# A rename keeps the values

## What ran

`notes/risk.py` on the scratch project. It made a single select field,
Size, with options S and M, and set a card to M. Then
`updateProjectV2Field` renamed the field to Depth.

## What came back

```
before ('M', '58a84a80')
after rename: Size None Depth ('M', '58a84a80')
```

## What it means

**Passed.** The field keeps its ID, its options and each card's value
under the new name. Requirement 4 holds. Not tried: a rename on the
Kanban template's own Size field, which the API cannot make. It is a
field like any other in the schema.
