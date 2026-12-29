# The eval run's files hash like the release

## What ran

A program in a scratch module ran on each of the 15 skills with evals,
in the working tree of `main` at 69f9cae. The module is
`github.com/tovrleaf/openkata/scratch`, with a `replace` to the
worktree. The program called `measurements.Shipped(dir, "")` and
`measurements.ShippedHash`. It compared the
result with the `shipped_sha256` of `measurements.SecurityFor` for the
version in the skill's frontmatter. This is how requirement 1 makes the
report's hash, and how requirement 3 compares it.

## What came back

All 15 match. Each skill's files on `main` are its released files, and
the eval runner's way of hashing gives the security file's value.

## What it means for the plan

Requirement 1 can reuse `Shipped` and `ShippedHash` as they are. A
report run on the released files will count.

Not proved: a release run end to end. The release runs the evals after the version bump, as step 5 of
`release-artifact.md` says. It runs the security scan on the same tree,
so both hash the same files. No release ran
during this test.
