# Risk test: force with a lease to a URL

Run on 2026-12-26 with git 2.54.0, against a bare scratch repository by
a `file://` URL. The app pushes to a URL in the same way: the lease is
checked in the client, against the refs the remote advertises.

## What would prove it wrong

Any of these: a lease with an explicit hash does not refuse a moved
branch. An empty lease does not refuse a branch that exists. A lease
with the right hash refuses a rewritten branch.

## What ran

`git push --force-with-lease=refs/heads/feat:<hash> <url> feat`, for:

- A: `feat` not on the remote, empty hash
- B: the remote at `<old>`, the branch amended, lease on `<old>`
- C: `feat` on the remote, empty hash
- D: the remote moved past `<old>`, lease on `<old>`
- E: a plain `--force-with-lease`, with no tracking ref for the URL

## What came back

- A and B: exit 0
- C, D and E: exit 1, with `! [rejected] feat -> feat (stale info)`

## What it means

**Passed.** The lease of requirement 20 works with the hash fetched
just before the push. It works with an empty hash for a branch that is
not on `origin`. A plain lease does not work for a URL, as the
Background says. A refused lease shows as `(stale info)`. kobo
looks for it to give the message of requirement 21

Round 3's reviewer found that a hash read from `origin` just before
the push makes the lease refuse nothing. Case D shows a refusal only
because the hash was older than `origin`. So requirement 20 now takes
the hash from `refs/remotes/origin/<branch>`, what kobo last saw
