# Risk test: approving the app's pull request

Run on 2026-12-21, on `tovrleaf/kobo-app-test` (public, made for these
tests). Its ruleset `main: require build` set what openkata's ruleset
will set:

- the `build` check
- one approval, and approval of the last push
- merge commits only
- `require_extra_approval_for_unattributed_changes`
- the admin bypass `always`

## What ran

1. I committed on the host, and the app pushed the branch and opened
   pull request #1 with `POST /repos/{owner}/{repo}/pulls`. The pull
   request's author is `app/openkata-kobo`
2. The user approved it in the browser. It stayed `REVIEW_REQUIRED`
   and `BLOCKED`. Turning the two settings off one at a time showed
   that approval of the last push blocked it. That first push was in
   fact made with the user's SSH key (see `push.md`), so the user was
   the last pusher
3. The app pushed a new commit to the branch, with the fixed push. The
   activity log named `openkata-kobo[bot]`. The pull request stayed
   `REVIEW_REQUIRED`: the earlier approval did not count for the new
   push
4. The user approved again, and merged with a merge commit

## What came back

After step 4 the pull request was `MERGED`, merged by `tovrleaf`. The
`Enable auto-merge` button did not show, because `build` had passed
already. GitHub offers it only while a required check is pending. On
openkata the user already turns on auto-merge while `build` runs.
GitHub then merges as the user, as the plain merge did here.

## What it means

**Passed.** I can approve a pull request that the app opened and
pushed, with my commits in it. A push after my approval needs a new
approval. Two things follow for the plan:

- Every push to a work item's branch must be the app's, or I cannot
  approve it. A push I make myself needs the admin bypass. So `kobo
  push` is needed, and the docs must say not to push a kobo branch
  with `make push`
- `require_extra_approval_for_unattributed_changes` made no
  difference here and can stay as it is
