# Risk test: workflows on app pushes

Run on 2026-12-21, on `tovrleaf/kobo-app-test`, which has a `build`
workflow on `pull_request` and a `deploy` workflow on pushes to
`main`.

## What ran

The app pushed a branch and opened pull request #1, then pushed a
second commit to it. The user approved and merged it.

## What came back

```text
deploy  push          main              60bfeb8  tovrleaf            success
build   pull_request  feature/app-push  9d928e0  openkata-kobo[bot]  success
build   pull_request  feature/app-push  e6ba45b  openkata-kobo[bot]  success
```

`build` ran on both pushes, started by `openkata-kobo[bot]`, and
`deploy` ran on the merge, started by the user.

## What it means

**Passed.** An installation token starts workflows, unlike
`GITHUB_TOKEN`. The merge is the user's, so Deploy runs as it does
today.
