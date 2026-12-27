# Option IDs survive

## What ran

`notes/risk.py` on a scratch project, "kobo setup test" (private,
number 2 of tovrleaf, deleted after), on 2026-12-27. The new project's
Status had Todo, In Progress and Done. One card was set to Done.

`updateProjectV2Field` got every existing option with its `id`. Todo
got a new color and description. A new option, Added, went second in
the list, with no `id`.

As a control, the same call ran again with the same names but no
`id`s.

## What came back

```
options before [('Todo', 'f75ad846'), ('In Progress', '47fc9ee4'), ('Done', '98236657')]
options after  [('Todo', 'f75ad846', 'PURPLE', 'changed description'), ('Added', '43a99f21', 'RED', 'new'), ('In Progress', '47fc9ee4', ...), ('Done', '98236657', ...)]
item0 Status after ('Done', '98236657')
control, no ids: options [('Todo', '3a2b4e31'), ('Added', '017bdaa5'), ('In Progress', '06c49a51'), ('Done', '3dcddb27')] item0 Status None
```

## What it means

**Passed.** With each option's `id`, the IDs stay, the card keeps
Done, and the new option goes where the list puts it. Color and
description change in place. Without `id`s, every option gets a new
ID and the card loses its Status, even with the same names. Setup must
send the `id` of every option that exists, as requirement 6 says.
