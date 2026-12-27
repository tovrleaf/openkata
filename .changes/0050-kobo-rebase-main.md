### Changed
- `kobo run` fetches `origin/main` and rebases the branch onto it. It does so before the build, before each verification round and before the PR writer. It skips this when the branch has an open pull request.
- The verifier, the reviewer and the evals use the hash the last sync recorded as their base. So do the PR writer and `make ci` in the VM. None of them read the local `main`.
- When `origin/main` moves after the last round, `make ci` runs again on the rebased branch. A failure there adds a fix task and runs a full round.
- `kobo run` pushes the branch with `--force-with-lease`. The lease is the hash of `refs/remotes/origin/<branch>`. A refused push stops the run.

### Added
- A rebase that conflicts commits the markers as they are. It then adds a task that resolves them. That task builds alone and first, and it fails while a marker line is left.
- A conflict that has no markers, such as a binary file or a deleted file, aborts the rebase and stops the run.
