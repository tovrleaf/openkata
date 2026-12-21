# Risk test: branches that change workflows

Run on 2026-12-21, on `tovrleaf/kobo-app-test`.

## What ran

The app pushed a branch whose commit changes
`.github/workflows/build.yaml`, with the push from `push.md`. Then the
user gave the app the Workflows permission, read and write, and
accepted it on the installation. The app pushed the same branch
again.

An earlier try had pushed: that push went out over SSH as the user
(see `push.md`), so it proved nothing.

## What came back

Without the permission:

```text
! [remote rejected] feature/app-workflow-2 -> feature/app-workflow-2
  (refusing to allow a GitHub App to create or update workflow
  `.github/workflows/build.yaml` without `workflows` permission)
```

With it, the token's permissions were `contents: write`,
`metadata: read`, `pull_requests: write` and `workflows: write`, the
push went through, and the activity log named `openkata-kobo[bot]`.

## What it means

**Failed, then passed after a change to the plan.** The app has the
Workflows permission too, read and write. The docs list it with the
other permissions. kobo still shows GitHub's refusal in full when a
push fails, so a missing permission is plain.
