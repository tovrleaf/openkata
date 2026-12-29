# The bucket has the older versions

## What ran

`curl -s https://openkata.dev/skills/github-create-pr/` and the same for
`critical-thinking`, and a `grep` for the `<option value=…>` of the
version menu. The site fills that menu from the version folders in the
bucket.

## What came back

- github-create-pr: 1.1.1, 1.1.0, 1.0.0
- critical-thinking: 1.1.0, 1.0.0

## What it means for the plan

In bucket mode, both older versions that have a security file also
have a folder, so requirement 15 lets them into the index.

Not proved: that `generate-versions` lists the same folders. The site
and the command read the same bucket prefix, but this test read the
site.
